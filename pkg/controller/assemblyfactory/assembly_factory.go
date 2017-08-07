package assemblyfactory

import (
	"fmt"
	// "reflect"
	// "sort"
	// "sync"
	"time"

	"github.com/golang/glog"
	// "k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	// "k8s.io/api/extensions/v1beta1"
	// extensions "k8s.io/api/extensions/v1beta1"
	// "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/pkg/api"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	// podutil "gitlab.com/rioos/beedi/pkg/api/v1/pod"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/extensions/v1beta1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	// extensionslisters "gitlab.com/rioos/beedi/pkg/client/listers/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for kubernetes 1.0.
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
func NewAssemblyFactoryController(dInformer extensionsinformers.DeploymentInformer, assemblyfactoryInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface, burstReplicas int) *AssemblyFactoryController {
	fmt.Println("runrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrun00000000000000")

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
	dInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    rsc.enqueueAssemblyFactory,
		UpdateFunc: rsc.updateAssemblyFactory,
		// This will enter the sync loop and no-op, because the deployment has been deleted from the store.
		DeleteFunc: rsc.enqueueAssemblyFactory,
	})
	assemblyfactoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    rsc.enqueueAssemblyFactory,
		UpdateFunc: rsc.updateAssemblyFactory,
		DeleteFunc: rsc.enqueueAssemblyFactory,
	})
	rsc.assemblyFactoryLister = assemblyfactoryInformer.Lister()
	rsc.assemblyFactoryListerSynced = assemblyfactoryInformer.Informer().HasSynced
	rsc.syncHandler = rsc.syncAssemblyFactory
	fmt.Println("runrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrun11111111")

	return rsc
}

// Run begins watching and syncing.
func (rsc *AssemblyFactoryController) Run(workers int, stopCh <-chan struct{}) {
	fmt.Println("runrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrunrun")
	defer utilruntime.HandleCrash()
	defer rsc.queue.ShutDown()

	glog.Infof("Starting replica set controller")
	defer glog.Infof("Shutting down replica set Controller")

	if !controller.WaitForCacheSync("replica set", stopCh, rsc.assemblyListerSynced, rsc.assemblyFactoryListerSynced) {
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
	fmt.Println("****************************************")
	fmt.Println("****************************************")
	fmt.Println("****************************************")
	fmt.Println("****************************************")
	fmt.Println("****************************************")
	fmt.Println("****************************************")

	rsc.syncAssemblyFactory("string/add")

	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	rsc.queue.Add(key)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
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
		glog.V(4).Infof("Finished syncing replica set %q (%v)", key, time.Now().Sub(startTime))
	}()

	fmt.Println("*****************************************%#v", key)

	// namespace, name, err := cache.SplitMetaNamespaceKey(key)
	// if err != nil {
	// 	return err
	// }
	// assemblyFactory, err := rsc.assemblyFactoryLister.AssemblyFactorys(namespace).Get(name)
	// if err != nil {
	// 	return err
	// }

	assemblyFactory := &clientv1.AssemblyFactory{
		Status: clientv1.AssemblyFactoryStatus{
			Phase: "Pending",
		},
	}

	if assemblyFactory.Status.Phase == clientv1.AssemblyFactoryPending {
		assemblyFactory.Status.Phase = clientv1.AssemblyFactoryInitializing
		fmt.Println("*******************assembly updated status**********************%#v", assemblyFactory)

		copy, err := api.Scheme.DeepCopy(assemblyFactory)
		if err != nil {
			return err
		}
		fmt.Println("*******************copy**********************%#v", copy)

		af := copy.(*clientv1.AssemblyFactory)
		fmt.Println("*******************af1**********************%#v", af)

		af, err = rsc.aranClient.CoreV1().AssemblyFactorys().UpdateStatus(af)
		fmt.Println("*******************af2**********************%#v", af)

		if err != nil {
			return err
		}
	}
	return nil
}
