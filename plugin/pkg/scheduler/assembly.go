/*Copyright (c) 2018 Rio Advancement Inc.*/

package scheduler

import (
	"encoding/json"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	helperv2 "gitlab.com/rioos/beedi/pkg/apis/apihelpers/utils"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	// corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	// schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/core"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/metrics"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"strings"
	"time"

	"github.com/golang/glog"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
)

// AssemblyConditionUpdater updates the condition of a assembly based on the passed
// AssemblyCondition
type AssemblyConditionUpdater interface {
	Update(assembly *v1.Assembly, assemblyCondition *v1.AssemblyCondition) error
}

type AssemblyScheduler struct {
	apiClient clientset.Interface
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
	WaitForCacheSync func() bool

	// Error is called if there is an error. It is passed the assembly in
	// question, and the error
	Error func(*v1.Assembly, error)

	// recorder is the EventRecorder to use
	recorder  record.EventRecorder
	scheduler *Scheduler
}

func (sched *AssemblyScheduler) New(
	client clientset.Interface,
	conditionUpdater AssemblyConditionUpdater,
	nextAssembly func() *v1.Assembly,
	waitForCacheSync func() bool,
	errorFunc func(*v1.Assembly, error),
	recorder record.EventRecorder,
) *AssemblyScheduler {
	return &AssemblyScheduler{
		apiClient:                client,
		AssemblyConditionUpdater: conditionUpdater,
		NextAssembly:             nextAssembly,
		WaitForCacheSync:         waitForCacheSync,
		Error:                    errorFunc,
		recorder:                 recorder,
	}
}

// Run begins watching and scheduling. It waits for cache to be synced, then starts a goroutine and returns immediately.
func (sched *AssemblyScheduler) Run(schedconf *Scheduler) {
	glog.V(4).Infof("Starting scheduler assembly worker")
	sched.scheduler = schedconf
	if !sched.WaitForCacheSync() {
		return
	}

	go wait.Until(sched.schedule, 0, sched.scheduler.config.StopEverything)
	glog.V(4).Infof("Starting scheduler assembly worker OK")

}

// scheduleOne does the entire scheduling workflow for a single assembly.  It is serialized on the scheduling algorithm's host fitting.
func (sched *AssemblyScheduler) schedule() {
	assembly := sched.NextAssembly()
	glog.V(4).Infof("Attempting to schedule assembly: %v/%v", assembly.Account, assembly.Name)
	if assembly.DeletedAt != "" {
		sched.recorder.Eventf(assembly, nil, v1.EventTypeWarning, events.FailedScheduling, "Skip schedule deleting assembly: %v/%v", assembly.Namespace, assembly.Name)
		glog.V(3).Infof("Skip schedule deleting assembly: %v/%v", assembly.Namespace, assembly.Name)
		return
	}

	if assembly.Status.Phase != v1.AssemblyPending {
		glog.V(3).Infof("Skip schedule assembly: %v/%v because of state  %v", assembly.Account, assembly.Name, assembly.Status.Phase)
		return
	}
	// Synchronously attempt to find a fit for the assembly.

	start := time.Now()
	var af *v1.CommonFactory
	if assembly.Spec.AssemblyFactory != nil {
		af = helperv2.AssemblyFactoryToCommonFactory(assembly.Spec.AssemblyFactory)
	}
	if assembly.Spec.BlockChainFactory != nil {
		af = helperv2.BlockchainFactoryToCommonFactory(assembly.Spec.BlockChainFactory)
	}

	if af == nil {
		factory_id := assembly.ParentId()
		if len(factory_id) > 0 {
			assemblyfactory, err := sched.apiClient.Core().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
			if err != nil {
				glog.V(4).Infof("Error getting assembly factory (%s) from assembly err: %s", factory_id, err)
				return
			}
			glog.Infof("Schedule assembly(%s) based on assembly factory (%s)", assembly.Name, factory_id)

			af = helperv2.AssemblyFactoryToCommonFactory(assemblyfactory)
		} else {
			factoryname, factory_id := apihelpers.GetOwnerReference(assembly, apihelpers.GetKind(v1.BlockChainFactory{}))
			factory, err := sched.apiClient.Core().BlockChainFactorys().Get(factory_id, metav1.GetOptions{})
			if err != nil {
				glog.V(4).Infof("Error getting blockchain factory (%s) from assembly err: %s", factory_id, err)
				return
			}
			af = helperv2.BlockchainFactoryToCommonFactory(factory)
			glog.Infof("Schedule assembly(%s) based on blockchain factory (%s)", assembly.Name, factoryname)
		}
	}
	if af == nil {
		glog.Errorf("Unable to find assembly owner, Supported kind are [AssemblyFactory, BlockChainFactory]")
		return
	}
	glog.V(3).Infof("Attempting to schedule assembly: %v/%v OK", assembly.Account, assembly.Name)
	suggestedHost, err := sched.scheduler.schedule(af)

	metrics.SchedulingAlgorithmLatency.Observe(metrics.SinceInMicroseconds(start))
	if err != nil {
		glog.V(4).Infof("Error in scheduler %v", err)
		if failedResource := handleResourceError(err.Error()); len(failedResource) > 0 {
			assembly.Status.Phase = v1.AssemblyFailed
			assembly.Status.Message = fmt.Sprintf("Resource (%s) is full capacity for location (%s). Contact admin for deploying in another location.  Refer <%s> to setup new location.", failedResource, assembly.ClusterName, apihelpers.RioOSUserReferenceURL)
			assembly.Status.Reason = v1.InsufficientResource
			if _, err := sched.apiClient.Core().Assemblys().UpdateStatus(assembly); err != nil {
				glog.V(4).Infof("Failed to update assembly status %v", err)
			}
			return
		}
		if strings.Contains(err.Error(), UnavailableNode) {
			assembly.Status.Phase = v1.AssemblyFailed
			assembly.Status.Reason = v1.NoNodesAvailable
			assembly.Status.Message = fmt.Sprintf("Assembly [%s] failed to schedule. err: %s", assembly.Name, err)
			_, err = sched.apiClient.Core().Assemblys().UpdateStatus(assembly)
		} else {
			assembly.Status.Phase = v1.AssemblyFailed
			assembly.Status.Message = fmt.Sprintf("Assembly [%s] failed to schedule. err: %s", assembly.Name, err)
			_, err = sched.apiClient.Core().Assemblys().UpdateStatus(assembly)
		}
		return
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("suggestedHost %v", suggestedHost), "green", "", "bold"))
	// Tell the cache to assume that a assembly now is running on a given node, even though it hasn't been bound yet.
	// This allows us to keep scheduling without waiting on binding to occur.
	// RioOS TODO: have to fix cache clear
	err = sched.assume(assembly, suggestedHost)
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

	if err := sched.scheduler.createJob(assembly.NewAssemblyJob(jobv1.ActionDeploy)); err != nil {
		glog.V(4).Infof("Failed to create assembly job: %s", err.Error())
		return
	}

	assembly.Status.Phase = v1.AssemblyScheduled
	assembly.Status.Reason = fmt.Sprintf("assembly binded to [%s] host", suggestedHost)
	assembly.Status.Message = fmt.Sprintf("assembly successfully binded to [%s] host", suggestedHost)
	_, err = sched.apiClient.Core().Assemblys().UpdateStatus(assembly)
	if err != nil {
		glog.V(1).Infof("Failed to update assembly stauts update : %v/%v", assembly.Name, assembly.Status.Phase)
		return
	}

	if err := sched.scheduler.config.SchedulerCache.FinishBinding(assembly); err != nil {
		glog.V(4).Infof("scheduler cache FinishBinding failed: %s", err.Error())
	}
	metrics.BindingLatency.Observe(metrics.SinceInMicroseconds(bindingStart))
	sched.recorder.Eventf(assembly, nil, v1.EventTypeNormal, events.Scheduled, "Successfully assigned %v to %v", assembly.Name, suggestedHost)
	glog.V(4).Infof("Attempting to schedule assembly: %v/%v on Host %s ", assembly.Namespace, assembly.Name, suggestedHost)
	return
}

// assume signals to the cache that a assembly is already in the cache, so that binding can be asnychronous.
func (sched *AssemblyScheduler) assume(obj interface{}, host string) error {
	assembly, _ := obj.(*v1.Assembly)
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
	if err := sched.scheduler.config.SchedulerCache.Assume(&assumed); err != nil {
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
	if sched.scheduler.config.Ecache != nil {
		sched.scheduler.config.Ecache.InvalidateCachedPredicateItemForAssemblyAdd(assembly, host)
	}

	return nil
}

func (sched *AssemblyScheduler) updateAssembly(assembly *v1.Assembly) error {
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
	_, err = sched.apiClient.Core().Assemblys().Update(originalAsm)
	if err != nil {
		glog.V(1).Infof("Failed to update assembly (%s) suggested Host : %v", assembly.Name, err)
		return fmt.Errorf("Failed to update assembly (%s) suggested Host : %v", assembly.Name, err)
	}
	return nil
}
