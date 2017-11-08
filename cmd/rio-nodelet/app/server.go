/* Copyright (c) 2017 RioCorp Inc. */

package app

import (
	"fmt"

	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	jobassembly "gitlab.com/rioos/beedi/pkg/nodelet/jobs/assembly"
)

// Run runs the specified NodeletServer with the given NodeletDeps.  This should never exit.
// The nodeDeps argument may be nil - if so, it is initialized from the settings on NodeletServer.
// Otherwise, the caller is assumed to have set up the NodeletDeps object and a default one will
// not be generated.
func Run(s *options.NodeletServer, nodeDeps *nodelet.NodeletDeps) error {
	ctx, err := newStorageContext(s)
	if err != nil {
		return fmt.Errorf("failed to initialize storage context : %v", err)
	}

	var stop <-chan struct{} = nil

	nodeDeps, err := buildNodeDeps(s)
	if err != nil {
		return err
	}

	if s.ExitOnLockContention && s.LockFilePath == "" {
		return nil, errors.New("cannot exit on lock file contention: no lock file specified")
	}

	done := make(chan struct{})
	if s.LockFilePath != "" {
		glog.Infof("acquiring file lock on %q", s.LockFilePath)
		if err := flock.Acquire(s.LockFilePath); err != nil {
			return nil, fmt.Errorf("unable to acquire file lock on %q: %v", s.LockFilePath, err)
		}
		if s.ExitOnLockContention {
			glog.Infof("watching for inotify events for: %v", s.LockFilePath)
			if err := watchForLockfileContention(s.LockFilePath, done); err != nil {
				return nil, err
			}
		}
	}

	nlb, err := newNodelet(s, nodeDeps)
	if err != nil {
		return fmt.Errorf("failed to run Nodelet: %v", err)
	}
	nodeCfg := &s.NodeletConfiguration

	if nodeCfg.EnableServer {
		startNodelet(nlb, nodeCfg, nodeDeps)
	}

	glog.Infof("Started nodelet %s", version.Get().String())

	if err := ctx.runStorageConnector(stop); err != nil {
		glog.V(4).Infof("failed to start datacenter node storage manager %v", err)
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

	if s.RunOnce {
		return nil
	}

	<-done
	return nil
}

func startNodeletServe(nlb nodelet.NodeletBootstrap, assemblyCfg *config.AssemblyConfig, nodeCfg *componentconfig.NodeletConfiguration, nodeDeps *nodelet.NodeletDeps) {
	// start the nodelet server
	go wait.Until(func() {
		nlb.ListenAndServe(net.ParseIP(nodeCfg.Address), uint(nodeCfg.Port), nodeDeps.TLSOptions, nodeDeps.Auth, nodeCfg.EnableDebuggingHandlers, nodeCfg.EnableContentionProfiling)
	}, 0, wait.NeverStop)
}
func newJobWorkers(nlb nodelet.NodeletBootstrap) map[v1.JobGroupType]JobInterface {
	runtimes := nlb.Runtime()
	jobGroups := make(map[v1.JobGroupType]JobInterface, 0)
	jobGroups[v1.AssemblyJob] = jobassembly.NewAssemblyJob(nodeDeps.AranClient, runtimes)
	return jobGroups
}

func startJobControllers(nlb nodelet.NodeletBootstrap, done <-chan struct{}) error {
	nodeName := getNodeName(nodeutil.GetHostname(s.HostnameOverride))
	jobGroups := newJobWorkers(nlb)
	jobCtrl := jobs.NewJobController(nodeDeps.AranClient, nodeDeps.Recorder, nodeName, jobGroups)

  jobCtrl.Run(done)

	return jobCtrl
}
