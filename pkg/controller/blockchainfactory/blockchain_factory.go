/* Copyright (c) 2018 Rio Advancement Inc.*/

// Package blockchainfactory contains all the logic for handling BlockChainFactorys.
// It implements a set of strategies (rolling, recreate, delete) during the deployment of an application.

package blockchainfactory

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	nodepkg "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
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
	// maxRetries is the number of times a blockchainfactory will be retried before it is dropped out of the queue.
	// With the current rate-limiter in use (5ms*2^(maxRetries-1)) the following numbers represent the times
	// a blockchainfactory is going to be requeued:
	//
	// 5ms, 10ms, 20ms, 40ms, 80ms, 160ms, 320ms, 640ms, 1.3s, 2.6s, 5.1s, 10.2s, 20.4s, 41s, 82s
	maxRetries = 15
)

// controllerKind contains the schema.GroupVersionKind for this controller type.
var controllerKind = v1.SchemeGroupVersion.WithKind("BlockChainFactory")

// BlockChainFactoryController is responsible for synchronizing BlockChainFactory objects stored
// in the system with actual running replica sets and pods.
type BlockChainFactoryController struct {
	client        clientset.Interface
	eventRecorder record.EventRecorder

	// To allow injection of syncBlockChainFactory for testing.
	syncHandler func(bcfKey string) error

	// To allow injection of syncAssembly for testing.
	syncAssemblyHandler func(aKey string) error
	// used for unit testing

	// factorLister can list/get blockchainfactorys from the shared informer's store
	factorLister corelisters.BlockChainFactoryLister
	// assemblyLister can list/get assembly sets from the shared informer's store
	assemblyLister corelisters.AssemblyLister
	// serviceLister can list/get sevices from the shared informer's store
	serviceLister corelisters.ServiceLister

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations    *controller.UIDTrackingControllerExpectations
	assemblyControl controller.AssemblyControlInterface

	// A ReplicaSet is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int

	// factorListerSynced returns true if the BlockChainFactory store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	factorListerSynced cache.InformerSynced
	// assemblyListerSynced returns true if the Assembly store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced
	// serviceListerSynced returns true if the Service store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	serviceListerSynced cache.InformerSynced

	listerSyncMap cache.InformerSyncedMap

	// BlockChainFactorys that need to be synced
	queue workqueue.RateLimitingInterface
	// Assemblys that need to be synced
	assemblyQueue workqueue.RateLimitingInterface
}

// NewBlockChainFactoryController creates a new BlockChainFactoryController.
func NewBlockChainFactoryController(
	factoryInformer coreinformers.BlockChainFactoryInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	serviceInformer coreinformers.ServiceInformer,
	client clientset.Interface) *BlockChainFactoryController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(client.Core().RESTClient()).Events("")})

	if client != nil && client.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("blockchainfactory_controller", client.Core().RESTClient().GetRateLimiter())
	}
	dc := &BlockChainFactoryController{
		client:        client,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		eventRecorder: eventBroadcaster.NewRecorder(api.Scheme, v1.EventSource{Component: "blockchainfactory-controller"}),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "blockchainfactory-controller"),
		assemblyQueue: workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "blockchainfactory-controller-assemblyy"),
	}

	factoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    dc.addBlockChainFactory,
		UpdateFunc: dc.updateBlockChainFactory,
		// This will enter the sync loop and no-op, because the blockchainfactory has been deleted from the store.
		DeleteFunc: dc.deleteBlockChainFactory,
	})

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    dc.addAssembly,
		UpdateFunc: dc.updateAssembly,
		DeleteFunc: dc.deleteAssembly,
	})

	dc.syncHandler = dc.syncBlockChainFactory
	dc.syncAssemblyHandler = dc.syncAssembly

	dc.factorLister = factoryInformer.Lister()
	dc.assemblyLister = assemblyInformer.Lister()
	dc.serviceLister = serviceInformer.Lister()
	dc.listerSyncMap = map[string]cache.InformerSynced{
		"blockchain-factory": factoryInformer.Informer().HasSynced,
		"assembly":           assemblyInformer.Informer().HasSynced,
		"service":            serviceInformer.Informer().HasSynced,
	}

	return dc
}

// Run begins watching and syncing.
func (dc *BlockChainFactoryController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer dc.queue.ShutDown()

	glog.Infof("Starting blockchainfactory controller")
	defer glog.Infof("Shutting down blockchainfactory controller")

	if !controller.WaitForCacheSyncMap("blockchainfactory", stopCh, dc.listerSyncMap) {
		return
	}

	glog.Infof("Starting blockchainfactory controller workers [%d] ", workers)
	for i := 0; i < workers; i++ {
		go wait.Until(dc.worker, time.Second, stopCh)
		go wait.Until(dc.assemblyWorker, time.Second, stopCh)
	}

	glog.Infof("Starting blockchainfactory controller works [%d] OK", workers)
	<-stopCh
}

func (dc *BlockChainFactoryController) addBlockChainFactory(obj interface{}) {
	d, ok := obj.(*v1.BlockChainFactory)
	if !ok {
		return
	}
	glog.V(4).Infof("Adding blockchainfactory %s", d.Name)
	dc.enqueueBlockChainFactory(d)
}

func (as *BlockChainFactoryController) enqueueBlockChainFactory(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}
	as.queue.Add(key)
}

func (dc *BlockChainFactoryController) enqueueRateLimited(blockchainfactory *v1.BlockChainFactory) {
	key, err := controller.AccountKeyFunc(blockchainfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", blockchainfactory, err))
		return
	}

	dc.queue.AddRateLimited(key)
}

func (as *BlockChainFactoryController) enqueueAssembly(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}
	as.assemblyQueue.Add(key)
}

// enqueueAfter will enqueue a blockchainfactory after the provided amount of time.
func (dc *BlockChainFactoryController) enqueueAfter(blockchainfactory *v1.BlockChainFactory, after time.Duration) {
	key, err := controller.AccountKeyFunc(blockchainfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", blockchainfactory, err))
		return
	}

	dc.queue.AddAfter(key, after)
}

func (dc *BlockChainFactoryController) updateBlockChainFactory(old, cur interface{}) {
	oldD := old.(*v1.BlockChainFactory)
	curD := cur.(*v1.BlockChainFactory)
	glog.V(4).Infof("Updating blockchainfactory %s", oldD.Name)
	dc.enqueueBlockChainFactory(curD)
}

func (dc *BlockChainFactoryController) deleteBlockChainFactory(obj interface{}) {
	d, ok := obj.(*v1.BlockChainFactory)
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
			return
		}
		d, ok = tombstone.Obj.(*v1.BlockChainFactory)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a BlockChainFactory %#v", obj))
			return
		}
	}
	glog.V(4).Infof("Deleting blockchainfactory %s", d.Name)
	dc.enqueueBlockChainFactory(d)
}

// addAssembly enqueues the blockchainfactory that manages a Assembly when the Assembly is created.
func (dc *BlockChainFactoryController) addAssembly(obj interface{}) {
	assembly := obj.(*v1.Assembly)
	if assembly.DeletedAt != "" {
		// On a restart of the controller manager, it's possible for an object to
		// show up in a state that is already pending deletion.
		dc.deleteAssembly(assembly)
		return
	}

	// If it has a ControllerRef, that's all that matters.
	if controllerRef := controller.GetControllerOf(assembly); controllerRef != nil {
		d := dc.resolveControllerRef(assembly.Account, controllerRef)
		if d == nil {
			return
		}

		rsKey, err := controller.AccountKeyFunc(assembly)
		if err != nil {
			return
		}
		glog.V(1).Infof("Assembly %s added.", assembly.Name)
		dc.expectations.CreationObserved(rsKey)
		dc.enqueueBlockChainFactory(d)
		dc.enqueueAssembly(assembly)
		return
	}
	// Otherwise, it's an orphan. Get a list of all matching BlockChainFactorys and sync
	// them to see if anyone wants to adopt it.
	ds := dc.getBlockChainFactorysForAssembly(assembly)
	if len(ds) == 0 {
		return
	}
	glog.V(4).Infof("Orphan Assembly %s added.", assembly.Name)
	for _, d := range ds {
		dc.enqueueBlockChainFactory(d)
	}
}

// getBlockChainFactorysForAssembly returns a list of BlockChainFactorys that potentially
// match a Assembly.
func (dc *BlockChainFactoryController) getBlockChainFactorysForAssembly(assembly *v1.Assembly) []*v1.BlockChainFactory {
	res := []*v1.BlockChainFactory{}
	blockchainfactorys, err := dc.factorLister.List(labels.Everything())
	if err != nil || blockchainfactorys == nil {
		return res
	}
	for _, factory := range blockchainfactorys {
		if assembly.ParentId() == factory.Id {
			res = append(res, factory)
		}
	}

	return res
}

// updateAssembly figures out what blockchainfactory(s) manage a Assembly when the Assembly
// is updated and wake them up. If the anything of the Assemblys have changed, we need to
// awaken both the old and new blockchainfactorys. old and cur must be *v1.Assembly
// types.
func (dc *BlockChainFactoryController) updateAssembly(old, cur interface{}) {
	curRS := cur.(*v1.Assembly)
	oldRS := old.(*v1.Assembly)

	curControllerRef := controller.GetOwnerOf(curRS)
	controllerRefChanged := !reflect.DeepEqual(curRS.Status, oldRS.Status)
	if controllerRefChanged && curControllerRef != nil {
		// The ControllerRef was changed. Sync the old controller, if any.
		if d := dc.resolveControllerRef(oldRS.Account, curControllerRef); d != nil {
			dc.enqueueBlockChainFactory(d)
		}
	}
}

// deleteAssembly enqueues the blockchainfactory that manages a Assembly when
// the Assembly is deleted. obj could be an *v1.Assembly, or
// a DeletionFinalStateUnknown marker item.
func (dc *BlockChainFactoryController) deleteAssembly(obj interface{}) {
	assembly, ok := obj.(*v1.Assembly)

	// When a delete is dropped, the relist will notice a pod in the store not
	// in the list, leading to the insertion of a tombstone object which contains
	// the deleted key/value. Note that this value might be stale. If the Assembly
	// changed labels the new blockchainfactory will not be woken up till the periodic resync.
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
	d := dc.resolveControllerRef(assembly.Account, controllerRef)
	if d == nil {
		return
	}
	rsKey, err := controller.AccountKeyFunc(assembly)
	if err != nil {
		return
	}
	glog.V(4).Infof("Assembly %s deleted.", assembly.Name)
	dc.expectations.DeletionObserved(rsKey, controller.AssemblyKey(assembly))
	dc.enqueueBlockChainFactory(d)
}

// getBlockChainFactoryForService returns the blockchainfactory managing the given Pod.
func (dc *BlockChainFactoryController) getBlockChainFactoryForService(service *v1.Service) *v1.BlockChainFactory {
	// Find the owning replica set
	var bcf *v1.BlockChainFactory
	var err error
	controllerRef := controller.GetControllerOf(service)
	if controllerRef == nil {
		// No controller owns this Pod.
		return nil
	}
	if controllerRef.Kind != v1.SchemeGroupVersion.WithKind("BlockChainFactory").Kind {
		// Not a service owned by a blockchainfactory.
		return nil
	}
	bcf, err = dc.factorLister.BlockChainFactorys(service.Namespace).Get(controllerRef.Name)
	if err != nil || bcf.Id != controllerRef.UID {
		glog.V(4).Infof("Cannot get blockchainfactory %q for service %q: %v", controllerRef.Name, service.Name, err)
		return nil
	}

	// // Now find the BlockChainFactory that owns that Assembly.
	// controllerRef = controller.GetControllerOf(bcf)
	// if controllerRef == nil {
	// 	return nil
	// }
	// return dc.resolveControllerRef(bcf.Account, controllerRef)
	return bcf
}

// resolveControllerRef returns the controller referenced by a ControllerRef,
// or nil if the ControllerRef could not be resolved to a matching controller
// of the corrrect Kind.
func (dc *BlockChainFactoryController) resolveControllerRef(account string, controllerRef *metav1.OwnerReference) *v1.BlockChainFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.
	if controllerRef.Kind != controllerKind.Kind {
		return nil
	}
	blockchainfactory, err := dc.factorLister.BlockChainFactorys(account).Get(controllerRef.Name)
	if err != nil {
		return nil
	}

	if blockchainfactory.Id != controllerRef.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return blockchainfactory
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (dc *BlockChainFactoryController) worker() {
	for dc.processNextWorkItem() {
	}
}

func (dc *BlockChainFactoryController) processNextWorkItem() bool {
	key, quit := dc.queue.Get()
	if quit {
		return false
	}
	defer dc.queue.Done(key)

	err := dc.syncHandler(key.(string))
	dc.handleErr(err, key)

	return true
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (dc *BlockChainFactoryController) assemblyWorker() {
	for dc.processNextWorkAssemblyItem() {
	}
}

func (dc *BlockChainFactoryController) processNextWorkAssemblyItem() bool {
	key, quit := dc.assemblyQueue.Get()
	if quit {
		return false
	}
	defer dc.assemblyQueue.Done(key)

	err := dc.syncAssemblyHandler(key.(string))
	if err == nil {
		dc.assemblyQueue.Forget(key)
		return true
	}
	utilruntime.HandleError(fmt.Errorf("Failed to sync assembly (%s) err: %v", key, err))
	dc.assemblyQueue.AddRateLimited(key)
	return true
}

func (dc *BlockChainFactoryController) handleErr(err error, key interface{}) {
	if err == nil {
		dc.queue.Forget(key)
		return
	}

	if dc.queue.NumRequeues(key) < maxRetries {
		glog.V(2).Infof("Error syncing blockchainfactory %v: %v", key, err)
		dc.queue.AddRateLimited(key)
		return
	}

	utilruntime.HandleError(err)
	glog.V(2).Infof("Dropping blockchainfactory %q out of the queue: %v", key, err)
	dc.queue.Forget(key)
}

// getAssemblysForBlockChainFactory uses ControllerRefManager to reconcile
// ControllerRef by adopting and orphaning.
// It returns the list of Assemblys that this BlockChainFactory should manage.
func (dc *BlockChainFactoryController) getAssemblysForBlockChainFactory(d *v1.BlockChainFactory) ([]*v1.Assembly, error) {
	// List all Assemblys to find those we own but that no longer match our
	// selector. They will be orphaned by ClaimAssemblys().
	result := make([]*v1.Assembly, 0)
	assemblyList, err := dc.assemblyLister.Assemblys(d.Namespace).List(labels.Everything())
	if err != nil {
		return nil, err
	}
	for _, assembly := range assemblyList {
		if assembly.ParentId() == d.Id {
			result = append(result, assembly)
		}
	}

	return result, nil
}

// syncBlockChainFactory will sync the blockchainfactory with the given key.
// This function is not meant to be invoked concurrently with the same key.
func (afc *BlockChainFactoryController) syncBlockChainFactory(key string) error {

	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing  %q (%v)", key, time.Since(startTime))
	}()

	account, name, err := cache.SplitMetaCacheKey(key)
	if err != nil {
		return err
	}
	af, err := afc.factorLister.BlockChainFactorys(account).Get(name)
	if errors.IsNotFound(err) {
		glog.V(4).Infof(" %v has been deleted", key)
		afc.expectations.DeleteExpectations(key)
		return nil
	}
	if err != nil {
		return err
	}

	rsNeedsSync := afc.expectations.SatisfiedExpectations(key)

	if !rsNeedsSync && af.DeletionTimestamp != nil {
		return nil
	}

	// list all assemblys to include the assemblys that don't match the af`s selector
	// anymore but has the stale controller ref.
	// TODO: Do the List and Filter in a single pass, or use an index.
	allAssemblys, err := afc.assemblyLister.Assemblys(af.Account).List(labels.Everything())
	if err != nil {
		return err
	}
	// Ignore inactive assemblys.
	var filteredAssemblys []*v1.Assembly
	for _, assembly := range allAssemblys {
		if controller.IsAssemblyActive(assembly) && assembly.ParentId() == af.Id {
			filteredAssemblys = append(filteredAssemblys, assembly)
		}
	}

	if len(filteredAssemblys) > 1 {
		if err := afc.manageCurrentReplicas(af, filteredAssemblys); err != nil {
			return err
		}
	}

	newStatus := calculateStatusFactory(af, filteredAssemblys)
	af.Status = newStatus
	if !reflect.DeepEqual(af.Status, newStatus) && newStatus != nil {
		// Always updates status as assemblys come up or die.
		if _, err := afc.client.CoreV1().BlockChainFactorys().UpdateStatus(af); err != nil {
			// Multiple things could lead to this update failing. Requeuing the replica set ensures
			// Returning an error causes a requeue without forcing a hotloop
			glog.Errorf("Failed to update blockchainfactory (%s) status [%s] err: %v", af.Name, af.Status.Phase, err)
			return err
		}
	} else {
		glog.Infof("No changes in blockchainfactory (%s) status [%v] ", af.Name, af.Status.Phase)
	}
	return nil
}

func (afc *BlockChainFactoryController) manageCurrentReplicas(af *v1.BlockChainFactory, filteredAssemblys []*v1.Assembly) error {
	hs, err := afc.client.Autoscalingv1().HorizontalScalers().GetByBlockChainFactory(af.Id)
	if !apierrors.IsNotFound(err) && hs != nil && hs.Status.CurrentReplicas != int32(len(filteredAssemblys)) {
		hs.Status.CurrentReplicas = int32(len(filteredAssemblys))
		if _, err := afc.client.Autoscalingv1().HorizontalScalers().UpdateStatus(hs); err != nil {
			return err
		}
	} else {
		glog.Infof("factory (%s) doesn't apply Horizontal scalling policy", af.Name)
	}

	if af.Replicas != len(filteredAssemblys) {
		// TODO: have to maintain ready/unready/failed  replicas
		af.Replicas = len(filteredAssemblys)
		if _, err := afc.client.CoreV1().BlockChainFactorys().Update(af); err != nil {
			return err
		}
	}
	return nil
}

func calculateStatusFactory(af *v1.BlockChainFactory, filteredAssemblys []*v1.Assembly) *v1.BlockChainFactoryStatus {
	newStatus := &v1.BlockChainFactoryStatus{}
	conditions := make([]v1.BlockChainFactoryCondition, 0)
	var errList []string
	var readyReplicasCount int
	for _, assembly := range filteredAssemblys {
		if assembly.IsAssemblyReady() {
			readyReplicasCount++
			// if assembly.IsAssemblyAvailable(af.Spec.MinReadySeconds, metav1.Now()) {
			// 	availableReplicasCount++
			// }
		} else {
			if failed, reasons := assembly.IsAssemblyFailed(); failed {
				errList = append(errList, fmt.Sprintf("Name: %s [%s]", assembly.Name, strings.Join(reasons, " ,")))
			}
		}
	}

	failureCond := af.Status.GetCondition(v1.BlockChainFactoryReplicaFailure)
	if len(errList) > 0 && failureCond == nil {
		var reason string
		if diff := len(filteredAssemblys) - int(af.Replicas); diff < 0 {
			reason = "FailedCreate"
		} else if diff > 0 {
			reason = "FailedDelete"
		}

		newStatus.SetCondition(v1.BlockChainFactoryReplicaFailure, v1.ConditionTrue, reason, strings.Join(errList, "; "))
	} else if failureCond != nil {
		newStatus.RemoveCondition(v1.BlockChainFactoryReplicaFailure)
	}

	af.Replicas = len(filteredAssemblys)
	// TODO We may use in future
	// newStatus.ReadyReplicas = int32(readyReplicasCount)
	// newStatus.AvailableReplicas = int32(availableReplicasCount)

	if readyReplicasCount == af.Replicas {
		newStatus.Phase = v1.BlockChainFactoryReady
		newStatus.Reason = v1.ReasonEveryChildAssemblyReady
		conditions = append(conditions, v1.BlockChainFactoryCondition{
			Type:   v1.BlockChainFactoryReplicaReady,
			Reason: v1.ReasonReplicasRunning,
			Status: v1.ConditionTrue,
		})
	} else {
		newStatus.Phase = af.Status.Phase
		newStatus.Reason = af.Status.Reason
		conditions = append(conditions, v1.BlockChainFactoryCondition{
			Type:   v1.BlockChainFactoryReplicaReady,
			Reason: v1.ReasonReplicasPending,
			Status: v1.ConditionTrue,
		})
	}

	newStatus.Conditions = conditions
	return newStatus
}

func (rsc *BlockChainFactoryController) claimAssemblys(af *v1.BlockChainFactory, selector labels.Selector, filteredAssemblys []*v1.Assembly) ([]*v1.Assembly, error) {
	// If any adoptions are attempted, we should first recheck for deletion with
	// an uncached quorum read sometime after listing Assemblys (see #42639).
	canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
		fresh, err := rsc.client.CoreV1().BlockChainFactorys().Get(af.Name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if fresh.Id != af.Id {
			return nil, fmt.Errorf("original %v/%v is gone: got uid %v, wanted %v", af.Namespace, af.Name, fresh.Id, af.Id)
		}
		return fresh, nil
	})
	cm := controller.NewAssemblyControllerRefManager(rsc.assemblyControl, af, selector, controllerKind, canAdoptFunc)
	return cm.ClaimAssemblys(filteredAssemblys)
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
func (dc *BlockChainFactoryController) syncAssembly(key string) error {
	startTime := time.Now()
	glog.V(4).Infof("Started syncing blockchainfactory %q (%v)", key, startTime)
	defer func() {
		glog.V(4).Infof("Finished syncing blockchainfactory %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaCacheKey(key)
	if err != nil {
		return err
	}
	assembly, err := dc.assemblyLister.Assemblys(namespace).Get(name)
	if errors.IsNotFound(err) {
		glog.V(2).Infof("BlockChainFactory %v has been deleted", key)
		return nil
	}
	if err != nil {
		return err
	}

	if !isNodeDown(assembly) {
		return nil
	}

	bcf := assembly.Spec.BlockChainFactory
	if bcf.Spec.Strategy == nil {
		//TODO: Set default strategys at api server
		// DeleteRecreate for containers
		// RollingUpdate for digital cloud
		switch {
		case bcf.IsMachine():
			bcf.Spec.Strategy = &v1.BlockChainFactoryStrategy{
				Type: v1.RollingUpdateBlockChainFactoryStrategyType,
			}
		case bcf.IsContainer():
			bcf.Spec.Strategy = &v1.BlockChainFactoryStrategy{
				Type: v1.RecreateBlockChainFactoryStrategyType,
			}
		}
	}
	// Deep-copy otherwise we are mutating our cache.
	// TODO: Deep-copy only when needed.
	d, err := util.AssemblyDeepCopy(assembly)
	if err != nil {
		return err
	}

	switch bcf.Spec.Strategy.Type {
	case v1.RecreateBlockChainFactoryStrategyType:
		return dc.rolloutRecreate(d)
	case v1.RollingUpdateBlockChainFactoryStrategyType:
		return dc.rolloutRolling(d)
	}
	return fmt.Errorf("unexpected blockchainfactory strategy type: %s", bcf.Spec.Strategy.Type)
}

func isNodeDown(assembly *v1.Assembly) bool {
	return assembly.Status.Phase == v1.AssemblyUnknown && assembly.Status.Reason == nodepkg.NodeUnreachableAssemblyReason
}
