/*
 Copyright (c) 2018 Rio Advancement Inc.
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

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	nodepkg "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/integer"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"sort"
	"sync"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for kubernetes 1.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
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

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations    *controller.UIDTrackingControllerExpectations
	assemblyControl controller.AssemblyControlInterface

	// A ReplicaSet is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int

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
		client: client,
		// burstReplicas:    burstReplicas,
		// assemblyControl:       assemblyControl,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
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
	assembly := obj.(*v1.Assembly)

	if assembly.DeletionTimestamp != nil {
		// On a restart of the controller manager, it's possible for an object to
		// show up in a state that is already pending deletion.
		dc.deleteAssembly(assembly)
		return
	}

	// If it has a ControllerRef, that's all that matters.
	if controllerRef := controller.GetControllerOf(assembly); controllerRef != nil {
		d := dc.resolveControllerRef(assembly.Namespace, controllerRef)
		if d == nil {
			return
		}
		rsKey, err := controller.KeyFunc(assembly)
		if err != nil {
			return
		}
		glog.V(4).Infof("Assembly %s added.", assembly.Name)
		dc.expectations.CreationObserved(rsKey)
		dc.enqueueAssemblyFactory(d)
		return
	}

	// Otherwise, it's an orphan. Get a list of all matching AssemblyFactorys and sync
	// them to see if anyone wants to adopt it.
	ds := dc.getAssemblyFactorysForAssembly(assembly)
	if len(ds) == 0 {
		return
	}
	glog.V(4).Infof("Orphan Assembly %s added.", assembly.Name)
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
	assembly, ok := obj.(*v1.Assembly)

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
		assembly, ok = tombstone.Obj.(*v1.Assembly)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a Assembly %#v", obj))
			return
		}
	}

	controllerRef := controller.GetControllerOf(assembly)
	if controllerRef == nil {
		// No controller should care about orphans being deleted.
		return
	}
	d := dc.resolveControllerRef(assembly.Namespace, controllerRef)
	if d == nil {
		return
	}
	rsKey, err := controller.KeyFunc(assembly)
	if err != nil {
		return
	}
	glog.V(4).Infof("Assembly %s deleted.", assembly.Name)
	dc.expectations.DeletionObserved(rsKey, controller.AssemblyKey(assembly))
	dc.enqueueAssemblyFactory(d)
}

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
	// 	fresh, err := dc.client.CoreV1().AssemblyFactorys().Get(d.Name, metav1.GetOptions{})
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

	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing  %q (%v)", key, time.Since(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}
	rs, err := dc.afLister.AssemblyFactorys(namespace).Get(name)
	if errors.IsNotFound(err) {
		glog.V(4).Infof(" %v has been deleted", key)
		dc.expectations.DeleteExpectations(key)
		return nil
	}
	if err != nil {
		return err
	}

	rsNeedsSync := dc.expectations.SatisfiedExpectations(key)
	selector, err := metav1.LabelSelectorAsSelector(&metav1.LabelSelector{}) // rs.Spec.Selector
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Error converting assembly selector to selector: %v", err))
		return nil
	}

	// list all assemblys to include the assemblys that don't match the rs`s selector
	// anymore but has the stale controller ref.
	// TODO: Do the List and Filter in a single pass, or use an index.
	allAssemblys, err := dc.assemblyLister.Assemblys(rs.Namespace).List(labels.Everything())
	if err != nil {
		return err
	}
	// Ignore inactive assemblys.
	var filteredAssemblys []*v1.Assembly
	for _, assembly := range allAssemblys {
		if controller.IsAssemblyActive(assembly) {
			filteredAssemblys = append(filteredAssemblys, assembly)
		}
	}

	// NOTE: filteredAssemblys are pointing to objects from cache - if you need to
	// modify them, you need to copy it first.
	filteredAssemblys, err = dc.claimAssemblys(rs, selector, filteredAssemblys)
	if err != nil {
		return err
	}

	var manageReplicasErr error
	if rsNeedsSync && rs.DeletionTimestamp == nil {
		manageReplicasErr = dc.manageReplicas(filteredAssemblys, rs)
	}
	// rs = rs.DeepCopy()
	newStatus := calculateStatusFactory(rs, filteredAssemblys, manageReplicasErr)

	// Always updates status as assemblys come up or die.
	updatedAF, err := updateAssemblyFactoryStatus(dc.client.CoreV1().AssemblyFactorys(), rs, newStatus)
	if err != nil {
		// Multiple things could lead to this update failing. Requeuing the replica set ensures
		// Returning an error causes a requeue without forcing a hotloop
		return err
	}
	fmt.Printf("%v", updatedAF)
	// // Resync the AssemblyFactory after MinReadySeconds as a last line of defense to guard against clock-skew.
	// if manageReplicasErr == nil && updatedAF.Spec.MinReadySeconds > 0 &&
	// 	updatedAF.Status.ReadyReplicas == *(updatedAF.Replicas) &&
	// 	updatedAF.Status.AvailableReplicas != *(updatedAF.Replicas) {
	// 	dc.enqueueAssemblyFactoryAfter(updatedAF, time.Duration(updatedAF.Spec.MinReadySeconds)*time.Second)
	// }
	// if manageReplicasErr == nil && updatedAF.Replicas == 0 {
	// 		dc.enqueueAssemblyFactoryAfter(updatedAF, time.Duration(100)*time.Second)
	// }

	return manageReplicasErr
	return fmt.Errorf("unexpected assemblyfactory strategy type: %s") // , d.Spec.Strategy.Type
}

func (rsc *AssemblyFactoryController) claimAssemblys(rs *v1.AssemblyFactory, selector labels.Selector, filteredAssemblys []*v1.Assembly) ([]*v1.Assembly, error) {
	// If any adoptions are attempted, we should first recheck for deletion with
	// an uncached quorum read sometime after listing Assemblys (see #42639).
	canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
		fresh, err := rsc.client.CoreV1().AssemblyFactorys().Get(rs.Name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if fresh.UID != rs.UID {
			return nil, fmt.Errorf("original %v/%v is gone: got uid %v, wanted %v", rs.Namespace, rs.Name, fresh.UID, rs.UID)
		}
		return fresh, nil
	})
	cm := controller.NewAssemblyControllerRefManager(rsc.assemblyControl, rs, selector, controllerKind, canAdoptFunc)
	return cm.ClaimAssemblys(filteredAssemblys)
}

// manageReplicas checks and updates replicas for the given AssemblyFactory.
// Does NOT modify <filteredAssemblys>.
// It will requeue the replica set in case of an error while creating/deleting assemblys.
func (rsc *AssemblyFactoryController) manageReplicas(filteredAssemblys []*v1.Assembly, rs *v1.AssemblyFactory) error {
	diff := len(filteredAssemblys) - int(rs.Replicas)
	rsKey, err := controller.KeyFunc(rs)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for  %#v: %v", rs, err))
		return nil
	}
	if diff < 0 {
		diff *= -1
		if diff > rsc.burstReplicas {
			diff = rsc.burstReplicas
		}
		// TODO: Track UIDs of creates just like deletes. The problem currently
		// is we'd need to wait on the result of a create to record the assembly's
		// UID, which would require locking *across* the create, which will turn
		// into a performance bottleneck. We should generate a UID for the assembly
		// beforehand and store it via ExpectCreations.
		rsc.expectations.ExpectCreations(rsKey, diff)
		glog.V(2).Infof("Too few replicas for  %s/%s, need %d, creating %d", rs.Namespace, rs.Name, rs.Replicas, diff)
		// Batch the assembly creates. Batch sizes start at SlowStartInitialBatchSize
		// and double with each successful iteration in a kind of "slow start".
		// This handles attempts to start large numbers of assemblys that would
		// likely all fail with the same error. For example a project with a
		// low quota that attempts to create a large number of assemblys will be
		// prevented from spamming the API service with the assembly create requests
		// after one of its assemblys fails.  Conveniently, this also prevents the
		// event spam that those failures would generate.
		successfulCreations, err := slowStartBatch(diff, controller.SlowStartInitialBatchSize, func() error {
			boolPtr := func(b bool) *bool { return &b }
			controllerRef := &metav1.OwnerReference{
				APIVersion:         "v1",
				Kind:               rs.Kind,
				Name:               rs.Name,
				UID:                rs.UID,
				BlockOwnerDeletion: boolPtr(true),
				Controller:         boolPtr(true),
			}
			err := rsc.assemblyControl.CreateAssemblysWithControllerRef(rs.Namespace, nil, rs, controllerRef)
			if err != nil && errors.IsTimeout(err) {
				// Assembly is created but its initialization has timed out.
				// If the initialization is successful eventually, the
				// controller will observe the creation via the informer.
				// If the initialization fails, or if the assembly keeps
				// uninitialized for a long time, the informer will not
				// receive any update, and the controller will create a new
				// assembly when the expectation expires.
				return nil
			}
			return err
		})

		// Any skipped assemblys that we never attempted to start shouldn't be expected.
		// The skipped assemblys will be retried later. The next controller resync will
		// retry the slow start process.
		if skippedAssemblys := diff - successfulCreations; skippedAssemblys > 0 {
			glog.V(2).Infof("Slow-start failure. Skipping creation of %d assemblys, decrementing expectations for  %v/%v", skippedAssemblys, rs.Namespace, rs.Name)
			for i := 0; i < skippedAssemblys; i++ {
				// Decrement the expected number of creates because the informer won't observe this assembly
				rsc.expectations.CreationObserved(rsKey)
			}
		}
		return err
	} else if diff > 0 {
		if diff > rsc.burstReplicas {
			diff = rsc.burstReplicas
		}
		glog.V(2).Infof("Too many replicas for  %s/%s, need %d, deleting %d", rs.Namespace, rs.Name, rs.Replicas, diff)

		// Choose which Assemblys to delete, preferring those in earlier phases of startup.
		assemblysToDelete := getAssemblysToDelete(filteredAssemblys, diff)

		// Snapshot the UIDs (ns/name) of the assemblys we're expecting to see
		// deleted, so we know to record their expectations exactly once either
		// when we see it as an update of the deletion timestamp, or as a delete.
		// Note that if the labels on a assembly/rs change in a way that the assembly gets
		// orphaned, the rs will only wake up after the expectations have
		// expired even if other assemblys are deleted.
		rsc.expectations.ExpectDeletions(rsKey, getAssemblyKeys(assemblysToDelete))

		errCh := make(chan error, diff)
		var wg sync.WaitGroup
		wg.Add(diff)
		for _, assembly := range assemblysToDelete {
			go func(targetAssembly *v1.Assembly) {
				defer wg.Done()
				if err := rsc.assemblyControl.DeleteAssembly(rs.Namespace, targetAssembly.Name, rs); err != nil {
					// Decrement the expected number of deletes because the informer won't observe this deletion
					assemblyKey := controller.AssemblyKey(targetAssembly)
					glog.V(2).Infof("Failed to delete %v, decrementing expectations for  %s/%s", assemblyKey, rs.Namespace, rs.Name)
					rsc.expectations.DeletionObserved(rsKey, assemblyKey)
					errCh <- err
				}
			}(assembly)
		}
		wg.Wait()

		select {
		case err := <-errCh:
			// all errors have been reported before and they're likely to be the same, so we'll only return the first one we hit.
			if err != nil {
				return err
			}
		default:
		}
	}

	return nil
}

func getAssemblyKeys(assemblys []*v1.Assembly) []string {
	assemblyKeys := make([]string, 0, len(assemblys))
	for _, assembly := range assemblys {
		assemblyKeys = append(assemblyKeys, controller.AssemblyKey(assembly))
	}
	return assemblyKeys
}

func getAssemblysToDelete(filteredAssemblys []*v1.Assembly, diff int) []*v1.Assembly {
	// No need to sort assemblys if we are about to delete all of them.
	// diff will always be <= len(filteredAssemblys), so not need to handle > case.
	if diff < len(filteredAssemblys) {
		// Sort the assemblys in the order such that not-ready < ready, unscheduled
		// < scheduled, and pending < running. This ensures that we delete assemblys
		// in the earlier stages whenever possible.
		sort.Sort(controller.ActiveAssemblys(filteredAssemblys))
	}
	return filteredAssemblys[:diff]
}

// slowStartBatch tries to call the provided function a total of 'count' times,
// starting slow to check for errors, then speeding up if calls succeed.
//
// It groups the calls into batches, starting with a group of initialBatchSize.
// Within each batch, it may call the function multiple times concurrently.
//
// If a whole batch succeeds, the next batch may get exponentially larger.
// If there are any failures in a batch, all remaining batches are skipped
// after waiting for the current batch to complete.
//
// It returns the number of successful calls to the function.
func slowStartBatch(count int, initialBatchSize int, fn func() error) (int, error) {
	remaining := count
	successes := 0
	for batchSize := integer.IntMin(remaining, initialBatchSize); batchSize > 0; batchSize = integer.IntMin(2*batchSize, remaining) {
		errCh := make(chan error, batchSize)
		var wg sync.WaitGroup
		wg.Add(batchSize)
		for i := 0; i < batchSize; i++ {
			go func() {
				defer wg.Done()
				if err := fn(); err != nil {
					errCh <- err
				}
			}()
		}
		wg.Wait()
		curSuccesses := batchSize - len(errCh)
		successes += curSuccesses
		if len(errCh) > 0 {
			return successes, <-errCh
		}
		remaining -= batchSize
	}
	return successes, nil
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
