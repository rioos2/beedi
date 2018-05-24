/*Copyright (c) 2018 Rio Advancement Inc.*/

package scheduler

import (
	"encoding/json"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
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
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"strings"
	"time"

	"github.com/golang/glog"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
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

// AssemblyConditionUpdater updates the condition of a assembly based on the passed
// AssemblyCondition
type AssemblyConditionUpdater interface {
	Update(assembly *v1.Assembly, assemblyCondition *v1.AssemblyCondition) error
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
	// AssemblyConditionUpdater is used only in case of scheduling errors. If we succeed
	// with scheduling, AssemblyScheduled condition will be updated in apiserver in /bind
	// handler so that binding and setting AssemblyCondition it is atomic.
	AssemblyConditionUpdater AssemblyConditionUpdater

	// NextAssembly should be a function that blocks until the next assembly
	// is available. We don't use a channel for this, because scheduling
	// a assembly may take some amount of time and we don't want assemblys to get
	// stale while they sit in a channel.
	NextAssembly func() *v1.Assembly

	// WaitForCacheSyncAssembly waits for scheduler cache to populate.
	// It returns true if it was successful, false if the controller should shutdown.
	WaitForCacheSyncAssembly func() bool

	// NextBuild should be a function that blocks until the next service
	// is available. We don't use a channel for this, because scheduling
	// a service may take some amount of time and we don't want services to get
	// stale while they sit in a channel.
	NextBuild func() *buildapi.Build

	// WaitForCacheSyncBuild waits for scheduler cache to populate.
	// It returns true if it was successful, false if the controller should shutdown.
	WaitForCacheSyncBuild func() bool

	// NextService should be a function that blocks until the next service
	// is available. We don't use a channel for this, because scheduling
	// a service may take some amount of time and we don't want services to get
	// stale while they sit in a channel.
	NextService func() *v1.Service

	// WaitForCacheSyncService waits for scheduler cache to populate.
	// It returns true if it was successful, false if the controller should shutdown.
	WaitForCacheSyncService func() bool

	// Error is called if there is an error. It is passed the assembly in
	// question, and the error
	Error func(*v1.Assembly, error)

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

// Run begins watching and scheduling. It waits for cache to be synced, then starts a goroutine and returns immediately.
func (sched *Scheduler) RunAssembly() {
	glog.V(4).Infof("Starting scheduler assembly worker")

	if !sched.config.WaitForCacheSyncAssembly() {
		return
	}

	go wait.Until(sched.scheduleAssembly, 0, sched.config.StopEverything)
	glog.V(4).Infof("Starting scheduler assembly worker OK")

}

func (sched *Scheduler) RunService() {
	glog.V(4).Infof("Starting scheduler service worker")
	if !sched.config.WaitForCacheSyncService() {
		return
	}

	go wait.Until(sched.scheduleService, 0, sched.config.StopEverything)
	glog.V(4).Infof("Starting scheduler service worker OK")
}

func (sched *Scheduler) RunBuild() {
	glog.V(4).Infof("Starting scheduler build worker")
	if !sched.config.WaitForCacheSyncBuild() {
		return
	}
	glog.V(4).Infof("Start scheduler build worker ")
	go wait.Until(sched.scheduleBuild, 0, sched.config.StopEverything)
	glog.V(4).Infof("Start scheduler build worker OK")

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
		glog.V(1).Infof("Failed to schedule assembly: %v/%v", assemblyfactory.Namespace, assemblyfactory.Name)
		sched.config.Recorder.Eventf(assemblyfactory, nil, v1.EventTypeWarning, events.FailedScheduling, "Failed to schedule assembly: %v", err)
		return "", err
	}
	return host, err
}

// assume signals to the cache that a assembly is already in the cache, so that binding can be asnychronous.
func (sched *Scheduler) assumeAssembly(assembly *v1.Assembly, host string) error {
	// Optimistically assume that the binding will succeed and send it to apiserver
	// in the background.
	// If the binding fails, scheduler will release resources allocated to assumed assembly
	// immediately.
	assumed := *assembly
	if assumed.Metadata == nil {
		assumed.Metadata = make(map[string]string, 0)
	}
	assumed.Metadata[v1.RioosAssemblyNode] = host
	assumed.Status.Phase = v1.AssemblyScheduled
	if err := sched.config.SchedulerCache.AssumeAssembly(&assumed); err != nil {
		glog.Errorf("scheduler cache AssumeAssembly failed: %v", err)
		// TODO: This means that a given assembly is already in cache (which means it
		// is either assumed or already added). This is most probably result of a
		// BUG in retrying logic. As a temporary workaround (which doesn't fully
		// fix the problem, but should reduce its impact), we simply return here,
		// as binding doesn't make sense anyway.
		// This should be fixed properly though.
		return err
	}

	// Optimistically assume that the binding will succeed, so we need to invalidate affected
	// predicates in equivalence cache.
	// If the binding fails, these invalidated item will not break anything.
	if sched.config.Ecache != nil {
		sched.config.Ecache.InvalidateCachedPredicateItemForAssemblyAdd(assembly, host)
	}

	return nil
}

// assume signals to the cache that a assembly is already in the cache, so that binding can be asnychronous.
func (sched *Scheduler) assumeBuild(build *buildapi.Build, host string) error {
	// Optimistically assume that the binding will succeed and send it to apiserver
	// in the background.
	// If the binding fails, scheduler will release resources allocated to assumed assembly
	// immediately.
	assumed := *build
	if assumed.Metadata == nil {
		assumed.Metadata = make(map[string]string, 0)
	}
	assumed.Metadata[v1.RioosAssemblyNode] = host
	assumed.Status.Phase = buildapi.BuildPhaseScheduled
	if err := sched.config.SchedulerCache.AssumeBuild(&assumed); err != nil {
		glog.Errorf("scheduler cache AssumeBuild failed: %v", err)
		// TODO: This means that a given assembly is already in cache (which means it
		// is either assumed or already added). This is most probably result of a
		// BUG in retrying logic. As a temporary workaround (which doesn't fully
		// fix the problem, but should reduce its impact), we simply return here,
		// as binding doesn't make sense anyway.
		// This should be fixed properly though.
		return err
	}

	// Optimistically assume that the binding will succeed, so we need to invalidate affected
	// predicates in equivalence cache.
	// If the binding fails, these invalidated item will not break anything.
	// if sched.config.Ecache != nil {
	// 	sched.config.Ecache.InvalidateCachedPredicateItemForAssemblyAdd(build, host)
	// }

	return nil
}

// assume signals to the cache that a assembly is already in the cache, so that binding can be asnychronous.
func (sched *Scheduler) assumeService(service *v1.Service, host string) error {
	// Optimistically assume that the binding will succeed and send it to apiserver
	// in the background.
	// If the binding fails, scheduler will release resources allocated to assumed assembly
	// immediately.
	assumed := *service
	if assumed.Metadata == nil {
		assumed.Metadata = make(map[string]string, 0)
	}
	assumed.Metadata[v1.RioosAssemblyNode] = host
	assumed.Status.Phase = v1.ServiceScheduled
	if err := sched.config.SchedulerCache.AssumeService(&assumed); err != nil {
		glog.Errorf("scheduler cache AssumeService failed: %v", err)
		// TODO: This means that a given assembly is already in cache (which means it
		// is either assumed or already added). This is most probably result of a
		// BUG in retrying logic. As a temporary workaround (which doesn't fully
		// fix the problem, but should reduce its impact), we simply return here,
		// as binding doesn't make sense anyway.
		// This should be fixed properly though.
		return err
	}

	// Optimistically assume that the binding will succeed, so we need to invalidate affected
	// predicates in equivalence cache.
	// If the binding fails, these invalidated item will not break anything.
	// if sched.config.Ecache != nil {
	// 	sched.config.Ecache.InvalidateCachedPredicateItemForAssemblyAdd(build, host)
	// }

	return nil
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

// scheduleOne does the entire scheduling workflow for a single assembly.  It is serialized on the scheduling algorithm's host fitting.
func (sched *Scheduler) scheduleAssembly() {
	assembly := sched.config.NextAssembly()
	glog.V(4).Infof("Attempting to schedule assembly: %v/%v", assembly.Account, assembly.Name)
	if assembly.DeletedAt != "" {
		sched.config.Recorder.Eventf(assembly, nil, v1.EventTypeWarning, events.FailedScheduling, "Skip schedule deleting assembly: %v/%v", assembly.Namespace, assembly.Name)
		glog.V(3).Infof("Skip schedule deleting assembly: %v/%v", assembly.Namespace, assembly.Name)
		return
	}

	if assembly.Status.Phase != v1.AssemblyPending {
		glog.V(3).Infof("Skip schedule assembly: %v/%v because of state  %v", assembly.Account, assembly.Name, assembly.Status.Phase)
		return
	}
	// Synchronously attempt to find a fit for the assembly.

	start := time.Now()
	af := &v1.AssemblyFactory{}
	if assembly.Spec.AssemblyFactory != nil {
		af = assembly.Spec.AssemblyFactory
	} else {
		factory_id := assembly.ParentId()
		assemblyfactory, err := sched.config.ApiClient.Core().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
		if err != nil {
			glog.V(4).Infof("Error getting assembly factory (%s) from assembly : %s", factory_id, err)
			return
		}
		af = assemblyfactory
	}
	glog.V(3).Infof("Attempting to schedule assembly: %v/%v OK", assembly.Account, assembly.Name)
	suggestedHost, err := sched.schedule(af)
	metrics.SchedulingAlgorithmLatency.Observe(metrics.SinceInMicroseconds(start))
	if err != nil {
		glog.V(4).Infof("Error in scheduler %v", err)
		if failedResource := handleResourceError(err.Error()); len(failedResource) > 0 {
			assembly.Status.Phase = v1.AssemblyFailed
			assembly.Status.Message = fmt.Sprintf("Resource (%s) is full capacity for location (%s). Contact admin for deploying in another location.  Refer <%s> to setup new location.", failedResource, assembly.ClusterName, apihelpers.RioOSUserReferenceURL)
			assembly.Status.Reason = v1.InsufficientResource
			_, err = sched.config.ApiClient.Core().Assemblys().UpdateStatus(assembly)
		}
		if strings.Contains(err.Error(), UnavailableNode) {
			assembly.Status.Phase = v1.AssemblyFailed
			assembly.Status.Reason = v1.NoNodesAvailable
			assembly.Status.Message = fmt.Sprintf("Assembly [%s] failed to schedule. err: %s", assembly.Name, err)
			_, err = sched.config.ApiClient.Core().Assemblys().UpdateStatus(assembly)
		} else {
			assembly.Status.Phase = v1.AssemblyFailed
			assembly.Status.Message = fmt.Sprintf("Assembly [%s] failed to schedule. err: %s", assembly.Name, err)
			_, err = sched.config.ApiClient.Core().Assemblys().UpdateStatus(assembly)
		}
		return
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("suggestedHost %v", suggestedHost), "green", "", "bold"))
	// Tell the cache to assume that a assembly now is running on a given node, even though it hasn't been bound yet.
	// This allows us to keep scheduling without waiting on binding to occur.
	// RioOS TODO: have to fix cache clear
	err = sched.assumeAssembly(assembly, suggestedHost)
	if err != nil {
		return
	}

	bindingStart := time.Now()
	if assembly.Metadata == nil {
		assembly.Metadata = make(map[string]string, 0)
	}
	assembly.Metadata[v1.RioosAssemblyNode] = suggestedHost
	err = sched.updateAssembly(assembly)
	if err != nil {
		return
	}

	if err := sched.createJob(assembly.NewAssemblyJob(jobv1.ActionDeploy)); err != nil {
		glog.V(4).Infof("Failed to create assembly job: %s", err.Error())
		return
	}

	assembly.Status.Phase = v1.AssemblyScheduled
	assembly.Status.Reason = fmt.Sprintf("assembly binded to [%s] host", suggestedHost)
	assembly.Status.Message = fmt.Sprintf("assembly successfully binded to [%s] host", suggestedHost)
	_, err = sched.config.ApiClient.Core().Assemblys().UpdateStatus(assembly)
	if err != nil {
		glog.V(1).Infof("Failed to update assembly stauts update : %v/%v", assembly.Name, assembly.Status.Phase)
		return
	}

	if err := sched.config.SchedulerCache.FinishAssemblyBinding(assembly); err != nil {
		glog.V(4).Infof("scheduler cache FinishBinding failed: %s", err.Error())
	}
	metrics.BindingLatency.Observe(metrics.SinceInMicroseconds(bindingStart))
	sched.config.Recorder.Eventf(assembly, nil, v1.EventTypeNormal, events.Scheduled, "Successfully assigned %v to %v", assembly.Name, suggestedHost)
	glog.V(4).Infof("Attempting to schedule assembly: %v/%v on Host %s ", assembly.Namespace, assembly.Name, suggestedHost)
	return
}

func (sched *Scheduler) updateAssembly(assembly *v1.Assembly) error {
	clonedasm, err := conversion.NewCloner().DeepCopy(assembly)
	if err != nil {
		glog.Errorf("Unable to clone %q assembly object %#v: %v", assembly.Name, assembly, err)
		return err
	}

	originalAsm, ok := clonedasm.(*v1.Assembly)
	if !ok || originalAsm == nil {
		glog.Errorf("Unable to cast %q assembly object %#v to v1.Assembly", assembly.Name, clonedasm)
		return fmt.Errorf("Unable to cast %q assembly object %#v to v1.Assembly", assembly.Name, clonedasm)
	}
	originalAsm.Spec = nil
	originalAsm.ObjectMeta.Initializers = nil
	asmjon, err := json.Marshal(originalAsm)
	if err != nil {
		glog.V(4).Infof("assembly  json full update  err %s", err.Error())
	} else {
		glog.V(4).Infof("assembly  json full update OK  %s", string(asmjon))
	}
	glog.V(4).Infof("[Scheduler] assembly update %v ", originalAsm.Metadata)
	_, err = sched.config.ApiClient.Core().Assemblys().Update(originalAsm)
	if err != nil {
		glog.V(1).Infof("Failed to update assembly (%s) suggested Host : %v", assembly.Name, err)
		return fmt.Errorf("Failed to update assembly (%s) suggested Host : %v", assembly.Name, err)
	}
	return nil
}

// scheduleOne does the entire scheduling workflow for a single service.  It is serialized on the scheduling algorithm's host fitting.
func (sched *Scheduler) scheduleService() {
	service := sched.config.NextService()
	if service.Metadata == nil {
		service.Metadata = make(map[string]string, 0)
	}
	if service.DeletedAt != "" {
		sched.config.Recorder.Eventf(service, nil, v1.EventTypeWarning, events.FailedScheduling, "Skip schedule deleting service: %v/%v", service.Namespace, service.Name)
		glog.V(3).Infof("Skip schedule deleting service: %v/%v", service.Namespace, service.Name)
		return
	}

	if service.Status.Phase != v1.ServicePending {
		glog.V(3).Infof("Skip schedule service: %v/%v because of state  %v", service.Namespace, service.Name, service.Status.Phase)
		return
	}
	glog.V(3).Infof("Attempting to schedule service: %v/%v", service.Namespace, service.Name)

	// Synchronously attempt to find a fit for the service.
	start := time.Now()
	factory_id := service.ParentId()
	assemblyfactory, err := sched.config.ApiClient.Core().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
	if err != nil {
		glog.V(4).Infof("Error getting assembly factory from service %s ", service.Name)
		return
	}

	suggestedHost, err := sched.schedule(assemblyfactory)
	metrics.SchedulingAlgorithmLatency.Observe(metrics.SinceInMicroseconds(start))
	if err != nil {
		return
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("suggestedHost %v", suggestedHost), "green", "", "bold"))
	// Tell the cache to assume that a service now is running on a given node, even though it hasn't been bound yet.
	// This allows us to keep scheduling without waiting on binding to occur.
	err = sched.assumeService(service, suggestedHost)
	if err != nil {
		return
	}
	bindingStart := time.Now()
	service.Metadata[v1.RioosServiceNode] = suggestedHost

	_, err = sched.config.ApiClient.Core().Services().Update(service)
	if err != nil {
		glog.V(1).Infof("Failed to update service suggested Host : %v/%v", service.Name, suggestedHost)
	}

	if err := sched.createJob(service.NewServiceJob(jobv1.ActionDeploy)); err != nil {
		glog.V(4).Infof("Failed to create service job: %s", err.Error())
		return
	}

	service.Status.Phase = v1.ServiceScheduled
	service.Status.Reason = fmt.Sprintf("service binded to [%s] host", suggestedHost)
	service.Status.Message = fmt.Sprintf("service successfully binded to [%s] host", suggestedHost)
	_, err = sched.config.ApiClient.Core().Services().Update(service)
	if err != nil {
		glog.V(1).Infof("Failed to update service stauts : %v/%v", service.Name, service.Status.Phase)
	}

	if err := sched.config.SchedulerCache.FinishServiceBinding(service); err != nil {
		glog.V(4).Infof("scheduler cache FinishBinding failed: %s", err.Error())
	}
	metrics.BindingLatency.Observe(metrics.SinceInMicroseconds(bindingStart))
	sched.config.Recorder.Eventf(service, nil, v1.EventTypeNormal, events.Scheduled, "Successfully assigned %v to %v", service.Name, suggestedHost)
	return
}

// scheduleBuild does the entire scheduling workflow for a single build.  It is serialized on the scheduling algorithm's host fitting.
func (sched *Scheduler) scheduleBuild() {
	build := sched.config.NextBuild()
	glog.V(3).Infof("Sheduler new build to schedule : %v/%v", build.Namespace, build.Name)
	if build.DeletedAt != "" {
		sched.config.Recorder.Eventf(build, nil, v1.EventTypeWarning, events.FailedScheduling, "Skip schedule deleting build: %v/%v", build.Namespace, build.Name)
		glog.V(3).Infof("Skip schedule deleting build: %v/%v", build.Namespace, build.Name)
		return
	}
	if build.Status.Phase != buildapi.BuildPhaseNew {
		glog.V(3).Infof("Skip schedule build: %v/%v because of state  %v", build.Namespace, build.Name, build.Status.Phase)
		return
	}
	glog.V(3).Infof("Attempting to schedule build: %v/%v", build.Namespace, build.Name)

	// if build.IsStorageReady() {
	// 	glog.V(4).Infof("primary storage for machine (%s) is not ready", build.Name)
	// 	return
	// }

	// Synchronously attempt to find a fit for the build.
	start := time.Now()
	factory_id := build.AssemblyFactoryID()
	assemblyfactory, err := sched.config.ApiClient.Core().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
	if err != nil {
		glog.V(4).Infof("Error getting assembly factory from build %s ", build.Name)
		return
	}

	suggestedHost, err := sched.schedule(assemblyfactory)
	metrics.SchedulingAlgorithmLatency.Observe(metrics.SinceInMicroseconds(start))
	if err != nil {
		return
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("suggestedHost %v", suggestedHost), "green", "", "bold"))
	// Tell the cache to assume that a build now is running on a given node, even though it hasn't been bound yet.
	// This allows us to keep scheduling without waiting on binding to occur.

	err = sched.assumeBuild(build, suggestedHost)
	if err != nil {
		return
	}

	bindingStart := time.Now()
	if build.Metadata == nil {
		build.Metadata = map[string]string{}
	}
	build.Metadata[buildapi.RioosBuildNode] = suggestedHost

	_, err = sched.config.ApiClient.BuildV1().Builds().Update(build)
	if err != nil {
		glog.V(1).Infof("Failed to update build suggested Host : %v/%v", build.Name, suggestedHost)
	}

	if err := sched.createJob(build.NewBuildJob(jobv1.ActionCreate)); err != nil {
		glog.V(4).Infof("Failed to create build job: %s", err.Error())
		return
	}

	build.Status.Phase = buildapi.BuildPhaseScheduled
	build.Status.Reason = buildapi.StatusReasonBuildNodeScheduled
	build.Status.Message = fmt.Sprintf("build successfully binded to [%s] host", suggestedHost)
	_, err = sched.config.ApiClient.BuildV1().Builds().UpdateStatus(build)
	if err != nil {
		glog.V(1).Infof("Failed to update build stauts update : %v/%v", build.Name, build.Status.Phase)
	}

	if err := sched.config.SchedulerCache.FinishBuildBinding(build); err != nil {
		glog.V(4).Infof("Scheduler cache FinishBinding failed: %s", err.Error())
	}
	metrics.BindingLatency.Observe(metrics.SinceInMicroseconds(bindingStart))
	sched.config.Recorder.Eventf(build, nil, v1.EventTypeNormal, events.Scheduled, "Successfully assigned %v to %v", build.Name, suggestedHost)
	return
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
