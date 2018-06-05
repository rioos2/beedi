/*Copyright (c) 2018 Rio Advancement Inc.*/

package scheduler

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	helperv2 "gitlab.com/rioos/beedi/pkg/apis/apihelpers/utils"
	"gitlab.com/rioos/beedi/pkg/apis/build/v1"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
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
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"time"

	"github.com/golang/glog"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
)

type BuildScheduler struct {
	apiClient clientset.Interface
	// // BuildConditionUpdater is used only in case of scheduling errors. If we succeed
	// // with scheduling, BuildScheduled condition will be updated in apiserver in /bind
	// // handler so that binding and setting BuildCondition it is atomic.
	// BuildConditionUpdater BuildConditionUpdater

	// NextAssembly should be a function that blocks until the next assembly
	// is available. We don't use a channel for this, because scheduling
	// a assembly may take some amount of time and we don't want assemblys to get
	// stale while they sit in a channel.
	NextBuild func() *v1.Build

	// WaitForCacheSyncAssembly waits for scheduler cache to populate.
	// It returns true if it was successful, false if the controller should shutdown.
	WaitForCacheSync func() bool

	// Error is called if there is an error. It is passed the assembly in
	// question, and the error
	Error func(*v1.Build, error)

	// recorder is the EventRecorder to use
	recorder record.EventRecorder

	scheduler *Scheduler
}

func (sched *BuildScheduler) New(
	client clientset.Interface,
	nextBuild func() *v1.Build,
	waitForCacheSync func() bool,
	// errorFunc func(*v1.Build, error),
	recorder record.EventRecorder,
) *BuildScheduler {
	return &BuildScheduler{
		apiClient:        client,
		NextBuild:        nextBuild,
		WaitForCacheSync: waitForCacheSync,
		// Error:            errorFunc,
		recorder: recorder,
	}
}

func (sched *BuildScheduler) Run(schedconf *Scheduler) {
	glog.V(4).Infof("Starting scheduler build worker")
	sched.scheduler = schedconf

	if !sched.WaitForCacheSync() {
		return
	}
	glog.V(4).Infof("Start scheduler build worker ")
	go wait.Until(sched.schedule, 0, sched.scheduler.config.StopEverything)
	glog.V(4).Infof("Start scheduler build worker OK")

}

// assume signals to the cache that a assembly is already in the cache, so that binding can be asnychronous.
func (sched *BuildScheduler) assume(obj interface{}, host string) error {
	build, _ := obj.(*buildapi.Build)
	// Optimistically assume that the binding will succeed and send it to apiserver
	// in the background.
	// If the binding fails, scheduler will release resources allocated to assumed assembly
	// immediately.
	assumed := *build
	if assumed.Metadata == nil {
		assumed.Metadata = make(map[string]string, 0)
	}
	assumed.Metadata[corev1.RioosAssemblyNode] = host
	assumed.Status.Phase = buildapi.BuildPhaseScheduled
	if err := sched.scheduler.config.SchedulerCache.Assume(&assumed); err != nil {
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
	// if sched.scheduler.config.Ecache != nil {
	// 	sched.scheduler.config.Ecache.InvalidateCachedPredicateItemForAssemblyAdd(build, host)
	// }

	return nil
}

// scheduleBuild does the entire scheduling workflow for a single build.  It is serialized on the scheduling algorithm's host fitting.
func (sched *BuildScheduler) schedule() {
	build := sched.NextBuild()
	glog.V(3).Infof("Sheduler new build to schedule : %v/%v", build.Account, build.Name)
	if build.DeletedAt != "" {
		sched.recorder.Eventf(build, nil, corev1.EventTypeWarning, events.FailedScheduling, "Skip schedule deleting build: %v/%v", build.Account, build.Name)
		glog.V(3).Infof("Skip schedule deleting build: %v/%v", build.Account, build.Name)
		return
	}
	if build.Status.Phase != buildapi.BuildPhaseNew {
		glog.V(3).Infof("Skip schedule build: %v/%v because of state  %v", build.Account, build.Name, build.Status.Phase)
		return
	}
	glog.V(3).Infof("Attempting to schedule build: %v/%v", build.Account, build.Name)

	// if build.IsStorageReady() {
	// 	glog.V(4).Infof("primary storage for machine (%s) is not ready", build.Name)
	// 	return
	// }

	// Synchronously attempt to find a fit for the build.
	start := time.Now()
	var cf *corev1.CommonFactory
	if _, factory_id := apihelpers.GetOwnerReference(build, apihelpers.GetKind(corev1.AssemblyFactory{})); len(factory_id) > 0 {
		assemblyfactory, err := sched.apiClient.Core().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
		if err != nil {
			glog.V(4).Infof("Error getting assembly factory from build (%s) err: %v", build.Name, err)
			return
		}
		cf = helperv2.AssemblyFactoryToCommonFactory(assemblyfactory)
	} else if _, factory_id := apihelpers.GetOwnerReference(build, apihelpers.GetKind(corev1.BlockChainFactory{})); len(factory_id) > 0 {
		factory, err := sched.apiClient.Core().BlockChainFactorys().Get(factory_id, metav1.GetOptions{})
		if err != nil {
			glog.V(4).Infof("Error getting blockchain factory from build (%s) err: %v", build.Name, err)
			return
		}
		cf = helperv2.BlockchainFactoryToCommonFactory(factory)
	}

	if cf == nil {
		glog.Errorf("Unable to find build owner, Supported kind are [AssemblyFactory, BlockChainFactory]")
		return
	}

	suggestedHost, err := sched.scheduler.schedule(cf)
	metrics.SchedulingAlgorithmLatency.Observe(metrics.SinceInMicroseconds(start))
	if err != nil {
		return
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("suggestedHost %v", suggestedHost), "green", "", "bold"))
	// Tell the cache to assume that a build now is running on a given node, even though it hasn't been bound yet.
	// This allows us to keep scheduling without waiting on binding to occur.

	err = sched.assume(build, suggestedHost)
	if err != nil {
		return
	}

	bindingStart := time.Now()
	if build.Metadata == nil {
		build.Metadata = map[string]string{}
	}
	build.Metadata[buildapi.RioosBuildNode] = suggestedHost

	_, err = sched.apiClient.BuildV1().Builds().Update(build)
	if err != nil {
		glog.V(1).Infof("Failed to update build suggested Host : %v/%v", build.Name, suggestedHost)
	}

	if err := sched.scheduler.createJob(build.NewBuildJob(jobv1.ActionCreate)); err != nil {
		glog.V(4).Infof("Failed to create build job: %s", err.Error())
		return
	}

	build.Status.Phase = buildapi.BuildPhaseScheduled
	build.Status.Reason = buildapi.StatusReasonBuildNodeScheduled
	build.Status.Message = fmt.Sprintf("build successfully binded to [%s] host", suggestedHost)
	_, err = sched.apiClient.BuildV1().Builds().UpdateStatus(build)
	if err != nil {
		glog.V(1).Infof("Failed to update build stauts update : %v/%v", build.Name, build.Status.Phase)
	}

	if err := sched.scheduler.config.SchedulerCache.FinishBinding(build); err != nil {
		glog.V(4).Infof("Scheduler cache FinishBinding failed: %s", err.Error())
	}
	metrics.BindingLatency.Observe(metrics.SinceInMicroseconds(bindingStart))
	sched.recorder.Eventf(build, nil, corev1.EventTypeNormal, events.Scheduled, "Successfully assigned %v to %v", build.Name, suggestedHost)
	return
}
