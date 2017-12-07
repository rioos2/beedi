/*
 Copyright (c) 2017 RioCorp Inc.
*/

// If you make changes to this file, you should also make the corresponding change in ReplicationController.

package assemblyfactory

import (
	"fmt"
	"reflect"
	"sort"
	"sync"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/pkg/api"
	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	// extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/extensions/v1beta1"
	// extensionslisters "gitlab.com/rioos/beedi/pkg/client/listers/extensions/v1beta1"
	// "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	// extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for kubernetes 1.0.
	BurstReplicas = 500

	MinReadySeconds = 120
	// The number of times we retry updating a AssemblyFactory's status.
	statusUpdateRetries = 1
)

// controllerKind contains the schema.GroupVersionKind for this controller type.
var controllerKind = v1.SchemeGroupVersion.WithKind("AssemblyFactory")

// AssemblyFactoryController is responsible for synchronizing AssemblyFactory objects stored
// in the system with actual running assemblys.
type AssemblyFactoryController struct {
	aranClient clientset.Interface
	assemblyControl controller.AssemblyControlInterface

	// A AssemblyFactory is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int
	// To allow injection of syncAssemblyFactory for testing.
	syncHandler func(rsKey string) error

	// A TTLCache of assembly creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of AssemblyFactorys, populated by the shared informer passed to NewAssemblyFactoryController
	rsLister corelisters.AssemblyFactoryLister
	// rsListerSynced returns true if the assembly store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	rsListerSynced cache.InformerSynced

	// A store of assemblys, populated by the shared informer passed to NewAssemblyFactoryController
	assemblyLister corelisters.AssemblyLister
	// assemblyListerSynced returns true if the assembly store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewAssemblyFactoryController configures a replica set controller with the specified event recorder
func NewAssemblyFactoryController(rsInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface, burstReplicas int) *AssemblyFactoryController {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("assemblyfactory_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	rsc := &AssemblyFactoryController{
		aranClient: aranClient,
		assemblyControl: controller.RealAssemblyControl{
			AranClient: aranClient,
			Recorder:   eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "assemblyfactory-controller"}),
		},
		burstReplicas: burstReplicas,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assemblyfactory"),
	}

	rsInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    rsc.enqueueAssemblyFactory,
		UpdateFunc: rsc.updateRS,
		// This will enter the sync loop and no-op, because the replica set has been deleted from the store.
		// Note that deleting a replica set immediately after scaling it to 0 will not work. The recommended
		// way of achieving this is by performing a `stop` operation on the replica set.
		DeleteFunc: rsc.enqueueAssemblyFactory,
	})
	rsc.rsLister = rsInformer.Lister()
	rsc.rsListerSynced = rsInformer.Informer().HasSynced

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: rsc.addAssembly,
		// This invokes the AssemblyFactory for every assembly change, eg: host assignment. Though this might seem like
		// overkill the most frequent assembly update is status, and the associated AssemblyFactory will only list from
		// local storage, so it should be ok.
		UpdateFunc: rsc.updateAssembly,
		DeleteFunc: rsc.deleteAssembly,
	})
	rsc.assemblyLister = assemblyInformer.Lister()
	rsc.assemblyListerSynced = assemblyInformer.Informer().HasSynced

	rsc.syncHandler = rsc.syncAssemblyFactory

	return rsc
}

// SetEventRecorder replaces the event recorder used by the AssemblyFactoryController
// with the given recorder. Only used for testing.
func (rsc *AssemblyFactoryController) SetEventRecorder(recorder record.EventRecorder) {
	// TODO: Hack. We can't cleanly shutdown the event recorder, so benchmarks
	// need to pass in a fake.
	rsc.assemblyControl = controller.RealAssemblyControl{AranClient: rsc.aranClient, Recorder: recorder}
}

// Run begins watching and syncing.
func (rsc *AssemblyFactoryController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer rsc.queue.ShutDown()

	glog.Infof("Starting replica set controller")
	defer glog.Infof("Shutting down replica set Controller")

	if !controller.WaitForCacheSync("replica set", stopCh, rsc.assemblyListerSynced, rsc.rsListerSynced) {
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
func (rsc *AssemblyFactoryController) resolveControllerRef(namespace string, controllerRef *metav1.OwnerReference) *v1.AssemblyFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.
	if controllerRef.Kind != controllerKind.Kind {
		return nil
	}
	rs, err := rsc.rsLister.AssemblyFactorys(namespace).Get(controllerRef.Name)
	if err != nil {
		return nil
	}
	if rs.UID != controllerRef.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return rs
}

// callback when RS is updated
func (rsc *AssemblyFactoryController) updateRS(old, cur interface{}) {
	oldRS := old.(*v1.AssemblyFactory)
	curRS := cur.(*v1.AssemblyFactory)

	// You might imagine that we only really need to enqueue the
	// replica set when Spec changes, but it is safer to sync any
	// time this function is triggered. That way a full informer
	// resync can requeue any replica set that don't yet have assemblys
	// but whose last attempts at creating a assembly have failed (since
	// we don't block on creation of assemblys) instead of those
	// replica sets stalling indefinitely. Enqueueing every time
	// does result in some spurious syncs (like when Status.Replica
	// is updated and the watch notification from it retriggers
	// this function), but in general extra resyncs shouldn't be
	// that bad as AssemblyFactorys that haven't met expectations yet won't
	// sync, and all the listing is done using local stores.
	if oldRS.Replicas != curRS.Replicas {
		glog.V(4).Infof("Replica set %v updated. Desired assembly count change: %d->%d", curRS.Name, oldRS.Replicas, curRS.Replicas)
	}
	rsc.enqueueAssemblyFactory(cur)
}

// When a assembly is created, enqueue the replica set that manages it and update its expectations.
func (rsc *AssemblyFactoryController) addAssembly(obj interface{}) {
	assembly := obj.(*v1.Assembly)

	if assembly.DeletionTimestamp != nil {
		// on a restart of the controller manager, it's possible a new assembly shows up in a state that
		// is already pending deletion. Prevent the assembly from being a creation observation.
		rsc.deleteAssembly(assembly)
		return
	}

	// If it has a ControllerRef, that's all that matters.
	if controllerRef := controller.GetControllerOf(assembly); controllerRef != nil {
		rs := rsc.resolveControllerRef(assembly.Namespace, controllerRef)
		if rs == nil {
			return
		}
		rsKey, err := controller.KeyFunc(rs)
		if err != nil {
			return
		}
		glog.V(4).Infof("Assembly %s created: %#v.", assembly.Name, assembly)
		rsc.expectations.CreationObserved(rsKey)
		rsc.enqueueAssemblyFactory(rs)
		return
	}

	glog.V(4).Infof("Orphan Assembly %s created: %#v.", assembly.Name, assembly)
	rsc.enqueueAssemblyFactory(assembly.Spec.AssemblyFactory)
}

// When a assembly is updated, figure out what replica set/s manage it and wake them
// up. If the labels of the assembly have changed we need to awaken both the old
// and new replica set. old and cur must be *v1.Assembly types.
func (rsc *AssemblyFactoryController) updateAssembly(old, cur interface{}) {
	curAssembly := cur.(*v1.Assembly)
	oldAssembly := old.(*v1.Assembly)
	if curAssembly.ResourceVersion == oldAssembly.ResourceVersion {
		// Periodic resync will send update events for all known assemblys.
		// Two different versions of the same assembly will always have different RVs.
		return
	}

	labelChanged := !reflect.DeepEqual(curAssembly.Labels, oldAssembly.Labels)
	if curAssembly.DeletionTimestamp != nil {
		// when a assembly is deleted gracefully it's deletion timestamp is first modified to reflect a grace period,
		// and after such time has passed, the nodelet actually deletes it from the store. We receive an update
		// for modification of the deletion timestamp and expect an rs to create more replicas asap, not wait
		// until the nodelet actually deletes the assembly. This is different from the Phase of a assembly changing, because
		// an rs never initiates a phase change, and so is never asleep waiting for the same.
		rsc.deleteAssembly(curAssembly)
		if labelChanged {
			// we don't need to check the oldAssembly.DeletionTimestamp because DeletionTimestamp cannot be unset.
			rsc.deleteAssembly(oldAssembly)
		}
		return
	}

	curControllerRef := controller.GetControllerOf(curAssembly)
	oldControllerRef := controller.GetControllerOf(oldAssembly)
	controllerRefChanged := !reflect.DeepEqual(curControllerRef, oldControllerRef)
	if controllerRefChanged && oldControllerRef != nil {
		// The ControllerRef was changed. Sync the old controller, if any.
		if rs := rsc.resolveControllerRef(oldAssembly.Namespace, oldControllerRef); rs != nil {
			rsc.enqueueAssemblyFactory(rs)
		}
	}

	// If it has a ControllerRef, that's all that matters.
	if curControllerRef != nil {
		rs := rsc.resolveControllerRef(curAssembly.Namespace, curControllerRef)
		if rs == nil {
			return
		}
		glog.V(4).Infof("Assembly %s updated, objectMeta %+v -> %+v.", curAssembly.Name, oldAssembly.ObjectMeta, curAssembly.ObjectMeta)
		rsc.enqueueAssemblyFactory(rs)
		// TODO: MinReadySeconds in the Assembly will generate an Available condition to be added in
		// the Assembly status which in turn will trigger a requeue of the owning replica set thus
		// having its status updated with the newly available replica. For now, we can fake the
		// update by resyncing the controller MinReadySeconds after the it is requeued because
		// a Assembly transitioned to Ready.
		// Note that this still suffers from #29229, we are just moving the problem one level
		// "closer" to nodelet (from the deployment to the replica set controller).
		if !assemblyutil.IsAssemblyReady(oldAssembly) && assemblyutil.IsAssemblyReady(curAssembly) && MinReadySeconds > 0 {
			glog.V(2).Infof("AssemblyFactory %q will be enqueued after %ds for availability check", rs.Name, MinReadySeconds)
			// Add a second to avoid milliseconds skew in AddAfter.
			// See https://github.com/kubernetes/kubernetes/issues/39785#issuecomment-279959133 for more info.
			rsc.enqueueAssemblyFactoryAfter(rs, (time.Duration(MinReadySeconds)*time.Second)+time.Second)
		}
		return
	}

	// Otherwise, it's an orphan. If anything changed, sync matching controllers
	// to see if anyone wants to adopt it now.
	if labelChanged || controllerRefChanged {
		rss := curAssembly.Spec.AssemblyFactory
		if rss == nil {
			return
		}
		glog.V(4).Infof("Orphan Assembly %s updated, objectMeta %+v -> %+v.", curAssembly.Name, oldAssembly.ObjectMeta, curAssembly.ObjectMeta)
		rsc.enqueueAssemblyFactory(rss)

	}
}

// When a assembly is deleted, enqueue the replica set that manages the assembly and update its expectations.
// obj could be an *v1.Assembly, or a DeletionFinalStateUnknown marker item.
func (rsc *AssemblyFactoryController) deleteAssembly(obj interface{}) {
	assembly, ok := obj.(*v1.Assembly)

	// When a delete is dropped, the relist will notice a assembly in the store not
	// in the list, leading to the insertion of a tombstone object which contains
	// the deleted key/value. Note that this value might be stale. If the assembly
	// changed labels the new AssemblyFactory will not be woken up till the periodic resync.
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("couldn't get object from tombstone %+v", obj))
			return
		}
		assembly, ok = tombstone.Obj.(*v1.Assembly)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("tombstone contained object that is not a assembly %#v", obj))
			return
		}
	}

	controllerRef := controller.GetControllerOf(assembly)
	if controllerRef == nil {
		// No controller should care about orphans being deleted.
		return
	}
	rs := rsc.resolveControllerRef(assembly.Namespace, controllerRef)
	if rs == nil {
		return
	}
	rsKey, err := controller.KeyFunc(rs)
	if err != nil {
		return
	}
	glog.V(4).Infof("Assembly %s/%s deleted through %v, timestamp %+v: %#v.", assembly.Namespace, assembly.Name, utilruntime.GetCaller(), assembly.DeletionTimestamp, assembly)
	rsc.expectations.DeletionObserved(rsKey, controller.AssemblyKey(assembly))
	rsc.enqueueAssemblyFactory(rs)
}

// obj could be an *v1.AssemblyFactory, or a DeletionFinalStateUnknown marker item.
func (rsc *AssemblyFactoryController) enqueueAssemblyFactory(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	rsc.queue.Add(key)
}

// obj could be an *v1.AssemblyFactory, or a DeletionFinalStateUnknown marker item.
func (rsc *AssemblyFactoryController) enqueueAssemblyFactoryAfter(obj interface{}, after time.Duration) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	rsc.queue.AddAfter(key, after)
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (rsc *AssemblyFactoryController) worker() {
	for rsc.processNextWorkItem() {
	}
}

func (rsc *AssemblyFactoryController) processNextWorkItem() bool {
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

// manageReplicas checks and updates replicas for the given AssemblyFactory.
// Does NOT modify <filteredAssemblys>.
// It will requeue the replica set in case of an error while creating/deleting assemblys.
func (rsc *AssemblyFactoryController) manageReplicas(filteredAssemblys []*v1.Assembly, rs *v1.AssemblyFactory) error {
	diff := len(filteredAssemblys) - int(rs.Replicas)
	rsKey, err := controller.KeyFunc(rs)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for AssemblyFactory %#v: %v", rs, err))
		return nil
	}
	var errCh chan error
	if diff < 0 {
		diff *= -1
		errCh = make(chan error, diff)
		if diff > rsc.burstReplicas {
			diff = rsc.burstReplicas
		}
		// TODO: Track UIDs of creates just like deletes. The problem currently
		// is we'd need to wait on the result of a create to record the assembly's
		// UID, which would require locking *across* the create, which will turn
		// into a performance bottleneck. We should generate a UID for the assembly
		// beforehand and store it via ExpectCreations.
		rsc.expectations.ExpectCreations(rsKey, diff)
		var wg sync.WaitGroup
		wg.Add(diff)
		glog.V(2).Infof("Too few %q/%q replicas, need %d, creating %d", rs.Namespace, rs.Name, rs.Replicas, diff)
		for i := 0; i < diff; i++ {
			go func() {
				defer wg.Done()
				var err error
				boolPtr := func(b bool) *bool { return &b }
				controllerRef := &metav1.OwnerReference{
					APIVersion:         controllerKind.GroupVersion().String(),
					Kind:               controllerKind.Kind,
					Name:               rs.Name,
					UID:                rs.UID,
					BlockOwnerDeletion: boolPtr(true),
					Controller:         boolPtr(true),
				}
				template := &v1.AssemblyTemplateSpec{

				}
				err = rsc.assemblyControl.CreateAssemblysWithControllerRef(rs.Namespace, template, rs, controllerRef)
				if err != nil {
					// Decrement the expected number of creates because the informer won't observe this assembly
					glog.V(2).Infof("Failed creation, decrementing expectations for replica set %q/%q", rs.Namespace, rs.Name)
					rsc.expectations.CreationObserved(rsKey)
					errCh <- err
				}
			}()
		}
		wg.Wait()
	} else if diff > 0 {
		if diff > rsc.burstReplicas {
			diff = rsc.burstReplicas
		}
		errCh = make(chan error, diff)
		glog.V(2).Infof("Too many %q/%q replicas, need %d, deleting %d", rs.Namespace, rs.Name, rs.Replicas, diff)
		// No need to sort assemblys if we are about to delete all of them
		if rs.Replicas != 0 {
			// Sort the assemblys in the order such that not-ready < ready, unscheduled
			// < scheduled, and pending < running. This ensures that we delete assemblys
			// in the earlier stages whenever possible.
			sort.Sort(controller.ActiveAssemblys(filteredAssemblys))
		}
		// Snapshot the UIDs (ns/name) of the assemblys we're expecting to see
		// deleted, so we know to record their expectations exactly once either
		// when we see it as an update of the deletion timestamp, or as a delete.
		// Note that if the labels on a assembly/rs change in a way that the assembly gets
		// orphaned, the rs will only wake up after the expectations have
		// expired even if other assemblys are deleted.
		deletedAssemblyKeys := []string{}
		for i := 0; i < diff; i++ {
			deletedAssemblyKeys = append(deletedAssemblyKeys, controller.AssemblyKey(filteredAssemblys[i]))
		}
		rsc.expectations.ExpectDeletions(rsKey, deletedAssemblyKeys)
		var wg sync.WaitGroup
		wg.Add(diff)
		for i := 0; i < diff; i++ {
			go func(ix int) {
				defer wg.Done()
				if err := rsc.assemblyControl.DeleteAssembly(rs.Namespace, filteredAssemblys[ix].Name, rs); err != nil {
					// Decrement the expected number of deletes because the informer won't observe this deletion
					assemblyKey := controller.AssemblyKey(filteredAssemblys[ix])
					glog.V(2).Infof("Failed to delete %v, decrementing expectations for controller %q/%q", assemblyKey, rs.Namespace, rs.Name)
					rsc.expectations.DeletionObserved(rsKey, assemblyKey)
					errCh <- err
				}
			}(i)
		}
		wg.Wait()
	}

	select {
	case err := <-errCh:
		// all errors have been reported before and they're likely to be the same, so we'll only return the first one we hit.
		if err != nil {
			return err
		}
	default:
	}
	return nil
}

// syncAssemblyFactory will sync the AssemblyFactory with the given key if it has had its expectations fulfilled,
// meaning it did not expect to see any more of its assemblys created or deleted. This function is not meant to be
// invoked concurrently with the same key.
func (rsc *AssemblyFactoryController) syncAssemblyFactory(key string) error {
	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing replica set %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}
	rs, err := rsc.rsLister.AssemblyFactorys(namespace).Get(name)
	if errors.IsNotFound(err) {
		glog.V(4).Infof("AssemblyFactory has been deleted %v", key)
		rsc.expectations.DeleteExpectations(key)
		return nil
	}
	if err != nil {
		return err
	}

	rsNeedsSync := rsc.expectations.SatisfiedExpectations(key)
	selector := labels.NewSelector()
	// selector, err := metav1.LabelSelectorAsSelector(rs.Spec.NodeSelector)
	// if err != nil {
	// 	utilruntime.HandleError(fmt.Errorf("Error converting assembly selector to selector: %v", err))
	// 	return nil
	// }

	// list all assemblys to include the assemblys that don't match the rs`s selector
	// anymore but has the stale controller ref.
	// TODO: Do the List and Filter in a single pass, or use an index.
	allAssemblys, err := rsc.assemblyLister.Assemblys(rs.Namespace).List(labels.Everything())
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
	// If any adoptions are attempted, we should first recheck for deletion with
	// an uncached quorum read sometime after listing Assemblys (see #42639).
	canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
		fresh, err := rsc.aranClient.CoreV1().AssemblyFactorys().Get(rs.Name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if fresh.UID != rs.UID {
			return nil, fmt.Errorf("original AssemblyFactory %v/%v is gone: got uid %v, wanted %v", rs.Namespace, rs.Name, fresh.UID, rs.UID)
		}
		return fresh, nil
	})
	cm := controller.NewAssemblyControllerRefManager(rsc.assemblyControl, rs, selector, controllerKind, canAdoptFunc)
	// NOTE: filteredAssemblys are pointing to objects from cache - if you need to
	// modify them, you need to copy it first.
	filteredAssemblys, err = cm.ClaimAssemblys(filteredAssemblys)
	if err != nil {
		return err
	}

	var manageReplicasErr error
	if rsNeedsSync && rs.DeletionTimestamp == nil {
		manageReplicasErr = rsc.manageReplicas(filteredAssemblys, rs)
	}

	copy, err := api.Scheme.DeepCopy(rs)
	if err != nil {
		return err
	}
	rs = copy.(*v1.AssemblyFactory)

	newStatus := calculateStatus(rs, filteredAssemblys, manageReplicasErr)
  replicas := 1
	// Always updates status as assemblys come up or die.
	updatedRS, err := updateAssemblyFactoryStatus(rsc.aranClient.Core().AssemblyFactorys(), rs, replicas, newStatus)
	if err != nil {
		// Multiple things could lead to this update failing. Requeuing the replica set ensures
		// Returning an error causes a requeue without forcing a hotloop
		return err
	}
	// Resync the AssemblyFactory after MinReadySeconds as a last line of defense to guard against clock-skew.
	if manageReplicasErr == nil && MinReadySeconds > 0 {// &&
		// updatedRS.Status.ReadyReplicas == updatedRS.Replicas &&
		// updatedRS.Status.AvailableReplicas != updatedRS.Replicas {
		rsc.enqueueAssemblyFactoryAfter(updatedRS, time.Duration(MinReadySeconds)*time.Second)
	}
	return manageReplicasErr
}
