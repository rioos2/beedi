// Copyright (c) 2017 RioCorp Inc.

package assemblyfactory

import (
	"fmt"
	// "reflect"
	// "sort"
	// "sync"
	"time"

	"github.com/golang/glog"
	// "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	// extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/pkg/api"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	// podutil "gitlab.com/rioos/beedi/pkg/api/v1/pod"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	// extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/extensions/v1beta1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	// extensionslisters "gitlab.com/rioos/beedi/pkg/client/listers/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 1.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
)

// AssemblyFactoryController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type AssemblyFactoryController struct {
	aranClient clientset.Interface
	// podControl controller.PodControlInterface

	// A ReplicaSet is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int
	// To allow injection of syncAssemblyFactory for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of AssemblyFactoryLister, populated by the shared informer passed to NewAssemblyFactoryController
	assemblyFactoryLister corelisters.AssemblyFactoryLister
	// rsListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyFactoryListerSynced cache.InformerSynced

	// A store of pods, populated by the shared informer passed to NewAssemblyFactoryController
	assemblyLister corelisters.AssemblyLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewAssemblyFactoryController configures a replica set controller with the specified event recorder
func NewAssemblyFactoryController(assemblyfactoryInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface, burstReplicas int) *AssemblyFactoryController {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("assemblyfactory_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	rsc := &AssemblyFactoryController{
		aranClient:    aranClient,
		burstReplicas: burstReplicas,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assemblyfactory"),
	}

	assemblyfactoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    rsc.enqueueAssemblyFactory,
		UpdateFunc: rsc.updateAssemblyFactory,
		DeleteFunc: rsc.enqueueAssemblyFactory,
	})

	rsc.assemblyLister = assemblyInformer.Lister()
	rsc.assemblyFactoryLister = assemblyfactoryInformer.Lister()

	rsc.assemblyFactoryListerSynced = assemblyfactoryInformer.Informer().HasSynced
	rsc.assemblyListerSynced = assemblyInformer.Informer().HasSynced

	rsc.syncHandler = rsc.syncAssemblyFactory
	return rsc
}

// Run begins watching and syncing.
func (rsc *AssemblyFactoryController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer rsc.queue.ShutDown()

	glog.Infof("Starting assembly factory controller")
	defer glog.Infof("Shutting down assembly factory Controller")

	if !controller.WaitForCacheSync("assemblyfactory", stopCh, rsc.assemblyListerSynced, rsc.assemblyFactoryListerSynced) {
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
func (rsc *AssemblyFactoryController) resolveControllerRef(namespace string, controllerRef *metav1.OwnerReference) *clientv1.AssemblyFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.

	assemblyFactory, err := rsc.assemblyFactoryLister.AssemblyFactorys(namespace).Get(controllerRef.Name)
	if err != nil {
		return nil
	}
	if assemblyFactory.UID != controllerRef.UID {
		// The controller we found with this Name is not the same one that the
		// ControllerRef points to.
		return nil
	}
	return assemblyFactory
}

// callback when RS is updated
func (rsc *AssemblyFactoryController) updateAssemblyFactory(old, cur interface{}) {
	rsc.enqueueAssemblyFactory(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (rsc *AssemblyFactoryController) enqueueAssemblyFactory(obj interface{}) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if asm, ok := obj.(*clientv1.AssemblyFactory); ok {
		rsc.queue.Add(asm.Id)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (rsc *AssemblyFactoryController) enqueueAssemblyFactoryAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if asm, ok := obj.(*clientv1.AssemblyFactory); ok {
		rsc.queue.AddAfter(asm.Id, after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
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

	err := rsc.syncHandler(key.(string)) // namespace/name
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
func (rsc *AssemblyFactoryController) syncAssemblyFactory(key string) error {
	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing Assembly Factory %q (%v)", key, time.Now().Sub(startTime))
	}()

	/*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}*/

	/*MEGAM*/
	/* when we get assemblies filter by namespace then using following lister*/
	//assemblyFactory, err := rsc.assemblyFactoryLister.AssemblyFactorys(namespace).Get(name)
	assemblyFactory, err := rsc.assemblyFactoryLister.Get(key)
	if err != nil {
		return err
	}

	if assemblyFactory.Status.Phase == clientv1.AssemblyFactoryPending {
		copy, err := api.Scheme.DeepCopy(assemblyFactory)
		if err != nil {
			return err
		}
		af := copy.(*clientv1.AssemblyFactory)
		af.Status.Phase = clientv1.AssemblyFactoryInitializing
		af, err = rsc.aranClient.CoreV1().AssemblyFactorys().UpdateStatus(af)
		if err != nil {
			return err
		}
	}
	return nil
}
