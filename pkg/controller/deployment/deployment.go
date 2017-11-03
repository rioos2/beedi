// Copyright (c) 2017 RioCorp Inc.

package deployment

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 1.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
)

// DeploymentController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type DeploymentController struct {
	aranClient clientset.Interface
	// podControl controller.PodControlInterface

	// A ReplicaSet is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int
	// To allow injection of syncDeployment for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of AssemblyFactoryLister, populated by the shared informer passed to NewDeploymentController
	assemblyFactoryLister corelisters.AssemblyFactoryLister
	// rsListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyFactoryListerSynced cache.InformerSynced

	// A store of pods, populated by the shared informer passed to NewDeploymentController
	assemblyLister corelisters.AssemblyLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewDeploymentController configures a replica set controller with the specified event recorder
func NewDeploymentController(
	assemblyfactoryInformer coreinformers.AssemblyFactoryInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	aranClient clientset.Interface,
	burstReplicas int) *DeploymentController {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("deployment_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	acc := &DeploymentController{
		aranClient:    aranClient,
		burstReplicas: burstReplicas,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "deployment"),
	}

	assemblyfactoryInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    acc.enqueueAssemblyFactory,
		UpdateFunc: acc.updateAssemblyFactory,
		DeleteFunc: acc.enqueueAssemblyFactory,
	})

	acc.assemblyLister = assemblyInformer.Lister()
	acc.assemblyFactoryLister = assemblyfactoryInformer.Lister()

	acc.assemblyListerSynced = assemblyInformer.Informer().HasSynced
	acc.assemblyFactoryListerSynced = assemblyfactoryInformer.Informer().HasSynced

	acc.syncHandler = acc.syncDeployment
	return acc
}

// Run begins watching and syncing.
func (acc *DeploymentController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer acc.queue.ShutDown()

	glog.Infof("Starting deployment controller")

	defer glog.Infof("Shutting down  deployment controller")

	if !controller.WaitForCacheSync("assembly set", stopCh, acc.assemblyListerSynced, acc.assemblyFactoryListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(acc.worker, time.Second, stopCh)
	}

	<-stopCh
}

// resolveControllerRef returns the controller referenced by a ControllerRef,
// or nil if the ControllerRef could not be resolved to a matching controller
// of the corrrect Kind.
func (acc *DeploymentController) resolveControllerRef(namespace string, controllerRef *metav1.OwnerReference) *clientv1.AssemblyFactory {
	// We can't look up by UID, so look up by Name and then verify UID.
	// Don't even try to look up by Name if it's the wrong Kind.

	assemblyFactory, err := acc.assemblyFactoryLister.AssemblyFactorys(namespace).Get(controllerRef.Name)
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
func (acc *DeploymentController) updateAssemblyFactory(old, cur interface{}) {
	acc.enqueueAssemblyFactory(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (acc *DeploymentController) enqueueAssemblyFactory(obj interface{}) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if asm, ok := obj.(*clientv1.AssemblyFactory); ok {
		acc.queue.Add(asm.Id)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (acc *DeploymentController) enqueueAssemblyFactoryAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	acc.queue.AddAfter(key, after)*/

	if asm, ok := obj.(*clientv1.AssemblyFactory); ok {
		acc.queue.AddAfter(asm.Id, after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (acc *DeploymentController) worker() {
	for acc.processNextWorkItem() {
	}
}

func (acc *DeploymentController) processNextWorkItem() bool {
	key, quit := acc.queue.Get()
	if quit {
		return false
	}
	defer acc.queue.Done(key)

	err := acc.syncHandler(key.(string))
	if err == nil {
		acc.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	acc.queue.AddRateLimited(key)

	return true
}

func (acc *DeploymentController) makeAssemblyFromAssemblyFactory(assemblyFactory *clientv1.AssemblyFactory) *clientv1.Assembly {
	BlockOwnerDeletion := true
	//make([]clientv1.AssemblyVolume{})
	assembly := &clientv1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion:         "v1",
				BlockOwnerDeletion: &BlockOwnerDeletion,
				Kind:               "AssemblyFactory",
				Name:               assemblyFactory.Name,
				UID:                types.UID(assemblyFactory.Id),
			},
			},
			Annotations: map[string]string{"rioos.io/assembly": ""},
			Labels:      map[string]string{"group": "development", "key2": "value2"},
		},
		Name:     assemblyFactory.Name,
		ParentId: assemblyFactory.Id,
		Urls:     map[string]string{"console": ""},
		// IPs is removed so Add Endpoint Entry here.
		Volumes: []clientv1.AssemblyVolume{clientv1.AssemblyVolume{}},
		Status: &clientv1.AssemblyStatus{
			Conditions: []clientv1.AssemblyCondition{},
			Phase:      clientv1.AssemblyPending,
		},
	}
	return assembly
}

func (acc *DeploymentController) syncDeployment(key string) error {
	/*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}*/

	/*MEGAM*/
	/* when we get assemblies filter by namespace then using following lister*/
	//assemblyFactory, err := acc.assemblyFactoryLister.AssemblyFactorys(namespace).Get(name)
	assemblyFactory, err := acc.assemblyFactoryLister.Get(key)
	if err != nil {
		return err
	}

	if assemblyFactory.Status.Phase == clientv1.AssemblyFactoryInitializing {
		copy, err := api.Scheme.DeepCopy(assemblyFactory)
		if err != nil {
			return err
		}

		af := copy.(*clientv1.AssemblyFactory)

		assembly := acc.makeAssemblyFromAssemblyFactory(af)

		for i := 0; i < af.Replicas; i++ {
			assembly.Name = assembly.Name + strconv.Itoa(i)
			assembly.Tags = append(assembly.Tags, key)
			_, err := acc.aranClient.CoreV1().Assemblys().Create(assembly)
			if err != nil {
				return err
			}
		}

		af.Status.Phase = clientv1.AssemblyFactoryInitializied
		af, err = acc.aranClient.CoreV1().AssemblyFactorys().UpdateStatus(af)
		if err != nil {
			return err
		}

	}
	return nil
}
