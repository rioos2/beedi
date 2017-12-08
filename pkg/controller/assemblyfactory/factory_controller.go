/*
 Copyright (c) 2017 RioCorp Inc.
*/

// Package assemblyfactory contains all the logic for handling Kubernetes AssemblyFactorys.
// It implements a set of strategies (rolling, recreate) for deploying an application,
// the means to rollback to previous versions, proportional scaling for mitigating
// risk, cleanup policy, and other useful features of AssemblyFactorys.

package assemblyfactory

import (
	"fmt"
	"reflect"
	"time"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
	nodepkg "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
)

const (
	// maxRetries is the number of times a assemblyfactory will be retried before it is dropped out of the queue.
	// With the current rate-limiter in use (5ms*2^(maxRetries-1)) the following numbers represent the times
	// a assemblyfactory is going to be requeued:
	//
	// 5ms, 10ms, 20ms, 40ms, 80ms, 160ms, 320ms, 640ms, 1.3s, 2.6s, 5.1s, 10.2s, 20.4s, 41s, 82s
	maxRetries = 15
)

// controllerKind contains the schema.GroupVersionKind for this controller type.
var controllerKind = v1.SchemeGroupVersion.WithKind("AssemblyFactory")

// AssemblyFactoryController is responsible for synchronizing AssemblyFactory objects stored
// in the system with actual running replica sets and pods.
type AssemblyFactoryController struct {
	// rsControl is used for adopting/releasing replica sets.
	rsControl     controller.RSControlInterface
	client        clientset.Interface
	eventRecorder record.EventRecorder

	// To allow injection of syncAssemblyFactory for testing.
	syncHandler func(afKey string) error

	// To allow injection of syncAssembly for testing.
	syncAssemblyHandler func(aKey string) error
	// used for unit testing
	enqueueAssemblyFactory func(assemblyfactory *v1.AssemblyFactory)

	enqueueAssembly func(assembly *v1.Assembly)

	enqueueService func(service *v1.Service)

	// afLister can list/get assemblyfactorys from the shared informer's store
	afLister corelisters.AssemblyFactoryLister
	// assemblyLister can list/get replica sets from the shared informer's store
	assemblyLister corelisters.AssemblyLister
	// serviceLister can list/get sevices from the shared informer's store
	serviceLister corelisters.ServiceLister

	// afListerSynced returns true if the AssemblyFactory store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	afListerSynced cache.InformerSynced
	// assemblyListerSynced returns true if the Assembly store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced
	// serviceListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	serviceListerSynced cache.InformerSynced

	// AssemblyFactorys that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewAssemblyFactoryController creates a new AssemblyFactoryController.
func NewAssemblyFactoryController(
	dInformer coreinformers.AssemblyFactoryInformer,
	rsInformer coreinformers.AssemblyInformer,
	serviceInformer coreinformers.ServiceInformer,
	client clientset.Interface) *AssemblyFactoryController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(client.Core().RESTClient()).Events("")})

	if client != nil && client.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("assemblyfactory_controller", client.Core().RESTClient().GetRateLimiter())
	}
	dc := &AssemblyFactoryController{
		client:        client,
		eventRecorder: eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "assemblyfactory-controller"}),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assemblyfactory"),
	}
	dc.rsControl = controller.RealRSControl{
		AranClient: client,
		Recorder:   dc.eventRecorder,
	}

	// dInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
	// 	AddFunc:    dc.addAssemblyFactory,
	// 	UpdateFunc: dc.updateAssemblyFactory,
	// 	// This will enter the sync loop and no-op, because the assemblyfactory has been deleted from the store.
	// 	DeleteFunc: dc.deleteAssemblyFactory,
	// })

	rsInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    dc.addAssembly,
		UpdateFunc: dc.updateAssembly,
		DeleteFunc: dc.deleteAssembly,
	})
	// serviceInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
	// 	DeleteFunc: dc.deletePod,
	// })

	dc.syncHandler = dc.syncAssemblyFactory
	dc.enqueueAssemblyFactory = dc.enqueueAssemblyFactory

	dc.syncAssemblyHandler = dc.syncAssembly
	dc.enqueueAssembly = dc.enqueueAssembly

	dc.afLister = dInformer.Lister()
	dc.assemblyLister = rsInformer.Lister()
	dc.serviceLister = serviceInformer.Lister()
	dc.afListerSynced = dInformer.Informer().HasSynced
	dc.assemblyListerSynced = rsInformer.Informer().HasSynced
	dc.serviceListerSynced = serviceInformer.Informer().HasSynced
	return dc
}

// Run begins watching and syncing.
func (dc *AssemblyFactoryController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer dc.queue.ShutDown()

	glog.Infof("Starting assemblyfactory controller")
	defer glog.Infof("Shutting down assemblyfactory controller")

	if !controller.WaitForCacheSync("assemblyfactory", stopCh, dc.afListerSynced, dc.assemblyListerSynced, dc.serviceListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(dc.worker, time.Second, stopCh)
	}

	<-stopCh
}

func (dc *AssemblyFactoryController) addAssemblyFactory(obj interface{}) {
	d := obj.(*v1.AssemblyFactory)
	glog.V(4).Infof("Adding assemblyfactory %s", d.Name)
	dc.enqueueAssemblyFactory(d)
}

func (dc *AssemblyFactoryController) updateAssemblyFactory(old, cur interface{}) {
	oldD := old.(*v1.AssemblyFactory)
	curD := cur.(*v1.AssemblyFactory)
	glog.V(4).Infof("Updating assemblyfactory %s", oldD.Name)
	dc.enqueueAssemblyFactory(curD)
}

func (dc *AssemblyFactoryController) deleteAssemblyFactory(obj interface{}) {
	d, ok := obj.(*v1.AssemblyFactory)
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
			return
		}
		d, ok = tombstone.Obj.(*v1.AssemblyFactory)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a AssemblyFactory %#v", obj))
			return
		}
	}
	glog.V(4).Infof("Deleting assemblyfactory %s", d.Name)
	dc.enqueueAssemblyFactory(d)
}

// addAssembly enqueues the assemblyfactory that manages a Assembly when the Assembly is created.
func (dc *AssemblyFactoryController) addAssembly(obj interface{}) {
	rs := obj.(*v1.Assembly)

	if rs.DeletionTimestamp != nil {
		// On a restart of the controller manager, it's possible for an object to
		// show up in a state that is already pending deletion.
		dc.deleteAssembly(rs)
		return
	}

	// If it has a ControllerRef, that's all that matters.
	if controllerRef := controller.GetControllerOf(rs); controllerRef != nil {
		d := dc.resolveControllerRef(rs.Namespace, controllerRef)
		if d == nil {
			return
		}
		glog.V(4).Infof("Assembly %s added.", rs.Name)
		dc.enqueueAssemblyFactory(d)
		return
	}

	// Otherwise, it's an orphan. Get a list of all matching AssemblyFactorys and sync
	// them to see if anyone wants to adopt it.
	ds := dc.getAssemblyFactorysForAssembly(rs)
	if len(ds) == 0 {
		return
	}
	glog.V(4).Infof("Orphan Assembly %s added.", rs.Name)
	for _, d := range ds {
		dc.enqueueAssemblyFactory(d)
	}
}

// getAssemblyFactorysForAssembly returns a list of AssemblyFactorys that potentially
// match a Assembly.
func (dc *AssemblyFactoryController) getAssemblyFactorysForAssembly(rs *v1.Assembly) []*v1.AssemblyFactory {
	assemblyfactory, err := dc.afLister.Get(rs.ParentId())
	if err != nil || assemblyfactory == nil {
		return nil
	}
	// // Because all Assembly's belonging to a assemblyfactory should have a unique label key,
	// // there should never be more than one assemblyfactory returned by the above method.
	// // If that happens we should probably dynamically repair the situation by ultimately
	// // trying to clean up one of the controllers, for now we just return the older one
	// if len(assemblyfactorys) > 1 {
	// 	// ControllerRef will ensure we don't do anything crazy, but more than one
	// 	// item in this list nevertheless constitutes user error.
	// 	glog.V(4).Infof("user error! more than one assemblyfactory is selecting replica set %s/%s with labels: %#v, returning %s/%s",
	// 		rs.Namespace, rs.Name, rs.Labels, assemblyfactorys[0].Namespace, assemblyfactorys[0].Name)
	// }
	return []*v1.AssemblyFactory{assemblyfactory}
}

// updateAssembly figures out what assemblyfactory(s) manage a Assembly when the Assembly
// is updated and wake them up. If the anything of the Assemblys have changed, we need to
// awaken both the old and new assemblyfactorys. old and cur must be *v1.Assembly
// types.
func (dc *AssemblyFactoryController) updateAssembly(old, cur interface{}) {
	curRS := cur.(*v1.Assembly)
	oldRS := old.(*v1.Assembly)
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
		if d := dc.resolveControllerRef(oldRS.Namespace, oldControllerRef); d != nil {
			dc.enqueueAssemblyFactory(d)
		}
	}

	// If it has a ControllerRef, that's all that matters.
	if curControllerRef != nil {
		d := dc.resolveControllerRef(curRS.Namespace, curControllerRef)
		if d == nil {
			return
		}
		glog.V(4).Infof("Assembly %s updated.", curRS.Name)
		dc.enqueueAssemblyFactory(d)
		return
	}

	// Otherwise, it's an orphan. If anything changed, sync matching controllers
	// to see if anyone wants to adopt it now.
	labelChanged := !reflect.DeepEqual(curRS.Labels, oldRS.Labels)
	if labelChanged || controllerRefChanged {
		ds := dc.getAssemblyFactorysForAssembly(curRS)
		if len(ds) == 0 {
			return
		}
		glog.V(4).Infof("Orphan Assembly %s updated.", curRS.Name)
		for _, d := range ds {
			dc.enqueueAssemblyFactory(d)
		}
	}
}

// deleteAssembly enqueues the assemblyfactory that manages a Assembly when
// the Assembly is deleted. obj could be an *v1.Assembly, or
// a DeletionFinalStateUnknown marker item.
func (dc *AssemblyFactoryController) deleteAssembly(obj interface{}) {
	rs, ok := obj.(*v1.Assembly)

	// When a delete is dropped, the relist will notice a pod in the store not
	// in the list, leading to the insertion of a tombstone object which contains
	// the deleted key/value. Note that this value might be stale. If the Assembly
	// changed labels the new assemblyfactory will not be woken up till the periodic resync.
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
			return
		}
		rs, ok = tombstone.Obj.(*v1.Assembly)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a Assembly %#v", obj))
			return
		}
	}

	controllerRef := controller.GetControllerOf(rs)
	if controllerRef == nil {
		// No controller should care about orphans being deleted.
		return
	}
	d := dc.resolveControllerRef(rs.Namespace, controllerRef)
	if d == nil {
		return
	}
	glog.V(4).Infof("Assembly %s deleted.", rs.Name)
	dc.enqueueAssemblyFactory(d)
}

// // deletePod will enqueue a Recreate AssemblyFactory once all of its pods have stopped running.
// func (dc *AssemblyFactoryController) deletePod(obj interface{}) {
// 	pod, ok := obj.(*v1.Pod)
//
// 	// When a delete is dropped, the relist will notice a pod in the store not
// 	// in the list, leading to the insertion of a tombstone object which contains
// 	// the deleted key/value. Note that this value might be stale. If the Pod
// 	// changed labels the new assemblyfactory will not be woken up till the periodic resync.
// 	if !ok {
// 		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
// 		if !ok {
// 			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
// 			return
// 		}
// 		pod, ok = tombstone.Obj.(*v1.Pod)
// 		if !ok {
// 			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a pod %#v", obj))
// 			return
// 		}
// 	}
// 	glog.V(4).Infof("Pod %s deleted.", pod.Name)
// 	if d := dc.getAssemblyFactoryForService(pod); d != nil && d.Spec.Strategy.Type == v1.RecreateAssemblyFactoryStrategyType {
// 		// Sync if this AssemblyFactory now has no more Pods.
// 		rsList, err := util.ListAssemblys(d, util.RsListFromClient(dc.client))
// 		if err != nil {
// 			return
// 		}
// 		podMap, err := dc.getPodMapForAssemblyFactory(d, rsList)
// 		if err != nil {
// 			return
// 		}
// 		numPods := 0
// 		for _, podList := range podMap {
// 			numPods += len(podList.Items)
// 		}
// 		if numPods == 0 {
// 			dc.enqueueAssemblyFactory(d)
// 		}
// 	}
// }

func (dc *AssemblyFactoryController) enqueue(assemblyfactory *v1.AssemblyFactory) {
	key, err := controller.KeyFunc(assemblyfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", assemblyfactory, err))
		return
	}

	dc.queue.Add(key)
}

func (dc *AssemblyFactoryController) enqueueRateLimited(assemblyfactory *v1.AssemblyFactory) {
	key, err := controller.KeyFunc(assemblyfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", assemblyfactory, err))
		return
	}

	dc.queue.AddRateLimited(key)
}

// enqueueAfter will enqueue a assemblyfactory after the provided amount of time.
func (dc *AssemblyFactoryController) enqueueAfter(assemblyfactory *v1.AssemblyFactory, after time.Duration) {
	key, err := controller.KeyFunc(assemblyfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", assemblyfactory, err))
		return
	}

	dc.queue.AddAfter(key, after)
}

// getAssemblyFactoryForService returns the assemblyfactory managing the given Pod.
func (dc *AssemblyFactoryController) getAssemblyFactoryForService(service *v1.Service) *v1.AssemblyFactory {
	// Find the owning replica set
	var rs *v1.AssemblyFactory
	var err error
	controllerRef := controller.GetControllerOf(service)
	if controllerRef == nil {
		// No controller owns this Pod.
		return nil
	}
	if controllerRef.Kind != v1.SchemeGroupVersion.WithKind("AssemblyFactory").Kind {
		// Not a service owned by a assemblyfactory.
		return nil
	}
	rs, err = dc.afLister.AssemblyFactorys(service.Namespace).Get(controllerRef.UID)
	if err != nil || rs.UID != controllerRef.UID {
		glog.V(4).Infof("Cannot get replicaset %q for pod %q: %v", controllerRef.Name, service.Name, err)
		return nil
	}

	// // Now find the AssemblyFactory that owns that Assembly.
	// controllerRef = controller.GetControllerOf(rs)
	// if controllerRef == nil {
	// 	return nil
	// }
	// return dc.resolveControllerRef(rs.Namespace, controllerRef)
	return rs
}

// resolveControllerRef returns the controller referenced by a ControllerRef,
// or nil if the ControllerRef could not be resolved to a matching controller
// of the corrrect Kind.
func (dc *AssemblyFactoryController) resolveControllerRef(namespace string, controllerRef *metav1.OwnerReference) *v1.AssemblyFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.
	if controllerRef.Kind != controllerKind.Kind {
		return nil
	}
	d, err := dc.afLister.AssemblyFactorys(namespace).Get(controllerRef.UID)
	if err != nil {
		return nil
	}
	if d.UID != controllerRef.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return d
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (dc *AssemblyFactoryController) worker() {
	for dc.processNextWorkItem() {
	}
}

func (dc *AssemblyFactoryController) processNextWorkItem() bool {
	key, quit := dc.queue.Get()
	if quit {
		return false
	}
	defer dc.queue.Done(key)

	err := dc.syncHandler(key.(string))
	dc.handleErr(err, key)

	return true
}

func (dc *AssemblyFactoryController) handleErr(err error, key interface{}) {
	if err == nil {
		dc.queue.Forget(key)
		return
	}

	if dc.queue.NumRequeues(key) < maxRetries {
		glog.V(2).Infof("Error syncing assemblyfactory %v: %v", key, err)
		dc.queue.AddRateLimited(key)
		return
	}

	utilruntime.HandleError(err)
	glog.V(2).Infof("Dropping assemblyfactory %q out of the queue: %v", key, err)
	dc.queue.Forget(key)
}

// getAssemblysForAssemblyFactory uses ControllerRefManager to reconcile
// ControllerRef by adopting and orphaning.
// It returns the list of Assemblys that this AssemblyFactory should manage.
func (dc *AssemblyFactoryController) getAssemblysForAssemblyFactory(d *v1.AssemblyFactory) ([]*v1.Assembly, error) {
	// List all Assemblys to find those we own but that no longer match our
	// selector. They will be orphaned by ClaimAssemblys().
	result := make([]*v1.Assembly, 0)
	rsList, err := dc.assemblyLister.Assemblys(d.Namespace).List(labels.Everything())
	if err != nil {
		return nil, err
	}
	for _, assembly := range rsList {
		if assembly.ParentId() == d.Id {
			result = append(result, assembly)
		}
	}
	// assemblyfactorySelector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	// if err != nil {
	// 	return nil, fmt.Errorf("assemblyfactory %s/%s has invalid label selector: %v", d.Namespace, d.Name, err)
	// }
	// // If any adoptions are attempted, we should first recheck for deletion with
	// // an uncached quorum read sometime after listing Assemblys (see #42639).
	// canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
	// 	fresh, err := dc.client.CoreV1().AssemblyFactorys(d.Namespace).Get(d.Name, metav1.GetOptions{})
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	if fresh.UID != d.UID {
	// 		return nil, fmt.Errorf("original AssemblyFactory %v/%v is gone: got uid %v, wanted %v", d.Namespace, d.Name, fresh.UID, d.UID)
	// 	}
	// 	return fresh, nil
	// })
	// cm := controller.NewAssemblyControllerRefManager(dc.rsControl, d, assemblyfactorySelector, controllerKind, canAdoptFunc)
	//
	// return cm.ClaimAssemblys(rsList)
	return result, nil
}

// getPodMapForAssemblyFactory returns the Pods managed by a AssemblyFactory.
//
// It returns a map from Assembly UID to a list of Pods controlled by that RS,
// according to the Pod's ControllerRef.
func (dc *AssemblyFactoryController) getPodMapForAssemblyFactory(d *v1.AssemblyFactory, rsList []*v1.Assembly) (map[types.UID]*v1.PodList, error) {
	// // Get all Pods that potentially belong to this AssemblyFactory.
	// selector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	// if err != nil {
	// 	return nil, err
	// }
	// pods, err := dc.serviceLister.Services(d.Namespace).List(selector)
	// if err != nil {
	// 	return nil, err
	// }
	// Group Pods by their controller (if it's in rsList).
	podMap := make(map[types.UID]*v1.PodList, len(rsList))
	// for _, rs := range rsList {
	// 	podMap[rs.UID] = &v1.PodList{}
	// }
	// for _, pod := range pods {
	// 	// Do not ignore inactive Pods because Recreate AssemblyFactorys need to verify that no
	// 	// Pods from older versions are running before spinning up new Pods.
	// 	controllerRef := controller.GetControllerOf(pod)
	// 	if controllerRef == nil {
	// 		continue
	// 	}
	// 	// Only append if we care about this UID.
	// 	if podList, ok := podMap[controllerRef.UID]; ok {
	// 		podList.Items = append(podList.Items, *pod)
	// 	}
	// }
	return podMap, nil
}

// syncAssemblyFactory will sync the assemblyfactory with the given key.
// This function is not meant to be invoked concurrently with the same key.
func (dc *AssemblyFactoryController) syncAssemblyFactory(key string) error {
	// startTime := time.Now()
	// glog.V(4).Infof("Started syncing assemblyfactory %q (%v)", key, startTime)
	// defer func() {
	// 	glog.V(4).Infof("Finished syncing assemblyfactory %q (%v)", key, time.Now().Sub(startTime))
	// }()
	//
	// namespace, name, err := cache.SplitMetaNamespaceKey(key)
	// if err != nil {
	// 	return err
	// }
	// assemblyfactory, err := dc.afLister.AssemblyFactorys(namespace).Get(name)
	// if errors.IsNotFound(err) {
	// 	glog.V(2).Infof("AssemblyFactory %v has been deleted", key)
	// 	return nil
	// }
	// if err != nil {
	// 	return err
	// }
	//
	// // Deep-copy otherwise we are mutating our cache.
	// // TODO: Deep-copy only when needed.
	// d, err := util.AssemblyFactoryDeepCopy(assemblyfactory)
	// if err != nil {
	// 	return err
	// }

	// everything := metav1.LabelSelector{}
	// if reflect.DeepEqual(d.Spec.Selector, &everything) {
	// 	dc.eventRecorder.Eventf(d, v1.EventTypeWarning, "SelectingAll", "This assemblyfactory is selecting all pods. A non-empty selector is required.")
	// 	if d.Status.ObservedGeneration < d.Generation {
	// 		d.Status.ObservedGeneration = d.Generation
	// 		dc.client.Core().AssemblyFactorys().UpdateStatus(d)
	// 	}
	// 	return nil
	// }

	// // List Assemblys owned by this AssemblyFactory, while reconciling ControllerRef
	// // through adoption/orphaning.
	// rsList, err := dc.getAssemblysForAssemblyFactory(d)
	// if err != nil {
	// 	return err
	// }
	// // List all Pods owned by this AssemblyFactory, grouped by their Assembly.
	// // Current uses of the podMap are:
	// //
	// // * check if a Pod is labeled correctly with the pod-template-hash label.
	// // * check that no old Pods are running in the middle of Recreate AssemblyFactorys.
	// podMap, err := dc.getPodMapForAssemblyFactory(d, rsList)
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
	// 	_, oldRSs, err := dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, false)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	// So far the cleanup policy was executed once a assemblyfactory was paused, scaled up/down, or it
	// 	// successfully completed deploying a replica set. Decouple it from the strategies and have it
	// 	// run almost unconditionally - cleanupAssemblyFactory is safe by default.
	// 	dc.cleanupAssemblyFactory(oldRSs, d)
	// }
	//
	// // Update assemblyfactory conditions with an Unknown condition when pausing/resuming
	// // a assemblyfactory. In this way, we can be sure that we won't timeout when a user
	// // resumes a AssemblyFactory with a set progressDeadlineSeconds.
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
	// // make sure that the assemblyfactory has cleaned up its rollback spec in subsequent enqueues.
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
	// case v1.RecreateAssemblyFactoryStrategyType:
	// 	return dc.rolloutRecreate(d, rsList, podMap)
	// case v1.RollingUpdateAssemblyFactoryStrategyType:
	// 	return dc.rolloutRolling(d, rsList, podMap)
	// }
	return fmt.Errorf("unexpected assemblyfactory strategy type: %s" )// , d.Spec.Strategy.Type
}




// syncAssembly will sync the assembly with the given key.
// This function is not meant to be invoked concurrently with the same key.
func (dc *AssemblyFactoryController) syncAssembly(key string) error {
	startTime := time.Now()
	glog.V(4).Infof("Started syncing assemblyfactory %q (%v)", key, startTime)
	defer func() {
		glog.V(4).Infof("Finished syncing assemblyfactory %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}
	assembly, err := dc.assemblyLister.Assemblys(namespace).Get(name)
	if errors.IsNotFound(err) {
		glog.V(2).Infof("AssemblyFactory %v has been deleted", key)
		return nil
	}
	if err != nil {
		return err
	}

	if !isNodeDown(assembly) {
    return nil
	}

	// Deep-copy otherwise we are mutating our cache.
	// TODO: Deep-copy only when needed.
	d, err := util.AssemblyDeepCopy(assembly)
	if err != nil {
		return err
	}

  af := assembly.Spec.AssemblyFactory
  if af.Spec.Strategy == nil {
		return nil
	}

	switch af.Spec.Strategy.Type {
	case v1.RecreateAssemblyFactoryStrategyType:
		return dc.rolloutRecreate(d)
	case v1.RollingUpdateAssemblyFactoryStrategyType:
		return dc.rolloutRolling(d)
	}
	return fmt.Errorf("unexpected assemblyfactory strategy type: %s", af.Spec.Strategy.Type)
}


func isNodeDown(assembly *v1.Assembly) bool {
	return assembly.Status.Phase == v1.AssemblyUnknown && assembly.Status.Reason == nodepkg.NodeUnreachableAssemblyReason
}
