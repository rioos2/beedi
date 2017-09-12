// Copyright (c) 2017 RioCorp Inc.

package assemblyupdate

import (
//	"fmt"
//	"strconv"
//	"time"

	"github.com/golang/glog"
//	clientv1 "k8s.io/api/core/v1"
//	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
//	"gitlab.com/rioos/beedi/pkg/api"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
//	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/rioos/typed/core/v1"
//	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
//	"gitlab.com/rioos/beedi/pkg/util/metrics"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for kubernetes 1.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
)

// AssemblyUpdateController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type AssemblyUpdateController struct {
	aranClient clientset.Interface
	// podControl controller.PodControlInterface

	// To allow injection of syncAssemblyCreate for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewAssemblyUpdateController
	assemblyLister corelisters.AssemblyLister

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewAssemblyUpdateController configures a replica set controller with the specified event recorder
func NewAssemblyUpdateController(assemblyfactoryInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface) *AssemblyUpdateController {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	acc := &AssemblyUpdateController{
		aranClient:    aranClient,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assemblyupdate"),
	}

	//acc.assemblyLister = assemblyfactoryInformer.Getter()

	return acc
}

// Run begins watching and syncing.
func (acc *AssemblyUpdateController) Run() {
	defer utilruntime.HandleCrash()

	glog.Infof("Starting Assembly state up controller")
	defer glog.Infof("Shutting down Assembly state up Controller")

	acc.worker()

}

// callback when RS is updated
/*func (acc *AssemblyUpdateController) updateAssemblyFactory(old, cur interface{}) {
	acc.enqueueAssemblyFactory(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (acc *AssemblyUpdateController) enqueueAssemblyFactory(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	acc.queue.Add(key)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (acc *AssemblyUpdateController) enqueueAssemblyFactoryAfter(obj interface{}, after time.Duration) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	acc.queue.AddAfter(key, after)
}*/

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (acc *AssemblyUpdateController) worker() {
	for acc.processNextWorkItem() {
	}
}

func (acc *AssemblyUpdateController) processNextWorkItem() bool {
	/*key, quit := acc.queue.Get()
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
*/
	return true
}
