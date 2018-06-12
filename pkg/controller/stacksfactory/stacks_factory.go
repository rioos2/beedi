/* Copyright (c) 2018 Rio Advancement Inc.*/

// Package stacksfactory contains all the logic for handling StacksFactorys.
// It implements a set of strategies (rolling, recreate, delete) during the deployment of an application.

package stacksfactory

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	blockchain "gitlab.com/rioos/beedi/pkg/blockchain/network/config"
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
	// maxRetries is the number of times a stacksfactory will be retried before it is dropped out of the queue.
	// With the current rate-limiter in use (5ms*2^(maxRetries-1)) the following numbers represent the times
	// a stacksfactory is going to be requeued:
	//
	// 5ms, 10ms, 20ms, 40ms, 80ms, 160ms, 320ms, 640ms, 1.3s, 2.6s, 5.1s, 10.2s, 20.4s, 41s, 82s
	maxRetries = 15
)

// controllerKind contains the schema.GroupVersionKind for this controller type.
var controllerKind = v1.SchemeGroupVersion.WithKind("StacksFactory")

// StacksFactoryController is responsible for synchronizing StacksFactory objects stored
// in the system with actual running replica sets and pods.
type StacksFactoryController struct {
	client        clientset.Interface
	eventRecorder record.EventRecorder

	// To allow injection of syncStacksFactory for testing.
	syncHandler func(afKey string) error

	// To allow injection of syncAssembly for testing.
	syncAssemblyHandler func(aKey string) error
	// used for unit testing

	// factorLister can list/get stacksfactorys from the shared informer's store
	factorLister corelisters.StacksFactoryLister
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

	// factorListerSynced returns true if the StacksFactory store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	factorListerSynced cache.InformerSynced
	// assemblyListerSynced returns true if the Assembly store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced
	// serviceListerSynced returns true if the Service store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	serviceListerSynced cache.InformerSynced

	listerSyncMap cache.InformerSyncedMap

	// StacksFactorys that need to be synced
	queue workqueue.RateLimitingInterface
	// Assemblys that need to be synced
	assemblyQueue workqueue.RateLimitingInterface

	generatorClient blockchain.GeneratorClient
}

// NewStacksFactoryController creates a new StacksFactoryController.
func NewStacksFactoryController(
	factoryInformer coreinformers.StacksFactoryInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	serviceInformer coreinformers.ServiceInformer,
	client clientset.Interface,
	generatorClient blockchain.GeneratorClient) *StacksFactoryController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(client.Core().RESTClient()).Events("")})

	if client != nil && client.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("stacksfactory_controller", client.Core().RESTClient().GetRateLimiter())
	}
	dc := &StacksFactoryController{
		client:          client,
		generatorClient: generatorClient,
		expectations:    controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		eventRecorder:   eventBroadcaster.NewRecorder(api.Scheme, v1.EventSource{Component: "stacksfactory-controller"}),
		queue:           workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "stacksfactory-controller"),
		assemblyQueue:   workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "stacksfactory-controller-assemblyy"),
	}

	factoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    dc.addStacksFactory,
		UpdateFunc: dc.updateStacksFactory,
		// This will enter the sync loop and no-op, because the stacksfactory has been deleted from the store.
		DeleteFunc: dc.deleteStacksFactory,
	})

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    dc.addAssembly,
		UpdateFunc: dc.updateAssembly,
		DeleteFunc: dc.deleteAssembly,
	})

	dc.syncHandler = dc.syncStacksFactory
	dc.syncAssemblyHandler = dc.syncAssembly

	dc.factorLister = factoryInformer.Lister()
	dc.assemblyLister = assemblyInformer.Lister()
	dc.serviceLister = serviceInformer.Lister()
	dc.listerSyncMap = map[string]cache.InformerSynced{
		"stacks-factory": factoryInformer.Informer().HasSynced,
		"assembly":       assemblyInformer.Informer().HasSynced,
		"service":        serviceInformer.Informer().HasSynced,
	}

	return dc
}

// Run begins watching and syncing.
func (dc *StacksFactoryController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer dc.queue.ShutDown()

	glog.Infof("Starting stacksfactory controller")
	defer glog.Infof("Shutting down stacksfactory controller")

	if !controller.WaitForCacheSyncMap("stacksfactory", stopCh, dc.listerSyncMap) {
		return
	}

	glog.Infof("Starting stacksfactory controller workers [%d] ", workers)
	for i := 0; i < workers; i++ {
		go wait.Until(dc.worker, time.Second, stopCh)
		go wait.Until(dc.assemblyWorker, time.Second, stopCh)
	}

	glog.Infof("Starting stacksfactory controller works [%d] OK", workers)
	<-stopCh
}

func (dc *StacksFactoryController) addStacksFactory(obj interface{}) {
	d, ok := obj.(*v1.StacksFactory)
	if !ok {
		return
	}
	glog.V(4).Infof("Adding stacksfactory %s", d.Name)
	dc.enqueueStacksFactory(d)
}

func (as *StacksFactoryController) enqueueStacksFactory(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}
	as.queue.Add(key)
}

func (dc *StacksFactoryController) enqueueRateLimited(stacksfactory *v1.StacksFactory) {
	key, err := controller.AccountKeyFunc(stacksfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", stacksfactory, err))
		return
	}

	dc.queue.AddRateLimited(key)
}

func (as *StacksFactoryController) enqueueAssembly(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}
	as.assemblyQueue.Add(key)
}

// enqueueAfter will enqueue a stacksfactory after the provided amount of time.
func (dc *StacksFactoryController) enqueueAfter(stacksfactory *v1.StacksFactory, after time.Duration) {
	key, err := controller.AccountKeyFunc(stacksfactory)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %#v: %v", stacksfactory, err))
		return
	}

	dc.queue.AddAfter(key, after)
}

func (dc *StacksFactoryController) updateStacksFactory(old, cur interface{}) {
	oldD := old.(*v1.StacksFactory)
	curD := cur.(*v1.StacksFactory)
	glog.V(4).Infof("Updating stacksfactory %s", oldD.Name)
	dc.enqueueStacksFactory(curD)
}

func (dc *StacksFactoryController) deleteStacksFactory(obj interface{}) {
	d, ok := obj.(*v1.StacksFactory)
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Couldn't get object from tombstone %#v", obj))
			return
		}
		d, ok = tombstone.Obj.(*v1.StacksFactory)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("Tombstone contained object that is not a StacksFactory %#v", obj))
			return
		}
	}
	glog.V(4).Infof("Deleting stacksfactory %s", d.Name)
	dc.enqueueStacksFactory(d)
}

// addAssembly enqueues the stacksfactory that manages a Assembly when the Assembly is created.
func (dc *StacksFactoryController) addAssembly(obj interface{}) {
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
		dc.enqueueStacksFactory(d)
		dc.enqueueAssembly(assembly)
		return
	}
	// Otherwise, it's an orphan. Get a list of all matching StacksFactorys and sync
	// them to see if anyone wants to adopt it.
	ds := dc.getStacksFactorysForAssembly(assembly)
	if len(ds) == 0 {
		return
	}
	glog.V(4).Infof("Orphan Assembly %s added.", assembly.Name)
	for _, d := range ds {
		dc.enqueueStacksFactory(d)
	}
}

// getStacksFactorysForAssembly returns a list of StacksFactorys that potentially
// match a Assembly.
func (dc *StacksFactoryController) getStacksFactorysForAssembly(assembly *v1.Assembly) []*v1.StacksFactory {
	res := []*v1.StacksFactory{}
	stacksfactorys, err := dc.factorLister.List(labels.Everything())
	if err != nil || stacksfactorys == nil {
		return res
	}
	for _, factory := range stacksfactorys {
		if assembly.ParentId() == factory.Id {
			res = append(res, factory)
		}
	}

	return res
}

// updateAssembly figures out what stacksfactory(s) manage a Assembly when the Assembly
// is updated and wake them up. If the anything of the Assemblys have changed, we need to
// awaken both the old and new stacksfactorys. old and cur must be *v1.Assembly
// types.
func (dc *StacksFactoryController) updateAssembly(old, cur interface{}) {
	curRS := cur.(*v1.Assembly)
	oldRS := old.(*v1.Assembly)

	curControllerRef := controller.GetOwnerOf(curRS)
	controllerRefChanged := !reflect.DeepEqual(curRS.Status, oldRS.Status)
	if controllerRefChanged && curControllerRef != nil {
		// The ControllerRef was changed. Sync the old controller, if any.
		if d := dc.resolveControllerRef(oldRS.Account, curControllerRef); d != nil {
			dc.enqueueStacksFactory(d)
		}
	}
}

// deleteAssembly enqueues the stacksfactory that manages a Assembly when
// the Assembly is deleted. obj could be an *v1.Assembly, or
// a DeletionFinalStateUnknown marker item.
func (dc *StacksFactoryController) deleteAssembly(obj interface{}) {
	assembly, ok := obj.(*v1.Assembly)

	// When a delete is dropped, the relist will notice a pod in the store not
	// in the list, leading to the insertion of a tombstone object which contains
	// the deleted key/value. Note that this value might be stale. If the Assembly
	// changed labels the new stacksfactory will not be woken up till the periodic resync.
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
	dc.enqueueStacksFactory(d)
}

// getStacksFactoryForService returns the stacksfactory managing the given Pod.
func (dc *StacksFactoryController) getStacksFactoryForService(service *v1.Service) *v1.StacksFactory {
	// Find the owning replica set
	var af *v1.StacksFactory
	var err error
	controllerRef := controller.GetControllerOf(service)
	if controllerRef == nil {
		// No controller owns this Pod.
		return nil
	}
	if controllerRef.Kind != v1.SchemeGroupVersion.WithKind("StacksFactory").Kind {
		// Not a service owned by a stacksfactory.
		return nil
	}
	af, err = dc.factorLister.StacksFactorys(service.Namespace).Get(controllerRef.Name)
	if err != nil || af.Id != controllerRef.UID {
		glog.V(4).Infof("Cannot get stacksfactory %q for service %q: %v", controllerRef.Name, service.Name, err)
		return nil
	}

	// // Now find the StacksFactory that owns that Assembly.
	// controllerRef = controller.GetControllerOf(af)
	// if controllerRef == nil {
	// 	return nil
	// }
	// return dc.resolveControllerRef(af.Account, controllerRef)
	return af
}

// resolveControllerRef returns the controller referenced by a ControllerRef,
// or nil if the ControllerRef could not be resolved to a matching controller
// of the corrrect Kind.
func (dc *StacksFactoryController) resolveControllerRef(account string, controllerRef *metav1.OwnerReference) *v1.StacksFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.
	if controllerRef.Kind != controllerKind.Kind {
		return nil
	}
	stacksfactory, err := dc.factorLister.StacksFactorys(account).Get(controllerRef.Name)
	if err != nil {
		return nil
	}

	if stacksfactory.Id != controllerRef.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return stacksfactory
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (dc *StacksFactoryController) worker() {
	for dc.processNextWorkItem() {
	}
}

func (dc *StacksFactoryController) processNextWorkItem() bool {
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
func (dc *StacksFactoryController) assemblyWorker() {
	for dc.processNextWorkAssemblyItem() {
	}
}

func (dc *StacksFactoryController) processNextWorkAssemblyItem() bool {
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

func (dc *StacksFactoryController) handleErr(err error, key interface{}) {
	if err == nil {
		dc.queue.Forget(key)
		return
	}

	if dc.queue.NumRequeues(key) < maxRetries {
		glog.V(2).Infof("Error syncing stacksfactory %v: %v", key, err)
		dc.queue.AddRateLimited(key)
		return
	}

	utilruntime.HandleError(err)
	glog.V(2).Infof("Dropping stacksfactory %q out of the queue: %v", key, err)
	dc.queue.Forget(key)
}

// getAssemblysForStacksFactory uses ControllerRefManager to reconcile
// ControllerRef by adopting and orphaning.
// It returns the list of Assemblys that this StacksFactory should manage.
func (dc *StacksFactoryController) getAssemblysForStacksFactory(d *v1.StacksFactory) ([]*v1.Assembly, error) {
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

// syncStacksFactory will sync the stacksfactory with the given key.
// This function is not meant to be invoked concurrently with the same key.
func (afc *StacksFactoryController) syncStacksFactory(key string) error {

	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing  %q (%v)", key, time.Since(startTime))
	}()

	account, name, err := cache.SplitMetaCacheKey(key)
	if err != nil {
		return err
	}
	af, err := afc.factorLister.StacksFactorys(account).Get(name)
	if errors.IsNotFound(err) {
		glog.V(4).Infof(" %v has been deleted", key)
		afc.expectations.DeleteExpectations(key)
		return nil
	}
	if err != nil {
		return err
	}

	if af.DeletedAt != "" {
		return nil
	}
	if !af.Status.IsConditionTrue(v1.StacksConfigurationReady) {
		out, err := afc.generatorClient.ConfigGenerate(af, false, true)
		if err != nil {
			return err
		}
		glog.Infof("Blockchain secret (%s) generated successfully", out)
	}

	// list all assemblys to include the assemblys that don't match the bf`s selector
	// anymore but has the stale controller ref.
	// TODO: Do the List and Filter in a single pass, or use an index.
	allAssemblys, err := afc.assemblyLister.Assemblys(af.Account).List(labels.Everything())
	if err != nil {
		return err
	}

	// Ignore inactive assemblys.
	var filteredAssemblys []*v1.Assembly
	for _, assembly := range allAssemblys {
		if assembly.OwnerID(apihelpers.GetKind(v1.StacksFactory{})) == af.Id {
			filteredAssemblys = append(filteredAssemblys, assembly)
		}
	}

	newStatus := calculateStatusFactory(af, filteredAssemblys)
	af.Status = newStatus
	if !reflect.DeepEqual(af.Status, newStatus) && newStatus != nil {
		// Always updates status as assemblys come up or die.
		if _, err := afc.client.CoreV1().StacksFactorys().UpdateStatus(af); err != nil {
			// Multiple things could lead to this update failing. Requeuing the replica set ensures
			// Returning an error causes a requeue without forcing a hotloop
			glog.Errorf("Failed to update stacksfactory (%s) status [%s] err: %v", af.Name, af.Status.Phase, err)
			return err
		}
	} else {
		glog.Infof("No changes in stacksfactory (%s) status [%v] ", af.Name, af.Status.Phase)
	}
	return nil
}

func (afc *StacksFactoryController) manageCurrentReplicas(af *v1.StacksFactory, filteredAssemblys []*v1.Assembly) error {
	hs, err := afc.client.Autoscalingv1().HorizontalScalers().GetByStacksFactory(af.Id)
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
		if _, err := afc.client.CoreV1().StacksFactorys().Update(af); err != nil {
			return err
		}
	}
	return nil
}

func calculateStatusFactory(af *v1.StacksFactory, filteredAssemblys []*v1.Assembly) *v1.StacksFactoryStatus {
	newStatus := &v1.StacksFactoryStatus{}
	conditions := make([]v1.StacksFactoryCondition, 0)
	var errList []string
	var readyReplicasCount int
	for _, assembly := range filteredAssemblys {
		if assembly.IsAssemblyReady() {
			readyReplicasCount++
			// if assembly.IsAssemblyAvailable(bf.Spec.MinReadySeconds, metav1.Now()) {
			// 	availableReplicasCount++
			// }
		} else {
			if failed, reasons := assembly.IsAssemblyFailed(); failed {
				errList = append(errList, fmt.Sprintf("Name: %s [%s]", assembly.Name, strings.Join(reasons, " ,")))
			}
		}
	}

	failureCond := af.Status.GetCondition(v1.StacksFactoryReplicaFailure)
	if len(errList) > 0 && failureCond == nil {
		var reason string
		if diff := len(filteredAssemblys) - int(af.Replicas); diff < 0 {
			reason = "FailedCreate"
		} else if diff > 0 {
			reason = "FailedDelete"
		}

		newStatus.SetCondition(v1.StacksFactoryReplicaFailure, v1.ConditionTrue, reason, strings.Join(errList, "; "))
	} else if failureCond != nil {
		newStatus.RemoveCondition(v1.StacksFactoryReplicaFailure)
	}

	af.Replicas = len(filteredAssemblys)
	// TODO We may use in future
	// newStatus.ReadyReplicas = int32(readyReplicasCount)
	// newStatus.AvailableReplicas = int32(availableReplicasCount)

	if readyReplicasCount == af.Replicas {
		newStatus.Phase = v1.StacksFactoryReady
		newStatus.Reason = v1.ReasonEveryChildAssemblyReady
		conditions = append(conditions, v1.StacksFactoryCondition{
			Type:   v1.StacksFactoryReplicaReady,
			Reason: v1.ReasonReplicasRunning,
			Status: v1.ConditionTrue,
		})
	} else {
		newStatus.Phase = af.Status.Phase
		newStatus.Reason = af.Status.Reason
		conditions = append(conditions, v1.StacksFactoryCondition{
			Type:   v1.StacksFactoryReplicaReady,
			Reason: v1.ReasonReplicasPending,
			Status: v1.ConditionTrue,
		})
	}

	newStatus.Conditions = conditions
	return newStatus
}

func (rsc *StacksFactoryController) claimAssemblys(af *v1.StacksFactory, selector labels.Selector, filteredAssemblys []*v1.Assembly) ([]*v1.Assembly, error) {
	// If any adoptions are attempted, we should first recheck for deletion with
	// an uncached quorum read sometime after listing Assemblys (see #42639).
	canAdoptFunc := controller.RecheckDeletionTimestamp(func() (metav1.Object, error) {
		fresh, err := rsc.client.CoreV1().StacksFactorys().Get(af.Name, metav1.GetOptions{})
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
func (dc *StacksFactoryController) syncAssembly(key string) error {
	startTime := time.Now()
	glog.V(4).Infof("Started syncing stacksfactory %q (%v)", key, startTime)
	defer func() {
		glog.V(4).Infof("Finished syncing stacksfactory %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaCacheKey(key)
	if err != nil {
		return err
	}
	assembly, err := dc.assemblyLister.Assemblys(namespace).Get(name)
	if errors.IsNotFound(err) {
		glog.V(2).Infof("StacksFactory %v has been deleted", key)
		return nil
	}
	if err != nil {
		return err
	}

	if !isNodeDown(assembly) {
		return nil
	}

	af := assembly.Spec.AssemblyFactory
	if af.Spec.Strategy == nil {
		//TODO: Set default strategys at api server
		// DeleteRecreate for containers
		// RollingUpdate for digital cloud
		switch {
		case af.IsMachine():
			af.Spec.Strategy = &v1.AssemblyFactoryStrategy{
				Type: v1.RollingUpdateAssemblyFactoryStrategyType,
			}
		case af.IsContainer():
			af.Spec.Strategy = &v1.AssemblyFactoryStrategy{
				Type: v1.RecreateAssemblyFactoryStrategyType,
			}
		}
	}
	// Deep-copy otherwise we are mutating our cache.
	// TODO: Deep-copy only when needed.
	d, err := util.AssemblyDeepCopy(assembly)
	if err != nil {
		return err
	}

	switch af.Spec.Strategy.Type {
	case v1.RecreateAssemblyFactoryStrategyType:
		return dc.rolloutRecreate(d)
	case v1.RollingUpdateAssemblyFactoryStrategyType:
		return dc.rolloutRolling(d)
	}
	return fmt.Errorf("unexpected stacksfactory strategy type: %s", af.Spec.Strategy.Type)
}

func isNodeDown(assembly *v1.Assembly) bool {
	return assembly.Status.Phase == v1.AssemblyUnknown && assembly.Status.Reason == nodepkg.NodeUnreachableAssemblyReason
}
