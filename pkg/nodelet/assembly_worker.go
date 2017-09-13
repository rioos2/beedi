/* Copyright (c) 2017 The RioCorp. */

package nodelet

import (
  "fmt"
	"sync"
	"time"

	// "github.com/golang/glog"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/record"
	// kubecontainer "gitlab.com/rioos/beedi/pkg/nodelet/container/container"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
  "gitlab.com/rioos/beedi/pkg/nodelet/virtruntime"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/eviction"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/queue"
)

// // OnCompleteFunc is a function that is invoked when an operation completes.
// // If err is non-nil, the operation did not complete successfully.
// type OnCompleteFunc func(err error)

// AssemblyStatusFunc is a function that is invoked to generate a assembly status.
type AssemblyStatusFunc func(assembly *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus) v1.AssemblyStatus

// KillAssemblyOptions are options when performing a assembly update whose update type is kill.
type KillAssemblyOptions struct {
	// AssemblyStatusFunc is the function to invoke to set assembly status in response to a kill request.
	AssemblyStatusFunc AssemblyStatusFunc
	// AssemblyTerminationGracePeriodSecondsOverride is optional override to use if a assembly is being killed as part of kill operation.
	AssemblyTerminationGracePeriodSecondsOverride *int64
}

// UpdateAssemblyOptions is an options struct to pass to a UpdateAssembly operation.
type UpdateAssemblyOptions struct {
	// assembly to update
	Assembly *v1.Assembly
	// // the mirror assembly for the assembly to update, if it is a static assembly
	// MirrorAssembly *v1.Assembly
	// the type of update (create, update, sync, kill)
	UpdateType nodetypes.SyncAssemblyType
	// optional callback function when operation completes
	// this callback is not guaranteed to be completed since a assembly worker may
	// drop update requests if it was fulfilling a previous request.  this is
	// only guaranteed to be invoked in response to a kill assembly request which is
	// always delivered.
	OnCompleteFunc OnCompleteFunc
	// if update type is kill, use the specified options to kill the assembly.
	KillAssemblyOptions *KillAssemblyOptions
}

// AssemblyWorkers is an abstract interface for testability.
type AssemblyWorkers interface {
	UpdateAssembly(options *UpdateAssemblyOptions)
	ForgetNonExistingAssemblyWorkers(desiredAssemblys map[types.UID]empty)
	ForgetWorker(uid types.UID)
}

// syncAssemblyOptions provides the arguments to a SyncAssembly operation.
type syncAssemblyOptions struct {
	// // the mirror assembly for the assembly to sync, if it is a static assembly
	// mirrorAssembly *v1.Assembly
	// assembly to sync
	assembly *v1.Assembly
	// the type of update (create, update, sync)
	updateType nodetypes.SyncAssemblyType
	// the current status
	assemblyStatus *virtruntime.AssemblyStatus
	// if update type is kill, use the specified options to kill the assembly.
	killAssemblyOptions *KillAssemblyOptions
}

// the function to invoke to perform a sync.
type syncAssemblyFnType func(options syncAssemblyOptions) error

// const (
// 	// jitter factor for resyncInterval
// 	workerResyncIntervalJitterFactor = 0.5
//
// 	// jitter factor for backOffPeriod
// 	workerBackOffPeriodJitterFactor = 0.5
// )

type assemblyWorkers struct {
	// Protects all per worker fields.
	assemblyLock sync.Mutex

	// Tracks all running per-assembly goroutines - per-assembly goroutine will be
	// processing updates received through its corresponding channel.
	assemblyUpdates map[types.UID]chan UpdateAssemblyOptions
	// Track the current state of per-assembly goroutines.
	// Currently all update request for a given assembly coming when another
	// update of this assembly is being processed are ignored.
	isWorking map[types.UID]bool
	// Tracks the last undelivered work item for this assembly - a work item is
	// undelivered if it comes in while the worker is working.
	lastUndeliveredWorkUpdate map[types.UID]UpdateAssemblyOptions

	workQueue queue.WorkQueue

	// This function is run to sync the desired stated of assembly.
	// NOTE: This function has to be thread-safe - it can be called for
	// different assemblys at the same time.
	syncAssemblyFn syncAssemblyFnType

	// The EventRecorder to use
	recorder record.EventRecorder

	// backOffPeriod is the duration to back off when there is a sync error.
	backOffPeriod time.Duration

	// resyncInterval is the duration to wait until the next sync.
	resyncInterval time.Duration

	// assemblyCache stores kubecontainer.AssemblyStatus for all assemblys.
	assemblyCache virtruntime.Cache
}

func newAssemblyWorkers(syncAssemblyFn syncAssemblyFnType, recorder record.EventRecorder, workQueue queue.WorkQueue,
	resyncInterval, backOffPeriod time.Duration, assemblyCache virtruntime.Cache) *assemblyWorkers {
	return &assemblyWorkers{
		assemblyUpdates:                map[types.UID]chan UpdateAssemblyOptions{},
		isWorking:                 map[types.UID]bool{},
		lastUndeliveredWorkUpdate: map[types.UID]UpdateAssemblyOptions{},
		syncAssemblyFn:            syncAssemblyFn,
		recorder:                  recorder,
		workQueue:                 workQueue,
		resyncInterval:            resyncInterval,
		backOffPeriod:             backOffPeriod,
	  assemblyCache:             assemblyCache,
	}
}

func (p *assemblyWorkers) manageAssemblyLoop(assemblyUpdates <-chan UpdateAssemblyOptions) {
  fmt.Println("*************manageAssemblyLoop**********")
	var lastSyncTime time.Time
	for update := range assemblyUpdates {
    fmt.Println("************assemblyUpdates***********",update)
		err := func() error {
      fmt.Println("************assemblyUpdates****3*******",update.Assembly.UID)
			assemblyUID := update.Assembly.UID
			// This is a blocking call that would return only if the cache
			// has an entry for the assembly that is newer than minRuntimeCache
			// Time. This ensures the worker doesn't start syncing until
			// after the cache is at least newer than the finished time of
			// the previous sync.
			// status, err := p.assemblyCache.GetNewerThan(assemblyUID, lastSyncTime)
			// if err != nil {
      //   fmt.Println("************GetNewerThan**********",err)
			// 	return err
			// }
      fmt.Println("************syncAssemblyFn*******call***",assemblyUID)
			err := p.syncAssemblyFn(syncAssemblyOptions{
				// mirrorAssembly:      update.MirrorAssembly,
				assembly:            update.Assembly,
			//	assemblyStatus:      status,
				killAssemblyOptions: update.KillAssemblyOptions,
				updateType:     update.UpdateType,
			})
            fmt.Println(lastSyncTime,"************syncAssemblyFn*******call***",err)
			lastSyncTime = time.Now()
			return err
		}()
		// notify the call-back function if the operation succeeded or not
		if update.OnCompleteFunc != nil {
			update.OnCompleteFunc(err)
		}
		if err != nil {
			// glog.Errorf("Error syncing assembly %s (%q), skipping: %v", update.Assembly.UID, format.Assembly(update.Assembly), err)
			// if we failed sync, we throw more specific events for why it happened.
			// as a result, i question the value of this event.
			// TODO: determine if we can remove this in a future release.
			// do not include descriptive text that can vary on why it failed so in a pathological
			// scenario, nodelet does not create enough discrete events that miss default aggregation
			// window.
			p.recorder.Eventf(update.Assembly, v1.EventTypeWarning, events.FailedSync, "Error syncing assembly")
		}
		p.wrapUp(update.Assembly.UID, err)
	}
}

// Apply the new setting to the specified assembly.
// If the options provide an OnCompleteFunc, the function is invoked if the update is accepted.
// Update requests are ignored if a kill assembly request is pending.
func (p *assemblyWorkers) UpdateAssembly(options *UpdateAssemblyOptions) {
	assembly := options.Assembly
	uid := assembly.UID
	var assemblyUpdates chan UpdateAssemblyOptions
	var exists bool
	fmt.Println("*******************UpdateAssembly****************",assembly.UID)
	p.assemblyLock.Lock()
	defer p.assemblyLock.Unlock()
	if assemblyUpdates, exists = p.assemblyUpdates[uid]; !exists {
    fmt.Println("*******************UpdateAssembly*****NEW***********",assembly.UID)
		// We need to have a buffer here, because checkForUpdates() method that
		// puts an update into channel is called from the same goroutine where
		// the channel is consumed. However, it is guaranteed that in such case
		// the channel is empty, so buffer of size 1 is enough.
		assemblyUpdates = make(chan UpdateAssemblyOptions, 1)
		p.assemblyUpdates[uid] = assemblyUpdates

		// Creating a new assembly worker either means this is a new assembly, or that the
		// nodelet just restarted. In either case the nodelet is willing to believe
		// the status of the assembly for the first assembly worker sync. See corresponding
		// comment in syncAssembly.
		go func() {
			defer runtime.HandleCrash()
      fmt.Println("=============================")
			p.manageAssemblyLoop(assemblyUpdates)
		}()
	}
  fmt.Println("*********p.isWorking[assembly.UID]***********",p.isWorking[assembly.UID])
	if !p.isWorking[assembly.UID] {
		p.isWorking[assembly.UID] = true
		assemblyUpdates <- *options
	} else {
    fmt.Println("**********p.isWorking[assembly.UID]***else*************")
		// if a request to kill a assembly is pending, we do not let anything overwrite that request.
		update, found := p.lastUndeliveredWorkUpdate[assembly.UID]
		if !found || update.UpdateType != nodetypes.SyncAssemblyKill {
			p.lastUndeliveredWorkUpdate[assembly.UID] = *options
		}
	}
}

func (p *assemblyWorkers) removeWorker(uid types.UID) {
	if ch, ok := p.assemblyUpdates[uid]; ok {
		close(ch)
		delete(p.assemblyUpdates, uid)
		// If there is an undelivered work update for this assembly we need to remove it
		// since per-assembly goroutine won't be able to put it to the already closed
		// channel when it finish processing the current work update.
		if _, cached := p.lastUndeliveredWorkUpdate[uid]; cached {
			delete(p.lastUndeliveredWorkUpdate, uid)
		}
	}
}
func (p *assemblyWorkers) ForgetWorker(uid types.UID) {
	p.assemblyLock.Lock()
	defer p.assemblyLock.Unlock()
	p.removeWorker(uid)
}

func (p *assemblyWorkers) ForgetNonExistingAssemblyWorkers(desiredAssemblys map[types.UID]empty) {
	p.assemblyLock.Lock()
	defer p.assemblyLock.Unlock()
	for key := range p.assemblyUpdates {
		if _, exists := desiredAssemblys[key]; !exists {
			p.removeWorker(key)
		}
	}
}

func (p *assemblyWorkers) wrapUp(uid types.UID, syncErr error) {
	// Requeue the last update if the last sync returned error.
	switch {
	case syncErr == nil:
		// No error; requeue at the regular resync interval.
		p.workQueue.Enqueue(uid, wait.Jitter(p.resyncInterval, workerResyncIntervalJitterFactor))
	default:
		// Error occurred during the sync; back off and then retry.
		p.workQueue.Enqueue(uid, wait.Jitter(p.backOffPeriod, workerBackOffPeriodJitterFactor))
	}
	p.checkForUpdates(uid)
}

func (p *assemblyWorkers) checkForUpdates(uid types.UID) {
	p.assemblyLock.Lock()
	defer p.assemblyLock.Unlock()
	if workUpdate, exists := p.lastUndeliveredWorkUpdate[uid]; exists {
		p.assemblyUpdates[uid] <- workUpdate
		delete(p.lastUndeliveredWorkUpdate, uid)
	} else {
		p.isWorking[uid] = false
	}
}

// // killAssemblyNow returns a KillAssemblyFunc that can be used to kill a assembly.
// // It is intended to be injected into other modules that need to kill a assembly.
// func killAssemblyNow(assemblyWorkers AssemblyWorkers, recorder record.EventRecorder) eviction.KillAssemblyFunc {
// 	return func(assembly *v1.Assembly, status v1.AssemblyStatus, gracePeriodOverride *int64) error {
// 		// determine the grace period to use when killing the assembly
// 		gracePeriod := int64(0)
// 		if gracePeriodOverride != nil {
// 			gracePeriod = *gracePeriodOverride
// 		}
//     //  else if assembly.Spec.TerminationGracePeriodSeconds != nil {
// 		// 	gracePeriod = *assembly.Spec.TerminationGracePeriodSeconds
// 		// }
//
// 		// we timeout and return an error if we don't get a callback within a reasonable time.
// 		// the default timeout is relative to the grace period (we settle on 10s to wait for nodelet->runtime traffic to complete in sigkill)
// 		timeout := int64(gracePeriod + (gracePeriod / 2))
// 		minTimeout := int64(10)
// 		if timeout < minTimeout {
// 			timeout = minTimeout
// 		}
// 		timeoutDuration := time.Duration(timeout) * time.Second
//
// 		// open a channel we block against until we get a result
// 		type response struct {
// 			err error
// 		}
// 		ch := make(chan response)
// 		assemblyWorkers.UpdateAssembly(&UpdateAssemblyOptions{
// 			Assembly:        assembly,
// 			UpdateType: nodetypes.SyncAssemblyKill,
// 			OnCompleteFunc: func(err error) {
// 				ch <- response{err: err}
// 			},
// 			KillAssemblyOptions: &KillAssemblyOptions{
// 				AssemblyStatusFunc: func(p *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus) v1.AssemblyStatus {
// 					return status
// 				},
// 				AssemblyTerminationGracePeriodSecondsOverride: gracePeriodOverride,
// 			},
// 		})
//
// 		// wait for either a response, or a timeout
// 		select {
// 		case r := <-ch:
// 			return r.err
// 		case <-time.After(timeoutDuration):
// 			recorder.Eventf(assembly, v1.EventTypeWarning, events.ExceededGracePeriod, "Container runtime did not kill the assembly within specified grace period.")
// 			return fmt.Errorf("timeout waiting to kill assembly")
// 		}
// 	}
// }
// */
