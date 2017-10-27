/* Copyright (c) 2017 RioCorp Inc.  */

// Package app makes it easy to create a storage server for various contexts.
package app

import (
	"fmt"
	"github.com/golang/glog"
  "gitlab.com/rioos/beedi/cmd/rio-storlet/app/options"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/pkg/storlet"
	"k8s.io/client-go/tools/clientcmd"
  vol "gitlab.com/rioos/beedi/pkg/volume"
	clientauth "k8s.io/client-go/tools/auth"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"k8s.io/apimachinery/pkg/util/wait"
	"math/rand"
	"time"
	"net"
	"net/http"
	"strconv"
	"k8s.io/apiserver/pkg/server/healthz"
	// "net/http/pprof"
)

type storageContext struct {
	informerFactory       informers.SharedInformerFactory
	volumePlugins         []vol.VolumePlugin
	aranClient            clientset.Interface
	registerStorage    bool
	statusUpdateFrequency time.Duration
}


func Run(s *options.StorletServer) error {
  glog.V(4).Infof("==============================================")
  glog.V(4).Infof("           StorageServer starting....  ")
  glog.V(4).Infof("==============================================")
  ctx, err := newStorageContext(s)
	if err != nil {
		return fmt.Errorf("failed to initialize storage context : %v", err)
	}

  var stop <-chan struct{} = nil

		err = ctx.runStorelet(stop)
		if err != nil {
			glog.V(4).Infof("failed to start storage server controller %v",err)
			return err
		}
		if err := ctx.runDatacenterController(stop); err != nil {
			glog.V(4).Infof("failed to start datacenter node storage manager %v",err)
			return err
		}

  ctx.informerFactory.Start(stop)
	time.Sleep(wait.Jitter(5*time.Second, 1))

	if s.HealthzPort > 0 {
		healthz.DefaultHealthz()
		go wait.Until(func() {
			err := http.ListenAndServe(net.JoinHostPort(s.HealthzBindAddress, strconv.Itoa(int(s.HealthzPort))), nil)
			if err != nil {
				glog.Errorf("Starting health server failed: %v", err)
			}
		}, 5*time.Second, wait.NeverStop)
	}

  return nil
}

func newStorageContext(s *options.StorletServer) (*storageContext, error) {
	aranClient, err := getAranClient(s)
	if err != nil {
		return nil, fmt.Errorf("failed to get api server client: %v", err)
	}

	sharedInformers := informers.NewSharedInformerFactory(aranClient, resyncPeriod(s)())

	ctx := &storageContext{
		informerFactory:       sharedInformers,
		volumePlugins:         ProbeVolumePlugins(),
		aranClient:            aranClient,
		registerStorage:     	 s.RegisterStorage,
		statusUpdateFrequency: s.StorletStatusUpdateFrequency.Duration,
	}
	return ctx, nil
}

func (s *storageContext) runStorelet(stop <-chan struct{}) error {
	glog.V(4).Infof("==============================================")
	glog.V(4).Infof("           StorageServer starting....  ")
	glog.V(4).Infof("==============================================")

	sps, err := storlet.NewStorletServer(
		s.informerFactory.Storage().V1().StoragePools(),
		s.volumePlugins,
		s.aranClient,
		s.registerStorage,
		s.statusUpdateFrequency,
	)
	if err != nil {
		return fmt.Errorf("failed to bootstrap stroage server: %v", err)
	}
	go sps.Run(stop)

  return nil
}

func (s *storageContext) runDatacenterController(stop <-chan struct{}) error {
	dc, err := storlet.NewStorletHanshakeManager(
		s.informerFactory.Datacenter().V1().Datacenters(),
		s.volumePlugins,
		s.aranClient,
		s.statusUpdateFrequency,
	)
	if err != nil {
		return fmt.Errorf("failed to bootstrap datacenter node storage manager: %v", err)
	}

	go dc.Run(stop)

  return nil
}

// resyncPeriod computes the time interval a shared informer waits before resyncing with the api server
func resyncPeriod(s *options.StorletServer) func() time.Duration {
	return func() time.Duration {
		factor := rand.Float64() + 1
		return time.Duration(float64(s.ResyncPeriod.Nanoseconds()) * factor)
	}
}



func getAranClient(s *options.StorletServer) (*clientset.Clientset, error) {
	clientConfig, err := CreateAPIServerClientConfig(s)
	if err == nil {
		aranClient, err := clientset.NewForConfig(clientConfig)
		if err != nil {
			return nil, err
		}
		return aranClient, nil
	}
	return nil, err
}


func rioconfigClientConfig(s *options.StorletServer) (*restclient.Config, error) {
	if s.RequireRioConfig {
		// Ignores the values of s.APIServer
		return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			&clientcmd.ClientConfigLoadingRules{ExplicitPath: s.RioConfig.Value()},
			&clientcmd.ConfigOverrides{},
		).ClientConfig()
	}
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		&clientcmd.ClientConfigLoadingRules{ExplicitPath: s.RioConfig.Value()},
		&clientcmd.ConfigOverrides{ClusterInfo: clientcmdapi.Cluster{Server: s.APIServer}},
	).ClientConfig()
}


// createClientConfig creates a client configuration from the command line
// arguments. If --rioconfig is explicitly set, it will be used. If it is
// not set, we attempt to load the default rioconfig file, and if we cannot,
// we fall back to the default client with no auth - this fallback does not, in
// and of itself, constitute an error.
func createClientConfig(s *options.StorletServer) (*restclient.Config, error) {
	if s.RequireRioConfig {
		return rioconfigClientConfig(s)
	}

	// TODO: handle a new --standalone flag that bypasses rioconfig loading and returns no error.
	// DEPRECATED: all subsequent code is deprecated
	if len(s.APIServer) == 0 {
		return nil, fmt.Errorf("no api server specified")
	}

	if s.RioConfig.Provided() {
		return rioconfigClientConfig(s)
	}
	// If RioConfig was not provided, try to load the default file, then fall back
	// to a default auth config.
	clientConfig, err := rioconfigClientConfig(s)
	if err != nil {
		glog.Warningf("Could not load rioconfig file %s: %v. Using default client config instead.", s.RioConfig, err)

		authInfo := &clientauth.Info{}
		authConfig, err := authInfo.MergeWithConfig(restclient.Config{})
		if err != nil {
			return nil, err
		}
		authConfig.Host = s.APIServer
		clientConfig = &authConfig
	}
	return clientConfig, nil
}

// CreateAPIServerClientConfig generates a client.Config from command line flags,
// including api-server-list, via createClientConfig and then injects chaos into
// the configuration via addChaosToClientConfig. This func is exported to support
// integration with third party nodelet extensions (e.g. rioos-mesos).
func CreateAPIServerClientConfig(s *options.StorletServer) (*restclient.Config, error) {
	clientConfig, err := createClientConfig(s)
	if err != nil {
		return nil, err
	}

	clientConfig.ContentType = s.ContentType
	// // Override rioconfig qps/burst settings from flags
	// clientConfig.QPS = float32(s.RioosAPIQPS)
	// clientConfig.Burst = int(s.RioosAPIBurst)

	return clientConfig, nil
}
