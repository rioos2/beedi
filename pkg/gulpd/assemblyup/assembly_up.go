// Copyright (c) 2017 RioCorp Inc.

package assemblyup

import (
	"fmt"
	//	"strconv"
	//	"time"

	"github.com/golang/glog"
	clientv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/pkg/api"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	//	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/rioos/typed/core/v1"
	//	"k8s.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	//	"gitlab.com/rioos/beedi/pkg/util/metrics"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for kubernetes 1.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
)

// AssemblyUpController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type AssemblyUpController struct {
	aranClient clientset.Interface
	// podControl controller.PodControlInterface

	// To allow injection of syncAssemblyCreate for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewAssemblyUpController
	assemblyLister corelisters.AssemblyLister

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

// NewAssemblyUpController configures a replica set controller with the specified event recorder
func NewAssemblyUpController(assemblyfactoryInformer coreinformers.AssemblyFactoryInformer, assemblyInformer coreinformers.AssemblyInformer, aranClient clientset.Interface) *AssemblyUpController {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	acc := &AssemblyUpController{
		aranClient:   aranClient,
		expectations: controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:        workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assemblyup"),
	}

	//acc.assemblyLister = assemblyfactoryInformer.Getter()

	return acc
}

// Run begins watching and syncing.
func (acc *AssemblyUpController) Run(id string) {
	defer utilruntime.HandleCrash()

	glog.Infof("Starting Assembly state up controller")
	defer glog.Infof("Shutting down Assembly state up Controller")

	acc.worker(id)

}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (acc *AssemblyUpController) worker(id string) {
	acc.processNextWorkItem(id)
}

func (acc *AssemblyUpController) processNextWorkItem(id string) {
	/*MEGAM*/
	err := acc.syncAssemblyUp(id)
	fmt.Println(err)
}

func (acc *AssemblyUpController) syncAssemblyUp(key string) error {

	/*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}*/
	//namespace := ""
	//assembly, err := acc.assemblyLister.Assemblys(namespace).Get(key)
	fmt.Println("--------------------assembly up--------------------------")
	assembly, err := acc.aranClient.CoreV1().Assemblys().Get(key, metav1.GetOptions{})
	if err != nil {
		return err
	}

	copy, err := api.Scheme.DeepCopy(assembly)
	if err != nil {
		return err
	}
	af := copy.(*clientv1.Assembly)
	af.Status.Phase = clientv1.AssemblyUp

	af, err = acc.aranClient.CoreV1().Assemblys().UpdateStatus(af)
	if err != nil {
		return err
	}

	return nil
}
