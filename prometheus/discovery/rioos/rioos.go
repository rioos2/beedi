// Copyright 2016 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package rioos

import (
	"fmt"
	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/prometheus/client_golang/prometheus"
	config_util "github.com/prometheus/common/config"
	"github.com/prometheus/common/model"
	"github.com/prometheus/common/promlog"
	apiv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioos "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/prometheus/discovery/targetgroup"
	clientbuilder "gitlab.com/rioos/beedi/rio.io/client"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"golang.org/x/net/context"
	"io/ioutil"
	"sync"
	"time"
)

const (
	// rioosMetaLabelPrefix is the meta prefix used for all meta labels.
	// in this discovery.
	metaLabelPrefix = model.MetaLabelPrefix + "rioos_"
	namespaceLabel  = metaLabelPrefix + "namespace"
)

var (
	eventCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "prometheus_sd_rioos_events_total",
			Help: "The number of Rioos events handled.",
		},
		[]string{"role", "event"},
	)
)

func init() {
	prometheus.MustRegister(eventCount)

	// Initialize metric vectors.
	for _, role := range []string{"endpoints", "node", "assembly", "service"} {
		for _, evt := range []string{"add", "delete", "update"} {
			eventCount.WithLabelValues(role, evt)
		}
	}
}

// RioosRole is role of the service in Rioos.
type RioosRole string

// The valid options for RioosRole.
const (
	RioosRoleNode     RioosRole = "node"
	RioosRoleAssembly RioosRole = "assembly"
	RioosRoleService  RioosRole = "service"
	RioosRoleEndpoint RioosRole = "endpoints"
	RioosRoleIngress  RioosRole = "ingress"
)

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (c *RioosRole) UnmarshalYAML(unmarshal func(interface{}) error) error {
	if err := unmarshal((*string)(c)); err != nil {
		return err
	}
	switch *c {
	case RioosRoleNode, RioosRoleAssembly, RioosRoleService, RioosRoleEndpoint, RioosRoleIngress:
		return nil
	default:
		return fmt.Errorf("Unknown Rioos SD role %q", *c)
	}
}

// KubernetesSDConfig is the configuration for Kubernetes service discovery.
type RioosSDConfig struct {
	APIServer                    config_util.URL         `yaml:"api_server"`
	WatchServer                  config_util.URL         `yaml:"watch_server"`
	MetricPort                   string                  `yaml:"metric_port"`
	Role                         RioosRole               `yaml:"role"`
	BasicAuth                    *config_util.BasicAuth  `yaml:"basic_auth,omitempty"`
	BearerToken                  config_util.Secret      `yaml:"bearer_token,omitempty"`
	BearerTokenFile              string                  `yaml:"bearer_token_file,omitempty"`
	TLSConfig                    config_util.TLSConfig   `yaml:"tls_config,omitempty"`
	ServiceAccountPrivateKeyFile config_util.URL         `yaml:"service-account-private-key-file"`
	NamespaceDiscovery           RioosNamespaceDiscovery `yaml:"namespaces"`

	// Catches all undefined fields and must be empty after parsing.
	XXX map[string]interface{} `yaml:",inline"`
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (c *RioosSDConfig) UnmarshalYAML(unmarshal func(interface{}) error) error {
	*c = RioosSDConfig{}
	type plain RioosSDConfig
	err := unmarshal((*plain)(c))
	if err != nil {
		return err
	}
	if c.Role == "" {
		return fmt.Errorf("role missing (one of: pod, service, endpoints, node)")
	}
	if len(c.BearerToken) > 0 && len(c.BearerTokenFile) > 0 {
		return fmt.Errorf("at most one of bearer_token & bearer_token_file must be configured")
	}
	if c.BasicAuth != nil && (len(c.BearerToken) > 0 || len(c.BearerTokenFile) > 0) {
		return fmt.Errorf("at most one of basic_auth, bearer_token & bearer_token_file must be configured")
	}
	if c.APIServer.URL == nil &&
		(c.BasicAuth != nil || c.BearerToken != "" || c.BearerTokenFile != "" ||
			c.TLSConfig.CAFile != "" || c.TLSConfig.CertFile != "" || c.TLSConfig.KeyFile != "") {
		return fmt.Errorf("to use custom authentication please provide the 'api_server' URL explicitly")
	}
	return nil
}

// RioosNamespaceDiscovery is the configuration for discovering
// Rioos namespaces.
type RioosNamespaceDiscovery struct {
	Names []string `yaml:"names"`
	// Catches all undefined fields and must be empty after parsing.
	XXX map[string]interface{} `yaml:",inline"`
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (c *RioosNamespaceDiscovery) UnmarshalYAML(unmarshal func(interface{}) error) error {
	*c = RioosNamespaceDiscovery{}
	type plain RioosNamespaceDiscovery
	return unmarshal((*plain)(c))
}

// Discovery implements the TargetProvider interface for discovering
// targets from rioos.
type Discovery struct {
	client             rioos.Interface
	role               RioosRole
	metricPort         string
	logger             log.Logger
	namespaceDiscovery *RioosNamespaceDiscovery
}

func (d *Discovery) getNamespaces() []string {
	namespaces := d.namespaceDiscovery.Names
	if len(namespaces) == 0 {
		namespaces = []string{apiv1.NamespaceAll}
	}
	return namespaces
}

// New creates a new Rioos discovery for the given role.
func New(l log.Logger, conf *RioosSDConfig) (*Discovery, error) {
	if l == nil {
		l = log.NewNopLogger()
	}
	var (
		kcfg *rest.Config
		err  error
	)
	if conf.APIServer.URL == nil && conf.WatchServer.URL == nil {
		// Use the Rioos provided assembly service account
		// as described in https://kubernetes.io/docs/admin/service-accounts-admin/
		kcfg, err = rest.InClusterConfig()
		if err != nil {
			return nil, err
		}
		// Because the handling of configuration parameters changes
		// we should inform the user when their currently configured values
		// will be ignored due to precedence of InClusterConfig
		level.Info(l).Log("msg", "Using assembly service account via in-cluster config")

		if conf.TLSConfig.CAFile != "" {
			level.Warn(l).Log("msg", "Configured TLS CA file is ignored when using assembly service account")
		}
		if conf.TLSConfig.CertFile != "" || conf.TLSConfig.KeyFile != "" {
			level.Warn(l).Log("msg", "Configured TLS client certificate is ignored when using assembly service account")
		}
		if conf.BearerToken != "" {
			level.Warn(l).Log("msg", "Configured auth token is ignored when using assembly service account")
		}
		if conf.BasicAuth != nil {
			level.Warn(l).Log("msg", "Configured basic authentication credentials are ignored when using assembly service account")
		}
	} else {
		kcfg = &rest.Config{
			Host:      conf.APIServer.String(),
			WatchHost: conf.WatchServer.String(),
			TLSClientConfig: rest.TLSClientConfig{
				CAFile:   conf.TLSConfig.CAFile,
				CertFile: conf.TLSConfig.CertFile,
				KeyFile:  conf.TLSConfig.KeyFile,
				Insecure: conf.TLSConfig.InsecureSkipVerify,
			},
		}
		token := string(conf.BearerToken)
		if conf.BearerTokenFile != "" {
			bf, err := ioutil.ReadFile(conf.BearerTokenFile)
			if err != nil {
				return nil, err
			}
			token = string(bf)
		}
		kcfg.BearerToken = token

		if conf.BasicAuth != nil {
			kcfg.Username = conf.BasicAuth.Username
			kcfg.Password = string(conf.BasicAuth.Password)
		}
	}

	kcfg.UserAgent = "prometheus/discovery"

	rioosClient, err := rioos.NewForConfig(kcfg)
	if err != nil {
		return nil, err
	}
	rootClientBuilder := clientbuilder.SimpleControllerClientBuilder{
		ClientConfig: kcfg,
	}

	var clientBuilder clientbuilder.ControllerClientBuilder
	if len(conf.ServiceAccountPrivateKeyFile.String()) > 0 {
		clientBuilder = clientbuilder.SAControllerClientBuilder{
			ClientConfig:         rest.AnonymousClientConfig(kcfg),
			CoreClient:           rioosClient.Core(),
			AuthenticationClient: rioosClient.Authentication(),
			Namespace:            "rioos_system",
		}
	} else {
		clientBuilder = rootClientBuilder
	}

	versionedClient := clientBuilder.ClientOrDie("prometheus-shared-informers")

	return &Discovery{
		client:             versionedClient,
		logger:             l,
		role:               conf.Role,
		namespaceDiscovery: &conf.NamespaceDiscovery,
		metricPort:         conf.MetricPort,
	}, nil
}

const resyncPeriod = 10 * time.Minute

var debug log.Logger

// Run implements the TargetProvider interface.
func (d *Discovery) Run(ctx context.Context, ch chan<- []*targetgroup.Group) {
	plog := new(promlog.AllowedLevel)
	plog.Set("debug")
	debug = promlog.New(*plog)
	level.Info(debug).Log("rioos", "Discovery service starts.....")
	rclient := d.client.Core().RESTClient()
	//reclient := d.client.Extensions().RESTClient()
	namespaces := d.getNamespaces()

	switch d.role {
	/*case "endpoints":
	var wg sync.WaitGroup

	for _, namespace := range namespaces {
		elw := cache.NewListWatchFromClient(rclient, "endpoints", namespace, nil)
		slw := cache.NewListWatchFromClient(rclient, "services", namespace, nil)
		plw := cache.NewListWatchFromClient(rclient, "assemblys", namespace, nil)
		eps := NewEndpoints(
			log.With(d.logger, "role", "endpoint"),
			cache.NewSharedInformer(slw, &apiv1.Service{}, resyncPeriod),
			cache.NewSharedInformer(elw, &apiv1.Endpoints{}, resyncPeriod),
			cache.NewSharedInformer(plw, &apiv1.Assembly{}, resyncPeriod),
		)
		go eps.endpointsInf.Run(ctx.Done())
		go eps.serviceInf.Run(ctx.Done())
		go eps.assemblyInf.Run(ctx.Done())

		for !eps.serviceInf.HasSynced() {
			time.Sleep(100 * time.Millisecond)
		}
		for !eps.endpointsInf.HasSynced() {
			time.Sleep(100 * time.Millisecond)
		}
		for !eps.assemblyInf.HasSynced() {
			time.Sleep(100 * time.Millisecond)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			eps.Run(ctx, ch)
		}()
	}
	wg.Wait()*/
	case "assembly":
		var wg sync.WaitGroup
		for _, namespace := range namespaces {
			plw := cache.NewListWatchFromClient(rclient, "assemblys", namespace, nil)
			assembly := NewAssembly(
				log.With(d.logger, "role", "assembly"),
				cache.NewSharedInformer(plw, &apiv1.Assembly{}, resyncPeriod),
				d.metricPort,
			)
			go assembly.informer.Run(ctx.Done())
			for !assembly.informer.HasSynced() {
				time.Sleep(100 * time.Millisecond)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				level.Info(debug).Log("rioos", "start assembly discovery")
				assembly.Run(ctx, ch)
				level.Info(debug).Log("rioos", "start assembly discovery OK")
			}()
		}
		wg.Wait()
	/*case "service":
		var wg sync.WaitGroup
		for _, namespace := range namespaces {
			slw := cache.NewListWatchFromClient(rclient, "services", namespace, nil)
			svc := NewService(
				log.With(d.logger, "role", "service"),
				cache.NewSharedInformer(slw, &apiv1.Service{}, resyncPeriod),
			)
			go svc.informer.Run(ctx.Done())

			for !svc.informer.HasSynced() {
				time.Sleep(100 * time.Millisecond)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				svc.Run(ctx, ch)
			}()
		}
		wg.Wait()
	case "ingress":
		var wg sync.WaitGroup
		for _, namespace := range namespaces {
			ilw := cache.NewListWatchFromClient(reclient, "ingresses", namespace, nil)
			ingress := NewIngress(
				log.With(d.logger, "role", "ingress"),
				cache.NewSharedInformer(ilw, &extensionsv1beta1.Ingress{}, resyncPeriod),
			)
			go ingress.informer.Run(ctx.Done())

			for !ingress.informer.HasSynced() {
				time.Sleep(100 * time.Millisecond)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				ingress.Run(ctx, ch)
			}()
		}
		wg.Wait()*/
	case "node":
		nlw := cache.NewListWatchFromClient(rclient, "nodes", apiv1.NamespaceAll, nil)
		node := NewNode(
			log.With(d.logger, "role", "node"),
			cache.NewSharedInformer(nlw, &apiv1.Node{}, resyncPeriod),
			d.metricPort,
		)
		go node.informer.Run(ctx.Done())
		level.Info(debug).Log("rioos", "waiting for sync node..")
		for !node.informer.HasSynced() {
			time.Sleep(100 * time.Millisecond)
		}
		level.Info(debug).Log("rioos", "waiting for sync node..OK")
		level.Info(debug).Log("rioos", "start node discovery...")
		node.Run(ctx, ch)
		level.Info(debug).Log("rioos", "start node discovery OK")

	default:
		level.Error(d.logger).Log("msg", "unknown Rioos discovery kind", "role", d.role)
	}

	<-ctx.Done()
}

func lv(s string) model.LabelValue {
	return model.LabelValue(s)
}
