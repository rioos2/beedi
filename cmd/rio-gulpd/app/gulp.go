// Copyright (c) 2018 Rio Advancement Inc.

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

import (
	"fmt"
	//"io/ioutil"
	"math/rand"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	goruntime "runtime"
	"strconv"
	"time"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"

	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	pversion "github.com/prometheus/common/version"
	"github.com/prometheus/node_exporter/collector"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app/options"
	"gitlab.com/rioos/beedi/pkg/api"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection/resourcelock"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/pkg/gulpd/bootstrap"
	"gitlab.com/rioos/beedi/pkg/useraccount"
	"gitlab.com/rioos/beedi/pkg/util/configz"
	"gitlab.com/rioos/beedi/pkg/version"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	clientbuilder "gitlab.com/rioos/beedi/rio.io/client"
	"gitlab.com/rioos/beedi/rio.io/client-go/discovery"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
	// Jitter used when starting controller managers
	ControllerStartJitter = 1.0
)

// NewControllerManagerCommand creates a *cobra.Command object with default parameters
func NewControllerManagerCommand() *cobra.Command {
	s := options.NewCMServer()
	s.AddFlags(pflag.CommandLine, KnownControllers(), ControllersDisabledByDefault.List())
	cmd := &cobra.Command{
		Use: "rioos-controller-manager",
		Long: `The Rioos controller manager is a daemon that embeds
the core control loops shipped with rioos. In applications of robotics and
automation, a control loop is a non-terminating loop that regulates the state of
the system. In Rioos, a controller is a control loop that watches the shared
state of the cluster through the apiserver and makes changes attempting to move the
current state towards the desired state. Examples of controllers that ship with
Rioos today are the replication controller, endpoints controller, namespace
controller, and serviceaccounts controller.`,
		Run: func(cmd *cobra.Command, args []string) {
		},
	}

	return cmd
}

// ResyncPeriod returns a function which generates a duration each time it is
// invoked; this is so that multiple controllers don't get into lock-step and all
// hammer the apiserver with list requests simultaneously.
func ResyncPeriod(s *options.CMServer) func() time.Duration {
	return func() time.Duration {
		factor := rand.Float64() + 1
		return time.Duration(float64(s.MinResyncPeriod.Nanoseconds()) * factor)
	}
}

// Run runs the CMServer.  This should never exit.
func Run(s *options.CMServer) error {
	// To help debugging, immediately log version
	glog.Infof("Version: %+v", version.Get())
	if err := s.Validate(KnownControllers(), ControllersDisabledByDefault.List()); err != nil {
		return err
	}

	if c, err := configz.New("componentconfig"); err == nil {
		c.Set(s.RioControllerManagerConfiguration)
	} else {
		glog.Errorf("unable to register configz: %s", err)
	}

	rioconfig, err := clientcmd.BuildConfigFromFlags(s.AranServer, s.WatchServer, s.RioConfig)
	if err != nil {
		return err
	}

	rioconfig.ContentConfig.ContentType = s.ContentType
	// Override rioconfig qps/burst settings from flags
	rioconfig.QPS = s.RioosAPIQPS
	rioconfig.Burst = int(s.RioosAPIBurst)
	rioClient, err := clientset.NewForConfig(restclient.AddUserAgent(rioconfig, "controller-manager"))
	if err != nil {
		glog.Fatalf("Invalid API configuration: %v", err)
	}
	leaderElectionClient := clientset.NewForConfigOrDie(restclient.AddUserAgent(rioconfig, "leader-election"))

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(rioClient.Core().RESTClient()).Events("")})
	recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "controller-manager"})

	run := func(stop <-chan struct{}) {

		rootClientBuilder := clientbuilder.SimpleControllerClientBuilder{
			ClientConfig: rioconfig,
		}

		//var clientBuilder clientbuilder.ControllerClientBuilder
		clientBuilder := clientbuilder.UserAccountClientBuilder{
			ClientConfig:         restclient.AnonymousClientConfig(rioconfig),
			CoreClient:           rioClient.Core(),
			AuthenticationClient: rioClient.Authentication(),
			Namespace:            "rioos-system",
		}

		ctx, err := CreateControllerContext(s, rioconfig, *rioClient, rootClientBuilder, clientBuilder, stop)
		if err != nil {
			glog.Fatalf("error building controller context: %v", err)
		}

		if err := StartControllers(ctx, NewControllerInitializers()); err != nil {
			glog.Fatalf("error starting controllers: %v", err)
		}

		ctx.InformerFactory.Start(ctx.Stop)

		prometheus.MustRegister(pversion.NewCollector("node_exporter"))

		go func() {
			mux := http.NewServeMux()
			healthz.InstallHandler(mux)
			if s.EnableProfiling {
				mux.HandleFunc("/debug/pprof/", pprof.Index)
				mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
				mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
				mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
				if s.EnableContentionProfiling {
					goruntime.SetBlockProfileRate(1)
				}
			}
			configz.InstallHandler(mux)

			/*MEGAM*/
			/* asssembly bootstrap */
			/* update/create secret into assembly */
			time.Sleep(2 * time.Second)
			assemblyBootstrap(mux, rioconfig.AssemblyId, ctx)
			if err := startEventsHandler(rioconfig, s.RootDirectory); err != nil {
				glog.Fatalf("Couldn't start event contoller: %s", err)
			}
			boot := bootstrap.NewBootstrap(ctx.Client, ctx.Config.AssemblyId, ctx.Options.SecurityOptions)
			if err := boot.BootstrapAssembly(); err != nil {
				glog.Errorf("Bootstrap assembly failed : %s", err)
			}

			//mux.Handle("/metrics", prometheus.Handler())
			nc, err := collector.NewNodeCollector()
			if err != nil {
				glog.Fatalf("Couldn't create collector: %s", err)
			}
			glog.Infof("Enabled collectors:")

			for n := range nc.Collectors {
				glog.Infof(" - %s", n)
			}

			if err := prometheus.Register(nc); err != nil {
				glog.Fatalf("Couldn't register collector: %s", err)
			}
			handler := promhttp.HandlerFor(prometheus.DefaultGatherer,
				promhttp.HandlerOpts{
					//		ErrorLog:      log.NewErrorLogger(),
					ErrorHandling: promhttp.ContinueOnError,
				})

			// TODO(ts): Remove deprecated and problematic InstrumentHandler usage.
			mux.Handle("/metrics", prometheus.InstrumentHandler("prometheus", handler))
			//http.Handle(*metricsPath, prometheus.InstrumentHandler("prometheus", handler))

			glog.Infof("Controller Server Address: %+v\n", s.Address)
			glog.Infof("Controller Server Port: %+v\n", s.Port)
			server := &http.Server{
				Addr:    net.JoinHostPort(s.Address, strconv.Itoa(int(s.Port))),
				Handler: mux,
			}
			glog.Fatal(server.ListenAndServe())
		}()

		select {}
	}

	if !s.LeaderElection.LeaderElect {
		run(nil)
		panic("unreachable")
	}

	id, err := os.Hostname()
	if err != nil {
		return err
	}

	rl, err := resourcelock.New(s.LeaderElection.ResourceLock,
		"rioos-system",
		"rioos-controller-manager",
		leaderElectionClient,
		resourcelock.ResourceLockConfig{
			Identity:      id,
			EventRecorder: recorder,
		})
	if err != nil {
		glog.Fatalf("error creating lock: %v", err)
	}

	leaderelection.RunOrDie(leaderelection.LeaderElectionConfig{
		Lock:          rl,
		LeaseDuration: s.LeaderElection.LeaseDuration.Duration,
		RenewDeadline: s.LeaderElection.RenewDeadline.Duration,
		RetryPeriod:   s.LeaderElection.RetryPeriod.Duration,
		Callbacks: leaderelection.LeaderCallbacks{
			OnStartedLeading: run,
			OnStoppedLeading: func() {
				glog.Fatalf("leaderelection lost")
			},
		},
	})
	panic("unreachable")
}

type ControllerContext struct {
	Config restclient.Config

	// ClientBuilder will provide a client for this controller to use
	ClientBuilder clientbuilder.UserAccountClientBuilder

	// InformerFactory gives access to informers for the controller.
	InformerFactory informers.SharedInformerFactory

	// Options provides access to init options for a given controller
	Options options.CMServer

	// AvailableResources is a map listing currently available resources
	AvailableResources map[schema.GroupVersionResource]bool

	// Stop is the stop channel
	Stop <-chan struct{}

	Client clientset.Interface
}

func (c ControllerContext) IsControllerEnabled(name string) bool {
	return IsControllerEnabled(name, ControllersDisabledByDefault, c.Options.Controllers...)
}

func IsControllerEnabled(name string, disabledByDefaultControllers sets.String, controllers ...string) bool {
	hasStar := false
	for _, ctrl := range controllers {
		if ctrl == name {
			return true
		}
		if ctrl == "-"+name {
			return false
		}
		if ctrl == "*" {
			hasStar = true
		}
	}
	// if we get here, there was no explicit choice
	if !hasStar {
		// nothing on by default
		return false
	}
	if disabledByDefaultControllers.Has(name) {
		return false

	}

	return true
}

// InitFunc is used to launch a particular controller.  It may run additional "should I activate checks".
// Any error returned will cause the controller process to `Fatal`
// The bool indicates whether the controller was enabled.
type InitFunc func(ctx ControllerContext) (bool, error)

func KnownControllers() []string {
	ret := sets.StringKeySet(NewControllerInitializers())

	// add "special" controllers that aren't initialized normally.  These controllers cannot be initialized
	// using a normal function.  The only known special case is the SA token controller which *must* be started
	// first to ensure that the SA tokens for future controllers will exist.  Think very carefully before adding
	// to this list.
	ret.Insert(
		saTokenControllerName,
	)

	return ret.List()
}

var ControllersDisabledByDefault = sets.NewString(
	"bootstrapsigner",
	"tokencleaner",
)

const (
	saTokenControllerName = "serviceaccount-token"
)

// NewControllerInitializers is a public map of named controller groups (you can start more than one in an init func)
// paired to their InitFunc.  This allows for structured downstream composition and subdivision.
func NewControllerInitializers() map[string]InitFunc {
	controllers := map[string]InitFunc{}
	controllers["AssemblyUP"] = assemblyUP

	return controllers
}

func serverResources() []*metav1.APIResourceList {
	return []*metav1.APIResourceList{
		{
			GroupVersion: "v1",
			APIResources: []metav1.APIResource{
				{Name: "assemblyfactory", Namespaced: true, Kind: "AssemblyFactory", Verbs: []string{"create", "delete", "deletecollection", "get", "list", "patch", "update"}, Categories: []string{"all"}},
				{Name: "assembly", Namespaced: true, Kind: "Assembly", Verbs: []string{"create", "delete", "deletecollection", "get", "list", "patch", "update", "watch"}, Categories: []string{"all"}},
			},
		},
	}
}

func GetAvailableResources(clientBuilder clientbuilder.ControllerClientBuilder) (map[schema.GroupVersionResource]bool, error) {
	resourceMap := serverResources()
	allResources := map[schema.GroupVersionResource]bool{}
	var discoveryClient discovery.DiscoveryInterface

	// If apiserver is not running we should wait for some time and fail only then. This is particularly
	// important when we start apiserver and controller manager at the same time.
	err := wait.PollImmediate(time.Second, 10*time.Second, func() (bool, error) {
		client, err := clientBuilder.Client("controller-discovery")
		if err != nil {
			glog.Errorf("Failed to get api versions from server: %v", err)
			return false, nil
		}

		healthStatus := 0
		client.Discovery().RESTClient().Get().AbsPath("/api/v1/healthz").Do().StatusCode(&healthStatus)
		if healthStatus != http.StatusOK {
			glog.Errorf("Server isn't healthy yet.  Waiting a little while.")
			return false, nil
		}

		discoveryClient = client.Discovery()
		return true, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get api versions from server: %v", err)
	}

	for _, apiResourceList := range resourceMap {
		version, err := schema.ParseGroupVersion(apiResourceList.GroupVersion)
		if err != nil {
			return nil, err
		}
		for _, apiResource := range apiResourceList.APIResources {
			allResources[version.WithResource(apiResource.Name)] = true
		}
	}
	return allResources, nil
}

func getAgentSecret(s *options.CMServer, rioConfig *restclient.Config, rioClient clientset.Clientset) (clientv1.Secret, error) {
	glog.V(1).Infof("---- Agent Secret id: %s", rioConfig.SecretName)

	//versionedClient := rootClientBuilder.ClientOrDie("shared-informers")
	//sharedInformers := informers.NewSharedInformerFactory(versionedClient, ResyncPeriod(s)())

	secret, err := rioClient.CoreV1Client.Secrets("rioos_system").Get(rioConfig.SecretName, metav1.GetOptions{})
	if err != nil {
		return clientv1.Secret{}, err
	}
	return *secret, nil
}

func CreateControllerContext(s *options.CMServer, rioConfig *restclient.Config, rioClient clientset.Clientset, rootClientBuilder clientbuilder.ControllerClientBuilder, clientBuilder clientbuilder.UserAccountClientBuilder, stop <-chan struct{}) (ControllerContext, error) {
	glog.V(1).Infof("---- UserAccount email: %s", rioConfig.UserAccountEmail)

	secret, err := getAgentSecret(s, rioConfig, rioClient)
	if err != nil {
		return ControllerContext{}, err
	}

	userAccount := clientv1.Account{
		Email:  rioConfig.UserAccountEmail,
		ApiKey: rioConfig.Password,
	}

	key, key_err := useraccount.ParsePrivateKey(secret.PrivateKey())
	if key_err != nil {
		return ControllerContext{}, err
	}
	token, token_err := useraccount.JWTTokenGenerator(key).GenerateToken(userAccount, secret)
	if token_err != nil {
		return ControllerContext{}, err
	}
	versionedClient := clientBuilder.ClientOrDie(rioConfig.UserAccountEmail, token)
	sharedInformers := informers.NewSharedInformerFactory(versionedClient, ResyncPeriod(s)())

	availableResources, err := GetAvailableResources(rootClientBuilder)
	if err != nil {
		return ControllerContext{}, err
	}

	ctx := ControllerContext{
		Config:             rootClientBuilder.GetConfig(),
		ClientBuilder:      clientBuilder,
		InformerFactory:    sharedInformers,
		Options:            *s,
		AvailableResources: availableResources,
		Stop:               stop,
		Client:             versionedClient,
	}
	return ctx, nil
}

func StartControllers(ctx ControllerContext, controllers map[string]InitFunc) error {

	for controllerName, initFn := range controllers {
		/*if !ctx.IsControllerEnabled(controllerName) {
			glog.Warningf("%q is disabled", controllerName)
			continue
		}
		*/
		time.Sleep(wait.Jitter(ctx.Options.ControllerStartInterval.Duration, ControllerStartJitter))

		glog.V(1).Infof("Starting %q", controllerName)
		started, err := initFn(ctx)
		if err != nil {
			glog.Errorf("Error starting %q", controllerName)
			return err
		}
		if !started {
			glog.Warningf("Skipping %q", controllerName)
			continue
		}
		glog.Infof("Started %q", controllerName)
	}

	return nil
}
