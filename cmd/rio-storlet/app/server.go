/* Copyright (c) 2018 Rio Advancement Inc.  */

// Package app makes it easy to create a storage server for various contexts.
package app

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-storlet/app/options"
	"gitlab.com/rioos/beedi/pkg/cadvisor"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	imageserver "gitlab.com/rioos/beedi/pkg/imagemanager"
	libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	"gitlab.com/rioos/beedi/pkg/storlet"
	utilnet "gitlab.com/rioos/beedi/pkg/util/node"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	clientauth "gitlab.com/rioos/beedi/rio.io/client-go/tools/auth"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"time"
	// "net/http/pprof"
	clientbuilder "gitlab.com/rioos/beedi/rio.io/client"
)

const (
	// Jitter used when starting controller managers
	ManagerStartJitter   = 1.0
	dockerRequestTimeOut = 5 * time.Second
)

type storletFun func(s *storageContext, stop <-chan struct{}) error

type storageContext struct {
	informerFactory       informers.SharedInformerFactory
	volumePlugins         []vol.VolumePlugin
	aranClient            clientset.Interface
	clientBuilder         clientbuilder.ControllerClientBuilder
	registerStorage       bool
	nodeIP                string
	statusUpdateFrequency time.Duration
	storletManagers       map[string]storlet.StorageManager
	broadCaster           map[string]storlet.StorageBroadcast
	updates               chan storlet.StorageUpdate
	cAdvisorInterface     cadvisor.Interface
	dockerClient          libdocker.Interface
	temporaryImageStore   string
	enableOsd             bool
}

func Run(s *options.StorletServer) error {
	ctx, err := newStorageContext(s)
	if err != nil {
		return fmt.Errorf("Failed to initialize storage context : %v", err)
	}

	var stop <-chan struct{} = nil

	for managerName, sm := range ctx.storletManagers {
		time.Sleep(wait.Jitter(3*time.Second, ManagerStartJitter))
		glog.V(1).Infof("Starting %q", managerName)
		go sm.Run(stop)
		glog.Infof("Started %q", managerName)
	}

	ctx.informerFactory.Start(nil)

	if s.HealthzPort > 0 {
		glog.Infof("Starting healthz server")
		healthz.DefaultHealthz()
		go wait.Until(func() {
			err := http.ListenAndServe(net.JoinHostPort(s.HealthzBindAddress, strconv.Itoa(int(s.HealthzPort))), nil)
			if err != nil {
				glog.Errorf("Starting health server failed: %v", err)
			}
		}, 5*time.Second, wait.NeverStop)
	}
	select {}
	return nil
}

func newStorageContext(s *options.StorletServer) (*storageContext, error) {
	_, clientBuilder, err := getAranClient(s)
	if err != nil {
		return nil, fmt.Errorf("Failed to get api server client: %v", err)
	}

	versionedClient := clientBuilder.ClientOrDie("storlet-shared-informers")

	sharedInformers := informers.NewSharedInformerFactory(versionedClient, 0) // resyncPeriod(s)()
	ctx := &storageContext{
		informerFactory:       sharedInformers,
		volumePlugins:         ProbeVolumePlugins(),
		aranClient:            versionedClient,
		registerStorage:       s.RegisterStorage,
		statusUpdateFrequency: s.StorletStatusUpdateFrequency.Duration,
		temporaryImageStore:   s.TemporaryImageStore,
		enableOsd:             s.CephOsd,
		clientBuilder:         clientBuilder,
	}

	if s.EnableContainer {
		ctx.dockerClient = libdocker.ConnectToDockerOrDie(s.DockerEndpoint, dockerRequestTimeOut, dockerRequestTimeOut)
	}
	if nodeIP, err := utilnet.NodeIP(); err == nil {
		ctx.nodeIP = nodeIP.String()
	}

	if ctx.cAdvisorInterface == nil {
		ctx.cAdvisorInterface, err = cadvisor.New(s.Address, uint(s.CAdvisorPort), "", s.RootDirectory)
		if err != nil {
			return nil, err
		}
	}

	ctx.broadCaster = make(map[string]storlet.StorageBroadcast, 0)

	ctx.storletManagers = make(map[string]storlet.StorageManager, 0)

	if spm, err := newStorletPoolManager(ctx); err == nil {
		ctx.storletManagers["poolmanager"] = spm
		ctx.broadCaster["poolmanager"] = spm
	} else {
		return ctx, fmt.Errorf("Failed to bootstrap storage pool server: %v", err)
	}

	if shm, err := newStorletHanshakeManager(ctx); err == nil {
		ctx.storletManagers["handshakemanager"] = shm
		ctx.broadCaster["handshakemanager"] = shm
	} else {
		return ctx, fmt.Errorf("Failed to bootstrap handshake server: %v", err)
	}

	if scm, err := newStorletConnectorManager(ctx); err == nil {
		ctx.storletManagers["connectormanager"] = scm
	} else {
		return ctx, fmt.Errorf("Failed to bootstrap storage connector server: %v", err)
	}

	if jb, err := newJobManager(ctx); err == nil {
		ctx.storletManagers["storlet-jobmanager"] = jb
		ctx.broadCaster["storlet-jobmanager"] = jb
	} else {
		return ctx, fmt.Errorf("Failed to bootstrap storage job manager: %v", err)
	}

	return ctx, nil
}

func newStorletPoolManager(s *storageContext) (*storlet.StorletPoolManager, error) {
	glog.V(4).Infof("Storage pool manager initializing....  ")
	return storlet.NewStorletPoolManager(
		s.informerFactory.Storage().V1().StoragePools(),
		s.volumePlugins,
		s.aranClient,
		s.nodeIP,
		s.statusUpdateFrequency,
	)
}

func newStorletConnectorManager(s *storageContext) (*storlet.StorletConnectorServer, error) {
	glog.V(4).Infof("StorletServer starting....  ")

	return storlet.NewStorletConnectorManager(
		s.volumePlugins,
		s.aranClient,
		s.registerStorage,
		s.nodeIP,
		s.statusUpdateFrequency,
		s.broadCaster,
		s.cAdvisorInterface,
		0,
		s.enableOsd,
	)

}

func newJobManager(s *storageContext) (*storlet.JobManager, error) {
	glog.V(4).Infof("Storage job manager initializing....  ")
	defer func() {
		glog.V(4).Infof("Storage job manager initialized OK")
	}()
	imageManager, err := imageserver.NewImageServer(
		s.aranClient,
		s.volumePlugins,
		s.dockerClient,
		s.temporaryImageStore,
		s.clientBuilder.GetConfig(),
	)
	if err != nil {
		return nil, err
	}

	return storlet.NewJobManager(
		s.informerFactory.Job().V1().Jobs(metav1.ListOptions{}),
		s.aranClient,
		s.nodeIP,
		imageManager,
	)
}

func newStorletHanshakeManager(s *storageContext) (*storlet.StorletHanshakeManager, error) {
	glog.V(4).Infof("Storage handshake manager initializing....  ")
	return storlet.NewStorletHanshakeManager(
		s.informerFactory.Datacenter().V1().Datacenters(),
		s.volumePlugins,
		s.aranClient,
		s.nodeIP,
		s.statusUpdateFrequency,
	)
}

// resyncPeriod computes the time interval a shared informer waits before resyncing with the api server
func resyncPeriod(s *options.StorletServer) func() time.Duration {
	return func() time.Duration {
		factor := rand.Float64() + 1
		return time.Duration(float64(s.ResyncPeriod.Nanoseconds()) * factor)
	}
}

func getAranClient(s *options.StorletServer) (*clientset.Clientset, clientbuilder.ControllerClientBuilder, error) {
	clientConfig, err := CreateAPIServerClientConfig(s)
	if err == nil {
		rioosClient, err := clientset.NewForConfig(clientConfig)
		if err != nil {
			return nil, nil, err
		}
		rootClientBuilder := clientbuilder.SimpleControllerClientBuilder{
			ClientConfig: clientConfig,
		}

		var clientBuilder clientbuilder.ControllerClientBuilder
		if len(s.ServiceAccountKeyFile) > 0 && s.UseServiceAccountCredentials {
			clientBuilder = clientbuilder.SAControllerClientBuilder{
				ClientConfig:         restclient.AnonymousClientConfig(clientConfig),
				CoreClient:           rioosClient.Core(),
				AuthenticationClient: rioosClient.Authentication(),
				Namespace:            "rioos_system",
			}
		} else {
			clientBuilder = rootClientBuilder
		}
		return rioosClient, clientBuilder, nil
	}
	return nil, nil, err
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
		&clientcmd.ConfigOverrides{ClusterInfo: clientcmdapi.Cluster{Server: s.APIServer, WatchServer: s.WatchServer}},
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
		authConfig.WatchHost = s.WatchServer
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
