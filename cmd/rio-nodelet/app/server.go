/* Copyright (c) 2018 Rio Advancement Inc. */

package app

import (
	"fmt"
	"net"
	"net/http"
	"strconv"

	"github.com/golang/glog"
	events "gitlab.com/rioos/beedi/cmd"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	// nodeconfig "gitlab.com/rioos/beedi/pkg/nodelet/config"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	nodejob "gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	jobassembly "gitlab.com/rioos/beedi/pkg/nodelet/jobs/assembly"
	jobbuild "gitlab.com/rioos/beedi/pkg/nodelet/jobs/build"
	jobservice "gitlab.com/rioos/beedi/pkg/nodelet/jobs/service"
	nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
	utilnet "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/pkg/version"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"

	"math/rand"
	"time"
)

type InitFunc func(done <-chan struct{}, ns *nodeServer) error

type nodeServer struct {
	server          *options.NodeletServer
	nodeDeps        *nodelet.NodeletDeps
	bootstrap       nodelet.NodeletBootstrap
	aranClient      clientset.Interface
	nodeID          string
	nodeIP          string
	informerFactory informers.SharedInformerFactory
	volumePlugins   []vol.VolumePlugin
	jobGroups       map[v1.JobGroupType]nodejob.JobInterface
	dockerClient    libdocker.Interface
	secretName      string
	jobController   *nodejob.JobController
	jobInformer     informers.SharedInformerFactory
}

func initialize(s *options.NodeletServer) (*nodeServer, error) {

	dockerClient := libdocker.ConnectToDockerOrDie(s.DockerEndpoint, s.RuntimeRequestTimeout.Duration,
		s.ImagePullProgressDeadline.Duration)
	// if s.ExitOnLockContention && s.LockFilePath == "" {
	// 	return nil, errors.New("cannot exit on lock file contention: no lock file specified")
	// }
	//
	// done := make(chan struct{})
	// if s.LockFilePath != "" {
	// 	glog.Infof("acquiring file lock on %q", s.LockFilePath)
	// 	if err := flock.Acquire(s.LockFilePath); err != nil {
	// 		return nil, fmt.Errorf("unable to acquire file lock on %q: %v", s.LockFilePath, err)
	// 	}
	// 	if s.ExitOnLockContention {
	// 		glog.Infof("watching for inotify events for: %v", s.LockFilePath)
	// 		if err := watchForLockfileContention(s.LockFilePath, done); err != nil {
	// 			return nil, err
	// 		}
	// 	}
	// }

	_, clientBuilder, secret_name, err := getAranClient(s)
	if err != nil {
		return nil, fmt.Errorf("failed to get api server client: %v", err)
	}

	config := clientBuilder.GetConfig()
	if err := events.StartEventsHandler(&config, s.RootDirectory); err != nil {
		glog.Errorf("Failed to start events handler")
		return nil, err
	}

	versionedClient := clientBuilder.ClientOrDie("nodelet-shared-informers")
	nodeDeps, err := buildNodeDeps(s, versionedClient)
	if err != nil {
		return nil, err
	}
	sharedInformers := informers.NewSharedInformerFactory(versionedClient, resyncPeriod(s)())
	nlb, err := newNodelet(s, nodeDeps)

	if err != nil {
		return nil, fmt.Errorf("failed to initialize Nodelet: %v", err)
	}

	jobInformer := informers.NewSharedInformerFactory(versionedClient, resyncPeriod(s)())

	return &nodeServer{
		server:          s,
		nodeDeps:        nodeDeps,
		aranClient:      versionedClient,
		bootstrap:       nlb,
		informerFactory: sharedInformers,
		volumePlugins:   nodeDeps.VolumePlugins,
		dockerClient:    dockerClient,
		secretName:      secret_name,
		jobInformer:     jobInformer,
	}, nil

}

// Run runs the specified NodeletServer with the given NodeletDeps.  This should never exit.
// The nodeDeps argument may be nil - if so, it is initialized from the settings on NodeletServer.
// Otherwise, the caller is assumed to have set up the NodeletDeps object and a default one will
// not be generated.
func Run(s *options.NodeletServer) error {

	ns, err := initialize(s)
	if err != nil {
		return fmt.Errorf("failed to initialize nodelet :  %v", err)
	}

	if err := ns.newJobWorkers(); err != nil {
		return fmt.Errorf("failed to initialize nodelet :  %v", err)
	}

	done := make(chan struct{})

	if err := ns.startNodelet(done); err != nil {
		return fmt.Errorf("failed to start nodelet :  %v", err)
	}

	nodeCfg := &s.NodeletConfiguration

	if nodeCfg.EnableServer {
		ns.startNodeletServe(nodeCfg)
	}

	glog.Infof("Started nodelet %s", version.Get().String())

	time.Sleep(wait.Jitter(5*time.Second, 1))

	ns.informerFactory.Start(done)

	ns.jobInformer.Start(done)

	if s.HealthzPort > 0 {
		healthz.DefaultHealthz()
		go wait.Until(func() {
			err := http.ListenAndServe(net.JoinHostPort(s.HealthzBindAddress, strconv.Itoa(int(s.HealthzPort))), nil)
			if err != nil {
				glog.Errorf("Starting health server failed: %v", err)
			}
		}, 5*time.Second, wait.NeverStop)
	}

	if s.RunOnce {
		return nil
	}

	<-done
	return nil
}

func (ns *nodeServer) startNodelet(done <-chan struct{}) error {
	// start the nodelet server
	controllers := ns.loadControllers()
	if err := ns.startNodeStatusController(done); err != nil {
		return err
	}

	ns.informerFactory.WaitForCacheSync(done)

	time.Sleep(wait.Jitter(5*time.Second, 1))
	ns.nodeID = ns.bootstrap.GetNodelet().NodeID()
	if nodeIP := ns.bootstrap.GetNodelet().NodeIP(); nodeIP != nil {
		ns.nodeIP = nodeIP.String()
	} else if ip, err := utilnet.NodeIP(); err != nil {
		return err
	} else {
		ns.nodeIP = ip.String()
	}

	for controllerName, initFunc := range controllers {
		glog.V(4).Infof("Starting nodelet controller %s ...  ", controllerName)
		if err := initFunc(done, ns); err != nil {
			glog.V(4).Infof("Failed to start nodelet controller %s : %v ", controllerName, err)
		}
		glog.V(4).Infof("Nodelet controller started %s OK", controllerName)
	}

	if _, err := ns.bootstrap.RunOnce(ns.jobController); err != nil {
		glog.Warningf("Failed to sync existing assemblys err: (%v)", err)
	}

	// ns.jobInformer.Run(done)

	return nil
}

func (ns *nodeServer) startNodeletServe(nodeCfg *componentconfig.NodeletConfiguration) {
	// start the nodelet server
	go wait.Until(func() {
		ns.bootstrap.ListenAndServe(net.ParseIP(nodeCfg.Address), uint(nodeCfg.Port), ns.nodeDeps.TLSOptions, ns.nodeDeps.Auth, nodeCfg.EnableDebuggingHandlers, nodeCfg.EnableContentionProfiling)
	}, 0, wait.NeverStop)
}

func (ns *nodeServer) newJobWorkers() error {
	glog.V(4).Infof("initializing job workers .... ")
	runtimes := ns.bootstrap.Runtimes()
	jobGroups := make(map[v1.JobGroupType]nodejob.JobInterface, 0)
	jobGroups[v1.AssemblyJob] = jobassembly.NewAssemblyJob(
		ns.secretName,
		ns.nodeDeps.AranClient,
		runtimes,
		ns.bootstrap.GetNodelet().BridgeManager(),
		ns.server.NodeletConfiguration.Port,
		ns.bootstrap.GetNodelet().GetAssemblyManager(),
		ns.bootstrap.GetNodelet().GetStatusManager(),
		ns.bootstrap.GetNodelet().GetProbeManager(),
		ns.informerFactory.Core().V1().Assemblys(),
	)

	jobGroups[v1.ServiceJob] = jobservice.NewServiceJob(
		ns.nodeDeps.AranClient,
		runtimes)
	buildWorker, err := jobbuild.NewBuildJob(
		ns.nodeDeps.AranClient,
		ns.server.DockerEndpoint,
		buildapi.BuildTemproryDir)
	if err != nil {
		return err
	}
	jobGroups[v1.BuildJob] = buildWorker
	ns.jobGroups = jobGroups
	return nil
}

func (ns *nodeServer) jobWorkers() map[v1.JobGroupType]nodejob.JobInterface {
	return ns.jobGroups
}

func (ns *nodeServer) loadControllers() map[string]InitFunc {
	controllers := map[string]InitFunc{}
	controllers["storageclient"] = startStorageClientController
	controllers["jobscontroller"] = startJobControllers

	return controllers
}

func (ns *nodeServer) startNodeStatusController(done <-chan struct{}) error {
	go ns.bootstrap.Run()
	return nil
}

func startJobControllers(done <-chan struct{}, ns *nodeServer) error {
	glog.V(4).Infof("job controller watch node id (%s) jobs ", ns.nodeID)
	jobCtrl := nodejob.NewJobController(
		ns.aranClient,
		ns.jobInformer.Job().V2().Jobs(metav1.ListOptions{NodeId: ns.nodeID}),
		ns.nodeDeps.Recorder,
		getNodeName(nodeutil.GetHostname(ns.server.HostnameOverride)),
		ns.jobWorkers(),
		ns.nodeID,
		ns.nodeIP)
	ns.jobController = jobCtrl
	go jobCtrl.Run(done)
	return nil
}

// resyncPeriod computes the time interval a shared informer waits before resyncing with the api server
func resyncPeriod(s *options.NodeletServer) func() time.Duration {
	return func() time.Duration {
		factor := rand.Float64() + 1
		return time.Duration(float64(s.MinResyncPeriod.Nanoseconds()) * factor)
	}
}
