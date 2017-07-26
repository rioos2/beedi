/*
Copyright 2015 The Kubernetes Authors.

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

// Package deployment contains all the logic for handling Kubernetes Deployments.
// It implements a set of strategies (rolling, recreate) for deploying an application,
// the means to rollback to previous versions, proportional scaling for mitigating
// risk, cleanup policy, and other useful features of Deployments.
package deployment

import (
	"fmt"
	"reflect"
	"time"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
<<<<<<< HEAD
	// extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/extensions/v1beta1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	// extensionslisters "gitlab.com/rioos/beedi/pkg/client/listers/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/controller"
	// "gitlab.com/rioos/beedi/pkg/controller/deployment/util"
=======
	extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/extensions/v1beta1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	extensionslisters "gitlab.com/rioos/beedi/pkg/client/listers/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/deployment/util"
>>>>>>> origin/master
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	"k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	extensions "k8s.io/api/extensions/v1beta1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
<<<<<<< HEAD

=======
>>>>>>> origin/master
)

const (
	// maxRetries is the number of times a deployment will be retried before it is dropped out of the queue.
	// With the current rate-limiter in use (5ms*2^(maxRetries-1)) the following numbers represent the times
	// a deployment is going to be requeued:
	//
	// 5ms, 10ms, 20ms, 40ms, 80ms, 160ms, 320ms, 640ms, 1.3s, 2.6s, 5.1s, 10.2s, 20.4s, 41s, 82s
	maxRetries = 15
)

// controllerKind contains the schema.GroupVersionKind for this controller type.
var controllerKind = extensions.SchemeGroupVersion.WithKind("Deployment")

// DeploymentController is responsible for synchronizing Deployment objects stored
// in the system with actual running replica sets and pods.
type DeploymentController struct {
	// rsControl is used for adopting/releasing replica sets.
	rsControl     controller.RSControlInterface
	aranClient        clientset.Interface
	eventRecorder record.EventRecorder

	// To allow injection of syncDeployment for testing.
	syncHandler func(dKey string) error
	// used for unit testing
	enqueueDeployment func(deployment *clientv1.Assembly)

	// dLister can list/get deployments from the shared informer's store
	// dLister extensionslisters.DeploymentLister
	// AssemblyFactoryList can list/get replica sets from the shared informer's store
	assemblyFactoryList corelisters.AssemblyFactoryLister
	// podLister can list/get pods from the shared informer's store
	assemblyLister corelisters.AssemblyLister

	// dListerSynced returns true if the Deployment store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	// dListerSynced cache.InformerSynced
	// AssemblyFactoryListSynced returns true if the ReplicaSet store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyFactoryListSynced cache.InformerSynced
	// assemblyListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	// Deployments that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewDeploymentController creates a new DeploymentController.
func NewDeploymentController(assemblyfactoryInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface) *DeploymentController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("deployment_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	dc := &DeploymentController{
		aranClient:        aranClient,
		eventRecorder: eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "deployment-controller"}),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "deployment"),
	}
	dc.rsControl = controller.RealRSControl{
		KubeClient: aranClient,
		Recorder:   dc.eventRecorder,
	}

	assemblyfactoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    dc.addAssemblyFactory,
		UpdateFunc: dc.updateAssemblyFactory,
		DeleteFunc: dc.deleteAssemblyFactory,
	})
	// assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
	// 	DeleteFunc: dc.deleteAssembly,
	// })

	dc.syncHandler = dc.syncDeployment
	dc.enqueueDeployment = dc.enqueue

	// dc.dLister = dInformer.Lister()
	dc.assemblyFactoryList = assemblyfactoryInformer.Lister()
	dc.assemblyLister = assemblyInformer.Lister()
	// dc.dListerSynced = dInformer.Informer().HasSynced
	dc.assemblyFactoryListSynced = assemblyfactoryInformer.Informer().HasSynced
	dc.assemblyListerSynced = assemblyInformer.Informer().HasSynced
	return dc
}

// Run begins watching and syncing.
func (dc *DeploymentController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer dc.queue.ShutDown()

	glog.Infof("Starting deployment controller")
	defer glog.Infof("Shutting down deployment controller")

	if !controller.WaitForCacheSync("deployment", stopCh, dc.assemblyFactoryListSynced, dc.assemblyListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(dc.worker, time.Second, stopCh)
	}

	<-stopCh
}

func (dc *DeploymentController) addAssemblyFactory(obj interface{}) {

	assemblyFactory := obj.(clientv1.AssemblyFactory)

	if assemblyFactory.DeletionTimestamp != nil {
		// On a restart of the controller manager, it's possible for an object to
		// show up in a state that is already pending deletion.
		dc.deleteAssemblyFactory(assemblyFactory)
		return
	}

	// // If it has a ControllerRef, that's all that matters.
	// if controllerRef := controller.GetControllerOf(assemblyFactory); controllerRef != nil {
	// 	assemblyFactory := dc.resolveControllerRef(assemblyFactory.Namespace, controllerRef)
	// 	if assemblyFactory == nil {
	// 		return
	// 	}
	// 	glog.V(4).Infof("AssemblyFactory %s added.", assemblyFactory.Name)
	// 	for _, assembly := range assemblyFactory {
	// 		dc.enqueueDeployment(assembly)
	// 	}
	// 	return
	// }

	// assemblyFactory := dc.getDeploymentsForReplicaSet(assemblyFactory)
	// if len(ds) == 0 {
	// 	return
	// }

	for _, assembly := range assemblyFactory.Spec.Assemblys {
		dc.enqueueDeployment(&assembly)
	}
}

// updateAssemblyFactory figures out what deployment(s) manage a ReplicaSet when the ReplicaSet
// is updated and wake them up. If the anything of the ReplicaSets have changed, we need to
// awaken both the old and new deployments. old and cur must be *extensions.ReplicaSet
// types.
func (dc *DeploymentController) updateAssemblyFactory(old, cur interface{}) {

	curRS := cur.(*clientv1.AssemblyFactory)
	oldRS := old.(*clientv1.AssemblyFactory)
	if curRS.ResourceVersion == oldRS.ResourceVersion {
		// Periodic resync will send update events for all known replica sets.
		// Two different versions of the same replica set will always have different RVs.
		return
	}

	curControllerRef := controller.GetControllerOf(curRS)
	oldControllerRef := controller.GetControllerOf(oldRS)
	controllerRefChanged := !reflect.DeepEqual(curControllerRef, oldControllerRef)
	if controllerRefChanged && oldControllerRef != nil {
		// The ControllerRef was changed. Sync the old controller, if any.
		if assemblyFactory := dc.resolveControllerRef(oldRS.Namespace, oldControllerRef); assemblyFactory != nil {
			for _, assembly := range assemblyFactory.Spec.Assemblys {
				dc.enqueueDeployment(&assembly)
			}
		}
	}

	// If it has a ControllerRef, that's all that matters.
	if curControllerRef != nil {
		assemblyFactory := dc.resolveControllerRef(curRS.Namespace, curControllerRef)
		if assemblyFactory == nil {
			return
		}
		glog.V(4).Infof("AssemblyFactory %s updated.", curRS.Name)
		for _, assembly := range assemblyFactory.Spec.Assemblys {
			dc.enqueueDeployment(&assembly)
		}
		return
	}

	// Otherwise, it's an orphan. If anything changed, sync matching controllers
	// to see if anyone wants to adopt it now.
	labelChanged := !reflect.DeepEqual(curRS.Labels, oldRS.Labels)
	if labelChanged || controllerRefChanged {
		for _, assembly := range curRS.Spec.Assemblys {
			dc.enqueueDeployment(&assembly)
		}
	}
}

// deleteAssemblyFactory enqueues the deployment that manages a ReplicaSet when
// the ReplicaSet is deleted. obj could be an *extensions.ReplicaSet, or
// a DeletionFinalStateUnknown marker item.
func (dc *DeploymentController) deleteAssemblyFactory(obj interface{}) {

	assemblyFactory, ok := obj.(*clientv1.AssemblyFactory)

	// When a delete is dropped, the relist will notice a pod in the store not
	// in the list, leading to the insertion of a tombstone object which contains
	// the deleted key/value. Note that this value might be stale. If the ReplicaSet
	// changed labels the new deployment will not be woken up till the periodic resync.
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
			return
		}
		assemblyFactory, ok = tombstone.Obj.(*clientv1.AssemblyFactory)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a ReplicaSet %#v", obj))
			return
		}
	}

	// controllerRef := controller.GetControllerOf(assemblyFactory)
	// if controllerRef == nil {
	// 	// No controller should care about orphans being deleted.
	// 	return
	// }
	// assemblyFactory := dc.resolveControllerRef(assemblyFactory.Namespace, controllerRef)
	// if assemblyFactory == nil {
	// 	return
	// }
	glog.V(4).Infof("AssemblyFactory %s deleted.", assemblyFactory.Name)
	for _, assembly := range assemblyFactory.Spec.Assemblys {
		dc.enqueueDeployment(&assembly)
	}
}

// // deleteAssembly will enqueue a Recreate Deployment once all of its pods have stopped running.
// func (dc *DeploymentController) deleteAssembly(obj interface{}) {
//
// 	assembly, ok := obj.(*corelisters.Assembly)
//
// 	// When a delete is dropped, the relist will notice a pod in the store not
// 	// in the list, leading to the insertion of a tombstone object which contains
// 	// the deleted key/value. Note that this value might be stale. If the Pod
// 	// changed labels the new deployment will not be woken up till the periodic resync.
// 	if !ok {
// 		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
// 		if !ok {
// 			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
// 			return
// 		}
// 		assembly, ok = tombstone.Obj.(*corelisters.Assembly)
// 		if !ok {
// 			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a pod %#v", obj))
// 			return
// 		}
// 	}
// 	glog.V(4).Infof("Assembly %s deleted.", assembly.Name)
//
//
// //d is AssemblyFactory
// 	if d := dc.getDeploymentForAssembly(assembly); d != nil && d.Spec.Strategy.Type == extensions.RecreateDeploymentStrategyType {
// 		// Sync if this Deployment now has no more Pods.
// 		rsList, err := util.ListReplicaSets(d, util.RsListFromClient(dc.aranClient))
// 		if err != nil {
// 			return
// 		}
// 		podMap, err := dc.getAssemblyMapForDeployment(d, rsList)
// 		if err != nil {
// 			return
// 		}
// 		numPods := 0
// 		for _, podList := range podMap {
// 			numPods += len(podList.Items)
// 		}
// 		if numPods == 0 {
// 			dc.enqueueDeployment(d)
// 		}
// 	}
// }

func (dc *DeploymentController) enqueue(deployment *clientv1.Assembly) {
	key, err := controller.KeyFunc(deployment)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", deployment, err))
		return
	}

	dc.queue.Add(key)
}

func (dc *DeploymentController) enqueueRateLimited(deployment *clientv1.Assembly) {

	key, err := controller.KeyFunc(deployment)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", deployment, err))
		return
	}

	dc.queue.AddRateLimited(key)
}

// enqueueAfter will enqueue a deployment after the provided amount of time.
func (dc *DeploymentController) enqueueAfter(deployment *clientv1.Assembly, after time.Duration) {

	key, err := controller.KeyFunc(deployment)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", deployment, err))
		return
	}

	dc.queue.AddAfter(key, after)
}

// // getDeploymentForAssembly returns the deployment managing the given Pod.
// func (dc *DeploymentController) getDeploymentForAssembly(assembly *corelisters.Assembly) *corelisters.AssemblyFactory {
//
// 	// Find the owning replica set
// 	var assemblyFactory *corelisters.AssemblyFactory
// 	var err error
// 	controllerRef := controller.GetControllerOf(assembly)
// 	if controllerRef == nil {
// 		// No controller owns this Pod.
// 		return nil
// 	}
// 	assemblyFactory, err = dc.assemblyFactoryList.AssemblyFactorys(pod.Namespace).Get(controllerRef.Name)
// 	if err != nil || rs.UID != controllerRef.UID {
// 		glog.V(4).Infof("Cannot get assembly factory %q for pod %q: %v", controllerRef.Name, pod.Name, err)
// 		return nil
// 	}
//
// 	// Now find the Deployment that owns that ReplicaSet.
// 	controllerRef = controller.GetControllerOf(assemblyFactory)
// 	if controllerRef == nil {
// 		return nil
// 	}
// 	return dc.resolveControllerRef(rs.Namespace, controllerRef)
// }

// resolveControllerRef returns the controller referenced by a ControllerRef,
// or nil if the ControllerRef could not be resolved to a matching controller
// of the corrrect Kind.
func (dc *DeploymentController) resolveControllerRef(namespace string, controllerRef *metav1.OwnerReference) *clientv1.AssemblyFactory {

	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.
	if controllerRef.Kind != controllerKind.Kind {
		return nil
	}
	assemblyFactory, err := dc.assemblyFactoryList.AssemblyFactorys(namespace).Get(controllerRef.Name)
	if err != nil {
		return nil
	}
	if assemblyFactory.UID != assemblyFactory.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return assemblyFactory
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (dc *DeploymentController) worker() {
	for dc.processNextWorkItem() {
	}
}

func (dc *DeploymentController) processNextWorkItem() bool {


	key, quit := dc.queue.Get()
	if quit {
		return false
	}
	defer dc.queue.Done(key)

	err := dc.syncHandler(key.(string))
	dc.handleErr(err, key)

	return true
}

func (dc *DeploymentController) handleErr(err error, key interface{}) {

	if err == nil {
		dc.queue.Forget(key)
		return
	}

	if dc.queue.NumRequeues(key) < maxRetries {
		glog.V(2).Infof("Error syncing deployment %v: %v", key, err)
		dc.queue.AddRateLimited(key)
		return
	}

	utilruntime.HandleError(err)
	glog.V(2).Infof("Dropping deployment %q out of the queue: %v", key, err)
	dc.queue.Forget(key)
}

// // getReplicaSetsForDeployment uses ControllerRefManager to reconcile
// // ControllerRef by adopting and orphaning.
// // It returns the list of ReplicaSets that this Deployment should manage.
// func (dc *DeploymentController) getReplicaSetsForDeployment(d *extensions.Deployment) ([]*extensions.ReplicaSet, error) {
//
// 	// List all ReplicaSets to find those we own but that no longer match our
// 	// selector. They will be orphaned by ClaimReplicaSets().
// 	rsList, err := dc.AssemblyFactoryList.ReplicaSets(d.Namespace).List(labels.Everything())
// 	if err != nil {
// 		return nil, err
// 	}
// 	deploymentSelector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
// 	if err != nil {
// 		return nil, fmt.Errorf("deployment %s/%s has invalid label selector: %v", d.Namespace, d.Name, err)
// 	}
// 	// If any adoptions are attempted, we should first recheck for deletion with
// 	// an uncached quorum read sometime after listing ReplicaSets (see #42639).
// 	canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
// 		fresh, err := dc.aranClient.ExtensionsV1beta1().Deployments(d.Namespace).Get(d.Name, metav1.GetOptions{})
// 		if err != nil {
// 			return nil, err
// 		}
// 		if fresh.UID != d.UID {
// 			return nil, fmt.Errorf("original Deployment %v/%v is gone: got uid %v, wanted %v", d.Namespace, d.Name, fresh.UID, d.UID)
// 		}
// 		return fresh, nil
// 	})
// 	cm := controller.NewReplicaSetControllerRefManager(dc.rsControl, d, deploymentSelector, controllerKind, canAdoptFunc)
// 	return cm.ClaimReplicaSets(rsList)
// }

// getAssemblyMapForDeployment returns the Pods managed by a Deployment.
//
// It returns a map from ReplicaSet UID to a list of Pods controlled by that RS,
// according to the Pod's ControllerRef.
func (dc *DeploymentController) getAssemblyMapForDeployment(d *extensions.Deployment, rsList []*extensions.ReplicaSet) (map[types.UID]*v1.AssemblyList, error) {

	// Get all Pods that potentially belong to this Deployment.
	selector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	if err != nil {
		return nil, err
	}
	assemblys, err := dc.assemblyLister.Assemblys(d.Namespace).List(selector)
	if err != nil {
		return nil, err
	}

	assemblyMap := make(map[types.UID]*v1.AssemblyList, len(rsList))
	for _, rs := range rsList {
		assemblyMap[rs.UID] = &v1.AssemblyList{}
	}
	for _, assembly := range assemblys {
		// Do not ignore inactive Pods because Recreate Deployments need to verify that no
		// Pods from older versions are running before spinning up new Pods.
		controllerRef := controller.GetControllerOf(assembly)
		if controllerRef == nil {
			continue
		}
		// Only append if we care about this UID.
		if assemblyList, ok := assemblyMap[controllerRef.UID]; ok {
			assemblyList.Items = append(assemblyList.Items, *assembly)
		}
	}
	return assemblyMap, nil
}

// syncDeployment will sync the deployment with the given key.
// This function is not meant to be invoked concurrently with the same key.
func (dc *DeploymentController) syncDeployment(key string) error {

	startTime := time.Now()
	glog.V(4).Infof("Started syncing deployment %q (%v)", key, startTime)
	defer func() {
		glog.V(4).Infof("Finished syncing deployment %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}

	assemblyFactory, err := dc.assemblyFactoryList.AssemblyFactorys(namespace).Get(name)
	if errors.IsNotFound(err) {
		glog.V(2).Infof("Deployment %v has been deleted", key)
		return nil
	}
	if err != nil {
		return err
	}

	for _, assembly := range assemblyFactory.Spec.Assemblys {
		if assembly.Status == "initializing" {
			assembly.Status = "initialized"
		}

	}
	//
	// // Deep-copy otherwise we are mutating our cache.
	// // TODO: Deep-copy only when needed.
	// d, err := util.DeploymentDeepCopy(deployment)
	//
	//
	// if err != nil {
	// 	return err
	// }
	//
	// everything := metav1.LabelSelector{}
	// if reflect.DeepEqual(d.Spec.Selector, &everything) {
	// 	dc.eventRecorder.Eventf(d, v1.EventTypeWarning, "SelectingAll", "This deployment is selecting all pods. A non-empty selector is required.")
	// 	if d.Status.ObservedGeneration < d.Generation {
	// 		d.Status.ObservedGeneration = d.Generation
	// 		dc.aranClient.Extensions().Deployments(d.Namespace).UpdateStatus(d)
	// 	}
	// 	return nil
	// }
	//
	// // List ReplicaSets owned by this Deployment, while reconciling ControllerRef
	// // through adoption/orphaning.
	// rsList, err := dc.getReplicaSetsForDeployment(d)
	// if err != nil {
	// 	return err
	// }
	// // List all Pods owned by this Deployment, grouped by their ReplicaSet.
	// // Current uses of the podMap are:
	// //
	// // * check if a Pod is labeled correctly with the pod-template-hash label.
	// // * check that no old Pods are running in the middle of Recreate Deployments.
	// podMap, err := dc.getAssemblyMapForDeployment(d, rsList)
	// if err != nil {
	// 	return err
	// }
	//
	// if d.DeletionTimestamp != nil {
	// 	return dc.syncStatusOnly(d, rsList, podMap)
	// }
	//
	// // Why run the cleanup policy only when there is no rollback request?
	// // The thing with the cleanup policy currently is that it is far from smart because it takes into account
	// // the latest replica sets while it should instead retain the latest *working* replica sets. This means that
	// // you can have a cleanup policy of 1 but your last known working replica set may be 2 or 3 versions back
	// // in the history.
	// // Eventually we will want to find a way to recognize replica sets that have worked at some point in time
	// // (and chances are higher that they will work again as opposed to others that didn't) for candidates to
	// // automatically roll back to (#23211) and the cleanup policy should help.
	// if d.Spec.RollbackTo == nil {
	// 	_, oldRSs, err := dc.getAllReplicaSetsAndSyncRevision(d, rsList, podMap, false)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	// So far the cleanup policy was executed once a deployment was paused, scaled up/down, or it
	// 	// successfully completed deploying a replica set. Decouple it from the strategies and have it
	// 	// run almost unconditionally - cleanupDeployment is safe by default.
	// 	dc.cleanupDeployment(oldRSs, d)
	// }
	//
	// // Update deployment conditions with an Unknown condition when pausing/resuming
	// // a deployment. In this way, we can be sure that we won't timeout when a user
	// // resumes a Deployment with a set progressDeadlineSeconds.
	// if err = dc.checkPausedConditions(d); err != nil {
	// 	return err
	// }
	//
	// _, err = dc.hasFailed(d, rsList, podMap)
	// if err != nil {
	// 	return err
	// }
	// // TODO: Automatically rollback here if we failed above. Locate the last complete
	// // revision and populate the rollback spec with it.
	// // See https://github.com/kubernetes/kubernetes/issues/23211.
	//
	// if d.Spec.Paused {
	// 	return dc.sync(d, rsList, podMap)
	// }
	//
	// // rollback is not re-entrant in case the underlying replica sets are updated with a new
	// // revision so we should ensure that we won't proceed to update replica sets until we
	// // make sure that the deployment has cleaned up its rollback spec in subsequent enqueues.
	// if d.Spec.RollbackTo != nil {
	// 	return dc.rollback(d, rsList, podMap)
	// }
	//
	// scalingEvent, err := dc.isScalingEvent(d, rsList, podMap)
	// if err != nil {
	// 	return err
	// }
	// if scalingEvent {
	// 	return dc.sync(d, rsList, podMap)
	// }
	//
	// switch d.Spec.Strategy.Type {
	// case extensions.RecreateDeploymentStrategyType:
	// 	return dc.rolloutRecreate(d, rsList, podMap)
	// case extensions.RollingUpdateDeploymentStrategyType:
	// 	return dc.rolloutRolling(d, rsList, podMap)
	// }
	return nil //fmt.Errorf("unexpected deployment strategy type: %s", d.Spec.Strategy.Type)
}
