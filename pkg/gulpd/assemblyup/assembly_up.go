// Copyright (c) 2018 Rio Advancement Inc.

package assemblyup

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/alerts"
	"gitlab.com/rioos/beedi/pkg/api"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	eventactions "gitlab.com/rioos/beedi/pkg/events/alerts"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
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

// AssemblyUpController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type AssemblyUpController struct {
	aranClient clientset.Interface
	// assemblyControl controller.AssemblyControlInterface

	// To allow injection of syncAssemblyCreate for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewAssemblyUpController
	assemblyLister corelisters.AssemblyLister

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	eventRecorder record.EventRecorder

	assemblyId string
	userEmail  string
}

// NewAssemblyUpController configures a replica set controller with the specified event recorder
func NewAssemblyUpController(
	assemblyfactoryInformer coreinformers.AssemblyFactoryInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	aranClient clientset.Interface,
	useremail string,
	assemblyid string) *AssemblyUpController {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	acc := &AssemblyUpController{
		aranClient:    aranClient,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assemblyup"),
		eventRecorder: eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "assembly-up"}),
		assemblyId:    assemblyid,
		userEmail:     useremail,
	}

	//acc.assemblyLister = assemblyfactoryInformer.Getter()

	return acc
}

// Run begins watching and syncing.
func (acc *AssemblyUpController) Run() {
	defer utilruntime.HandleCrash()

	glog.Infof("Starting Assembly state up controller")
	defer glog.Infof("Shutting down Assembly state up Controller")

	acc.worker(acc.assemblyId)

}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (acc *AssemblyUpController) worker(id string) {
	acc.processNextWorkItem(id)
}

func (acc *AssemblyUpController) processNextWorkItem(id string) {
	/*MEGAM*/
	err := acc.syncAssemblyUp(id)
	glog.V(4).Infof("%v", err)
}

func (acc *AssemblyUpController) syncAssemblyUp(key string) error {
	assemblyOrg, err := acc.aranClient.CoreV1().Assemblys().Get(key, metav1.GetOptions{})
	if err != nil {
		return err
	}

	copy, err := api.Scheme.DeepCopy(assemblyOrg)
	if err != nil {
		return err
	}
	assembly := copy.(*clientv1.Assembly)
	assembly.Status.Phase = clientv1.AssemblyRunning
	assembly.Status.Reason = "Assembly Running Successfully"

	assembly, err = acc.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
	if err != nil {
		return err
	}

	account, err := boot.aranClient.CoreV1().Accounts().Get(assembly.GetAccount(), metav1.GetOptions{})
	if err != nil {
		return err
	}
	email := account.Email
	username := fmt.Sprintf("%s %s", account.FirstName, account.LastName)

	var labels = map[string]string{
		constants.VERTNAME:   assembly.Name,
		constants.CATEGORY:   assembly.ProvisionerType(),
		constants.IMAGE_NAME: assembly.GetImageNameWithExtension(),
		constants.USERMAIL:   email,
		constants.USERNAME:   username,
	}
	acc.eventRecorder.Eventf(assembly, labels, clientv1.EventTypeNormal, "InstanceRunning", "SUCCESS: Running %s <name>", assembly.Id)

	event := alerts.NewAlertEvent(assembly.Id, assembly.Kind)
	event.Email = acc.userEmail
	event.Metadata = map[string]string{
		constants.INSTANCE_TYPE: assembly.ProvisionerType(),
		constants.IMAGE_NAME:    assembly.GetImageName(),
		constants.VERTNAME:      assembly.Name}
	if eventErr := event.EventNotify("", eventactions.RUNNING); eventErr == nil {
		fmt.Printf("\nEvent notify OK\n")
	}

	return nil
}
