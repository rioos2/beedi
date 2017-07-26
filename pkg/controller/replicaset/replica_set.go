/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// If you make changes to this file, you should also make the corresponding change in ReplicationController.

package replicaset

import (
	"fmt"
	"reflect"
	"sort"
	"sync"
	"time"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	"k8s.io/api/extensions/v1beta1"
	extensions "k8s.io/api/extensions/v1beta1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	"k8s.io/kubernetes/pkg/api"
	podutil "k8s.io/kubernetes/pkg/api/v1/pod"
	"k8s.io/kubernetes/pkg/client/clientset_generated/clientset"
	coreinformers "k8s.io/kubernetes/pkg/client/informers/informers_generated/externalversions/core/v1"
	extensionsinformers "k8s.io/kubernetes/pkg/client/informers/informers_generated/externalversions/extensions/v1beta1"
	corelisters "k8s.io/kubernetes/pkg/client/listers/core/v1"
	extensionslisters "k8s.io/kubernetes/pkg/client/listers/extensions/v1beta1"
	"k8s.io/kubernetes/pkg/controller"
	"k8s.io/kubernetes/pkg/util/metrics"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for kubernetes 1.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
)

// controllerKind contains the schema.GroupVersionKind for this controller type.
var controllerKind = v1beta1.SchemeGroupVersion.WithKind("ReplicaSet")

// ReplicaSetController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type ReplicaSetController struct {
	aranClient clientset.Interface
	podControl controller.PodControlInterface

	// A ReplicaSet is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int
	// To allow injection of syncAssemblyFactory for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of AssemblyFactoryLister, populated by the shared informer passed to NewReplicaSetController
	assemblyFactoryLister corelisters.AssemblyFactoryLister
	// rsListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyFactoryListerSynced cache.InformerSynced

	// A store of pods, populated by the shared informer passed to NewReplicaSetController
	assemblyLister corelisters.AssemblyLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewReplicaSetController configures a replica set controller with the specified event recorder
func NewReplicaSetController(assemblyfactoryInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface, burstReplicas int) *ReplicaSetController {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("replicaset_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	rsc := &ReplicaSetController{
		aranClient: aranClient,
		podControl: controller.RealPodControl{
			AranClient: aranClient,
			Recorder:   eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "replicaset-controller"}),
		},
		burstReplicas: burstReplicas,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "replicaset"),
	}

	assemblyfactoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    rsc.enqueueAssemblyFactory,
		UpdateFunc: rsc.updateAssemblyFactory,
		// This will enter the sync loop and no-op, because the replica set has been deleted from the store.
		// Note that deleting a replica set immediately after scaling it to 0 will not work. The recommended
		// way of achieving this is by performing a `stop` operation on the replica set.
		DeleteFunc: rsc.enqueueAssemblyFactory,
	})
	rsc.assemblyFactoryLister = assemblyfactoryInformer.Lister()
	rsc.assemblyFactoryListerSynced = assemblyfactoryInformer.Informer().HasSynced

	// assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
	// 	AddFunc: rsc.addAssembly,
	// 	// This invokes the ReplicaSet for every pod change, eg: host assignment. Though this might seem like
	// 	// overkill the most frequent pod update is status, and the associated ReplicaSet will only list from
	// 	// local storage, so it should be ok.
	// 	UpdateFunc: rsc.updateAssembly,
	// 	DeleteFunc: rsc.deleteAssembly,
	// })

	// assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
	// 	DeleteFunc: dc.deleteAssembly,
	// })

	// rsc.assemblyLister = assemblyInformer.Lister()
	// rsc.assemblyListerSynced = assemblyInformer.Informer().HasSynced

	rsc.syncHandler = rsc.syncAssemblyFactory

	return rsc
}

// // SetEventRecorder replaces the event recorder used by the ReplicaSetController
// // with the given recorder. Only used for testing.
// func (rsc *ReplicaSetController) SetEventRecorder(recorder record.EventRecorder) {
// 	// TODO: Hack. We can't cleanly shutdown the event recorder, so benchmarks
// 	// need to pass in a fake.
// 	rsc.podControl = controller.RealPodControl{aranClient: rsc.aranClient, Recorder: recorder}
// }

// Run begins watching and syncing.
func (rsc *ReplicaSetController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer rsc.queue.ShutDown()

	glog.Infof("Starting replica set controller")
	defer glog.Infof("Shutting down replica set Controller")

	if !controller.WaitForCacheSync("replica set", stopCh, rsc.podListerSynced, rsc.rsListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(rsc.worker, time.Second, stopCh)
	}

	<-stopCh
}

// resolveControllerRef returns the controller referenced by a ControllerRef,
// or nil if the ControllerRef could not be resolved to a matching controller
// of the corrrect Kind.
func (rsc *ReplicaSetController) resolveControllerRef(namespace string, controllerRef *metav1.OwnerReference) *clientv1.AssemblyFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.
	if controllerRef.Kind != controllerKind.Kind {
		return nil
	}
	assemblyFactory, err := rsc.assemblyFactoryLister.AssemblyFactorys(namespace).Get(controllerRef.Name)
	if err != nil {
		return nil
	}
	if rs.UID != controllerRef.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return assemblyFactory
}

// callback when RS is updated
func (rsc *ReplicaSetController) updateAssemblyFactory(old, cur interface{}) {
	curRS := cur.(*clientv1.AssemblyFactory)
	oldRS := old.(*clientv1.AssemblyFactory)

	// You might imagine that we only really need to enqueue the
	// replica set when Spec changes, but it is safer to sync any
	// time this function is triggered. That way a full informer
	// resync can requeue any replica set that don't yet have pods
	// but whose last attempts at creating a pod have failed (since
	// we don't block on creation of pods) instead of those
	// replica sets stalling indefinitely. Enqueueing every time
	// does result in some spurious syncs (like when Status.Replica
	// is updated and the watch notification from it retriggers
	// this function), but in general extra resyncs shouldn't be
	// that bad as ReplicaSets that haven't met expectations yet won't
	// sync, and all the listing is done using local stores.
	// if *(oldRS.Spec.Replicas) != *(curRS.Spec.Replicas) {
	if *(oldRS.Spec) != *(curRS.Spec) {
		glog.V(4).Infof("Assembly factory %v updated. Desired pod count change: %d->%d", curRS.Name, *(oldRS.Spec.Replicas), *(curRS.Spec.Replicas))
	}
	rsc.enqueueAssemblyFactory(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (rsc *ReplicaSetController) enqueueAssemblyFactory(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	rsc.queue.Add(key)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (rsc *ReplicaSetController) enqueueAssemblyFactoryAfter(obj interface{}, after time.Duration) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	rsc.queue.AddAfter(key, after)
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (rsc *ReplicaSetController) worker() {
	for rsc.processNextWorkItem() {
	}
}

func (rsc *ReplicaSetController) processNextWorkItem() bool {
	key, quit := rsc.queue.Get()
	if quit {
		return false
	}
	defer rsc.queue.Done(key)

	err := rsc.syncHandler(key.(string))
	if err == nil {
		rsc.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	rsc.queue.AddRateLimited(key)

	return true
}

// syncAssemblyFactory will sync the ReplicaSet with the given key if it has had its expectations fulfilled,
// meaning it did not expect to see any more of its pods created or deleted. This function is not meant to be
// invoked concurrently with the same key.
func (rsc *ReplicaSetController) syncAssemblyFactory(key string) error {
	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing replica set %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}
	assemblyFactory, err := rsc.assemblyFactoryList.AssemblyFactorys(namespace).Get(name)
	// if errors.IsNotFound(err) {
	// 	glog.V(4).Infof("ReplicaSet has been deleted %v", key)
	// 	rsc.expectations.DeleteExpectations(key)
	// 	return nil
	// }
	if err != nil {
		return err
	}

	if assemblyFactory.Status == "pending" {
		assemblyFactory.Status = "initializing"

		copy, err := api.Scheme.DeepCopy(assemblyFactory)
		if err != nil {
			return err
		}
		af = copy.(*extensions.AssemblyFactory)

		newStatus := calculateStatus(rs, filteredPods, manageReplicasErr)

		// Always updates status as pods come up or die.
		updatedRS, err := updateReplicaSetStatus(rsc.aranClient.Extensions().ReplicaSets(rs.Namespace), rs, newStatus)
		if err != nil {
			// Multiple things could lead to this update failing. Requeuing the replica set ensures
			// Returning an error causes a requeue without forcing a hotloop
			return err

		}
	}

	// rsNeedsSync := rsc.expectations.SatisfiedExpectations(key)
	// selector, err := metav1.LabelSelectorAsSelector(rs.Spec.Selector)
	// if err != nil {
	// 	utilruntime.HandleError(fmt.Errorf("Error converting pod selector to selector: %v", err))
	// 	return nil
	// }
	//
	// // list all pods to include the pods that don't match the rs`s selector
	// // anymore but has the stale controller ref.
	// // TODO: Do the List and Filter in a single pass, or use an index.
	// allPods, err := rsc.podLister.Pods(rs.Namespace).List(labels.Everything())
	// if err != nil {
	// 	return err
	// }
	// // Ignore inactive pods.
	// var filteredPods []*v1.Pod
	// for _, pod := range allPods {
	// 	if controller.IsPodActive(pod) {
	// 		filteredPods = append(filteredPods, pod)
	// 	}
	// }
	// // If any adoptions are attempted, we should first recheck for deletion with
	// // an uncached quorum read sometime after listing Pods (see #42639).
	// canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
	// 	fresh, err := rsc.aranClient.ExtensionsV1beta1().ReplicaSets(rs.Namespace).Get(rs.Name, metav1.GetOptions{})
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	if fresh.UID != rs.UID {
	// 		return nil, fmt.Errorf("original ReplicaSet %v/%v is gone: got uid %v, wanted %v", rs.Namespace, rs.Name, fresh.UID, rs.UID)
	// 	}
	// 	return fresh, nil
	// })
	// cm := controller.NewPodControllerRefManager(rsc.podControl, rs, selector, controllerKind, canAdoptFunc)
	// // NOTE: filteredPods are pointing to objects from cache - if you need to
	// // modify them, you need to copy it first.
	// filteredPods, err = cm.ClaimPods(filteredPods)
	// if err != nil {
	// 	return err
	// }
	//
	// var manageReplicasErr error
	// if rsNeedsSync && rs.DeletionTimestamp == nil {
	// 	manageReplicasErr = rsc.manageReplicas(filteredPods, rs)
	// }
	//
	// copy, err := api.Scheme.DeepCopy(rs)
	// if err != nil {
	// 	return err
	// }
	// rs = copy.(*extensions.ReplicaSet)
	//
	// newStatus := calculateStatus(rs, filteredPods, manageReplicasErr)
	//
	// // Always updates status as pods come up or die.
	// updatedRS, err := updateReplicaSetStatus(rsc.aranClient.Extensions().ReplicaSets(rs.Namespace), rs, newStatus)
	// if err != nil {
	// 	// Multiple things could lead to this update failing. Requeuing the replica set ensures
	// 	// Returning an error causes a requeue without forcing a hotloop
	// 	return err
	// }
	// // Resync the ReplicaSet after MinReadySeconds as a last line of defense to guard against clock-skew.
	// if manageReplicasErr == nil && updatedRS.Spec.MinReadySeconds > 0 &&
	// 	updatedRS.Status.ReadyReplicas == *(updatedRS.Spec.Replicas) &&
	// 	updatedRS.Status.AvailableReplicas != *(updatedRS.Spec.Replicas) {
	// 	rsc.enqueueAssemblyFactoryAfter(updatedRS, time.Duration(updatedRS.Spec.MinReadySeconds)*time.Second)
	// }
	// return manageReplicasErr
	return nil
}
