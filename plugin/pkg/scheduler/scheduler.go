/*Copyright (c) 2018 Rio Advancement Inc.*/

package scheduler

import (
	"encoding/json"
	// "fmt"
	// "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	// buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/core"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/metrics"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"strings"
	// "time"

	"github.com/golang/glog"
	// pp "gitlab.com/rioos/beedi/pkg/beautify"
)

const (
	InsufficientNetwork = "network(s) not available in the region"
	InsufficientIPs     = "All network IPs filled in the region"
	InsufficientCPU     = "Node didn't have enough resource: cpu"
	InsufficientMemory  = "Node didn't have enough resource: memory"
	InsufficientGPU     = "Node didn't have enough resource: alpha.rioos.sh/nvidia-gpu"
	UnavailableNode     = "no nodes available to schedule assemblys"
)

// Binder knows how to write a binding.
type Binder interface {
	Bind(binding *v1.Binding) error
}

// Scheduler watches for new unscheduled assemblys. It attempts to find
// nodes that they fit on and writes bindings back to the api server.
type Scheduler struct {
	config *Config
}

// StopEverything closes the scheduler config's StopEverything channel, to shut
// down the Scheduler.
func (sched *Scheduler) StopEverything() {
	close(sched.config.StopEverything)
}

// Configurator defines I/O, caching, and other functionality needed to
// construct a new scheduler. An implementation of this can be seen in
// factory.go.
type Configurator interface {
	GetPriorityFunctionConfigs(priorityKeys sets.String) ([]algorithm.PriorityConfig, error)
	GetPriorityMetadataProducer() (algorithm.MetadataProducer, error)
	GetPredicateMetadataProducer() (algorithm.MetadataProducer, error)
	GetPredicates(predicateKeys sets.String) (map[string]algorithm.FitPredicate, error)
	GetHardAssemblyAffinitySymmetricWeight() int
	GetSchedulerName() string
	MakeDefaultErrorFunc(backoff *util.AssemblyBackoff, assemblyQueue *cache.FIFO) func(assembly *v1.Assembly, err error)

	// Probably doesn't need to be public.  But exposed for now in case.
	ResponsibleForAssembly(assembly *v1.Assembly) bool

	// Needs to be exposed for things like integration tests where we want to make fake nodes.
	GetNodeLister() corelisters.NodeLister
	GetClient() clientset.Interface
	GetScheduledAssemblyLister() corelisters.AssemblyLister

	Create() (*Config, error)
	CreateFromProvider(providerName string) (*Config, error)
	CreateFromConfig(policy schedulerapi.Policy) (*Config, error)
	CreateFromKeys(predicateKeys, priorityKeys sets.String, extenders []algorithm.SchedulerExtender) (*Config, error)
}

// Config is an implementation of the Scheduler's configured input data.
// TODO over time we should make this struct a hidden implementation detail of the scheduler.
type Config struct {
	// It is expected that changes made via SchedulerCache will be observed
	// by NodeLister and Algorithm.
	SchedulerCache schedulercache.Cache
	// Ecache is used for optimistically invalid affected cache items after
	// successfully binding a assembly
	Ecache     *core.EquivalenceCache
	NodeLister algorithm.NodeLister
	Algorithm  algorithm.ScheduleAlgorithm
	Binder     Binder

	ApiClient clientset.Interface

	Managers map[string]SchedulerManager

	// Recorder is the EventRecorder to use
	Recorder record.EventRecorder

	// Close this to shut down the scheduler.
	StopEverything chan struct{}
}

// NewFromConfigurator returns a new scheduler that is created entirely by the Configurator.  Assumes Create() is implemented.
// Supports intermediate Config mutation for now if you provide modifier functions which will run after Config is created.
func NewFromConfigurator(c Configurator, modifiers ...func(c *Config)) (*Scheduler, error) {
	cfg, err := c.Create()
	if err != nil {
		return nil, err
	}
	// Mutate it if any functions were provided, changes might be required for certain types of tests (i.e. change the recorder).
	for _, modifier := range modifiers {
		modifier(cfg)
	}
	// From this point on the config is immutable to the outside.
	s := &Scheduler{
		config: cfg,
	}
	metrics.Register()
	return s, nil
}

func (sched *Scheduler) Run() {
	for name, mgr := range sched.config.Managers {
		go mgr.Run(sched)
		glog.Infof("Manager (%s) scheduler started", name)
	}
}

// Config return scheduler's config pointer. It is exposed for testing purposes.
func (sched *Scheduler) Config() *Config {
	return sched.config
}

// schedule implements the scheduling algorithm and returns the suggested host.
func (sched *Scheduler) schedule(assemblyfactory *v1.AssemblyFactory) (string, error) {
	assemblyfactory.Spec = &v1.AssemblyFactorySpec{}
	host, err := sched.config.Algorithm.Schedule(assemblyfactory, sched.config.NodeLister)
	if err != nil {
		//Error only handle for test-case
		// sched.config.Error(sched.config.NextAssembly(), err)
		glog.V(1).Infof("Failed to schedule assembly: %v/%v", assemblyfactory.Account, assemblyfactory.Name)
		sched.config.Recorder.Eventf(assemblyfactory, nil, v1.EventTypeWarning, events.FailedScheduling, "Failed to schedule assembly: %v", err)
		return "", err
	}
	return host, err
}

func handleResourceError(err string) []string {
	var failedResource []string
	if strings.Contains(err, InsufficientNetwork) || strings.Contains(err, InsufficientIPs) {
		failedResource = append(failedResource, "network")
	}
	if strings.Contains(err, InsufficientCPU) {
		failedResource = append(failedResource, "cpu")
	}
	if strings.Contains(err, InsufficientMemory) {
		failedResource = append(failedResource, "memory")
	}
	if strings.Contains(err, InsufficientGPU) {
		failedResource = append(failedResource, "gpu")
	}
	return failedResource
}

func (sched *Scheduler) createJob(job *jobv1.Job) error {
	if jjson, err := json.Marshal(job); err != nil {
		glog.V(4).Infof("Job  json create err %s", err.Error())
	} else {
		glog.V(4).Infof("Job full create  %s", string(jjson))
	}
	_, err := sched.config.ApiClient.JobV1().Jobs().Create(job)
	if err != nil {
		glog.V(1).Infof("Failed to create job : %v/%v", job.Name, job.Status.Phase)
	}
	return err
}
