// Copyright (c) 2018 Rio Advancement Inc.

// Package app implements a Server object for running the scheduler.
package app

import (
	"fmt"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	goruntime "runtime"
	"strconv"

	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"

	"gitlab.com/rioos/beedi/cmd/rio-scheduler/app/options"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection/resourcelock"
	// "gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/configz"
	_ "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithmprovider"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/factory"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// NewSchedulerCommand creates a *cobra.Command object with default parameters
func NewSchedulerCommand() *cobra.Command {
	s := options.NewSchedulerServer()
	s.AddFlags(pflag.CommandLine)
	cmd := &cobra.Command{
		Use: "rioos-scheduler",
		Long: `The rioos scheduler is a policy-rich, topology-aware,
workload-specific function that significantly impacts availability, performance,
and capacity. The scheduler needs to take into account individual and collective
resource requirements, quality of service requirements, hardware/software/policy
constraints, affinity and anti-affinity specifications, data locality, inter-workload
interference, deadlines, and so on. Workload-specific requirements will be exposed
through the API as necessary.`,
		Run: func(cmd *cobra.Command, args []string) {
		},
	}

	return cmd
}

// Run runs the specified SchedulerServer.  This should never exit.
func Run(s *options.SchedulerServer) error {
	arancli, clientBuilder, err := createClient(s)
	if err != nil {
		return fmt.Errorf("unable to create rioos client: %v", err)
	}
	versionedClient := clientBuilder.ClientOrDie("scheduler-shared-informers")
	recorder := createRecorder(arancli, s)

	dummyinformerFactory := informers.NewSharedInformerFactory(versionedClient, 0)

	informerFactorynode := informers.NewSharedInformerFactory(versionedClient, 0)

	// cache only non-terminal assemblys
	assemblyInformer := factory.NewAssemblyInformer(versionedClient, 0)
	serviceInformer := factory.NewServiceInformer(versionedClient, 0)
	buildInformer := factory.NewBuildInformer(versionedClient, 0)

	sched, err := CreateScheduler(
		s,
		versionedClient,
		informerFactorynode.Core().V1().Nodes(),
		assemblyInformer,
		dummyinformerFactory.Core().V1().AssemblyFactorys(),
		dummyinformerFactory.Core().V1().PersistentVolumes(),
		dummyinformerFactory.Core().V1().PersistentVolumeClaims(),
		dummyinformerFactory.Core().V1().ReplicationControllers(),
		dummyinformerFactory.Extensions().V1beta1().ReplicaSets(),
		serviceInformer,
		buildInformer,
		recorder,
	)
	if err != nil {
		return fmt.Errorf("error creating scheduler: %v", err)
	}
	go startHTTP(s)

	stop := make(chan struct{})
	defer close(stop)
	go assemblyInformer.Informer().Run(stop)
	go serviceInformer.Informer().Run(stop)
	// go buildInformer.Informer().Run(stop)
	informerFactorynode.Start(stop)

	// we dont need these informers to start
	// informerFactory.Start(stop)
	// Waiting for all cache to sync before scheduling.
	informerFactorynode.WaitForCacheSync(stop)
	// controller.WaitForCacheSync("scheduler", stop, assemblyInformer.Informer().HasSynced)
	run := func(_ <-chan struct{}) {
		go sched.RunAssembly()
		go sched.RunService()
		// go sched.RunBuild()
		select {}
	}

	if !s.LeaderElection.LeaderElect {
		run(nil)
		panic("unreachable")
	}

	id, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("unable to get hostname: %v", err)
	}

	rl, err := resourcelock.New(s.LeaderElection.ResourceLock,
		s.LockObjectNamespace,
		s.LockObjectName,
		arancli,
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
				glog.Fatalf("lost master")
			},
		},
	})

	panic("unreachable")
}

func startHTTP(s *options.SchedulerServer) {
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
	if c, err := configz.New("componentconfig"); err == nil {
		c.Set(s.RioSchedulerConfiguration)
	} else {
		glog.Errorf("unable to register configz: %s", err)
	}
	configz.InstallHandler(mux)
	mux.Handle("/metrics", prometheus.Handler())

	server := &http.Server{
		Addr:    net.JoinHostPort(s.Address, strconv.Itoa(int(s.Port))),
		Handler: mux,
	}
	glog.Fatal(server.ListenAndServe())
}
