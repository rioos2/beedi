// Copyright (c) 2017 RioCorp Inc.

package assembly

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

const (
	BurstReplicas       = 500
	statusUpdateRetries = 1
)

type AssemblyController struct {
	aranClient           clientset.Interface
	burstReplicas        int
	syncHandler          func(afKey string) error
	eventRecorder        record.EventRecorder
	assemblyLister       corelisters.AssemblyLister
	assemblyListerSynced cache.InformerSynced
	queue                workqueue.RateLimitingInterface
}

func NewAssemblyController(
	assemblyInformer coreinformers.AssemblyInformer,
	aranClient clientset.Interface,
	burstReplicas int,
) *AssemblyController {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	as := &AssemblyController{
		aranClient:    aranClient,
		burstReplicas: burstReplicas,
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assembly"),
	}

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    as.enqueueAssembly,
		UpdateFunc: as.updateAssembly,
		DeleteFunc: as.enqueueAssembly,
	})
	as.assemblyLister = assemblyInformer.Lister()
	as.assemblyListerSynced = assemblyInformer.Informer().HasSynced
	as.syncHandler = as.syncAssembly
	return as
}

// Run begins watching and syncing.
func (as *AssemblyController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer as.queue.ShutDown()

	glog.Infof("Starting replica set controller")
	defer glog.Infof("Shutting down replica set Controller")

	if !controller.WaitForCacheSync("assembly", stopCh, as.assemblyListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(as.worker, time.Second, stopCh)
	}

	<-stopCh
}

func (as *AssemblyController) updateAssembly(old, cur interface{}) {
	as.enqueueAssembly(cur)
}

func (as *AssemblyController) enqueueAssembly(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	as.queue.Add(key)
}

func (as *AssemblyController) worker() {
	for as.processNextWorkItem() {
	}
}

func (as *AssemblyController) processNextWorkItem() bool {
	key, quit := as.queue.Get()
	if quit {
		return false
	}
	defer as.queue.Done(key)

	err := as.syncHandler(key.(string))
	if err == nil {
		as.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	as.queue.AddRateLimited(key)

	return true
}

func (as *AssemblyController) syncAssembly(key string) error {
	startTime := time.Now()

	defer func() {
		glog.V(4).Infof("Finished syncing replica set %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}
	assembly, err := as.assemblyLister.Assemblys(namespace).Get(name)
	if err != nil {
		return err
	}

	if assembly.DeletionTimestamp != nil {
		return as.syncStatusDeletion(assembly)
	}

	return as.manageAssembly(assembly)
}

// manageAssembly checks and updates phase lifecycle for the given assembly.
func (as *AssemblyController) manageAssembly(assembly *corev1.Assembly) error {
	job := &jobv1.Job{}
	glog.V(4).Infof("Finished syncing replica set %v ", assembly)
	var action jobv1.ActionType
	switch assembly.Status.Phase {
	case corev1.AssemblyStop:
		action = jobv1.ActionStop
	case corev1.AssemblyStart:
		action = jobv1.ActionStart
	case corev1.AssemblyReboot:
		action = jobv1.ActionRestart
	case corev1.AssemblyForceStop:
		action = jobv1.ActionForceStop
	default:
		return as.sync(assembly)
	}

	_, erro := as.aranClient.JobV1().Jobs().Create(as.newAssemblyJob(assembly, action))
	if erro != nil {
		glog.V(1).Infof("Failed to update service stauts update : %v/%v", job.Name, job.Status.Phase)
		return erro
	}
	return nil
}

func (as *AssemblyController) sync(assembly *corev1.Assembly) error {
	needToDeploy, needToschedule := as.SatisfiedExpectations(assembly.Status)

	if needToDeploy && assembly.DeletionTimestamp == nil {

		if err := as.redeploy(assembly); err != nil {
			glog.V(4).Infof("failed to handle sync assembly %s", assembly.Name)
		}
	}

	if needToschedule && assembly.DeletionTimestamp == nil {
		if err := as.reschedule(assembly); err != nil {
			glog.V(4).Infof("failed to handle sync assembly %s", assembly.Name)
		}
	}

	return nil
}

func (as *AssemblyController) syncStatusDeletion(assembly *corev1.Assembly) error {
	_, erro := as.aranClient.JobV1().Jobs().Create(as.newAssemblyJob(assembly, jobv1.ActionDelete))
	if erro != nil {
		glog.V(1).Infof("Failed to create job for : %v/%v", assembly.Name, assembly.Status.Phase)
	}
	return erro
}

func (as *AssemblyController) SatisfiedExpectations(status *corev1.AssemblyStatus) (redeploy bool, reschedule bool) {
	for _, cond := range status.Conditions {
		switch {
		case (cond.ConditionType == corev1.AssemblyNetworkReady &&
			cond.Status == corev1.ConditionFalse &&
			cond.Reason == corev1.NetworkFull):
			redeploy = false
			reschedule = true
			return
		case (cond.ConditionType == corev1.AssemblyStorageReady &&
			cond.Status == corev1.ConditionFalse && cond.Reason == corev1.CloningFailed):
			redeploy = true
			reschedule = false
			return
		case (cond.ConditionType == corev1.AssemblyStorageReady &&
			cond.Status == corev1.ConditionFalse &&
			cond.Reason == corev1.StorageUnavailable):
			reschedule = true
			return
		}
	}

	if status.Phase == corev1.AssemblyFailed {
		glog.V(1).Infof("unknown error phase condition : %v/%v", status.Phase)
		redeploy = true
		return
	}

	return
}

func (as *AssemblyController) redeploy(assembly *corev1.Assembly) error {
	_, erro := as.aranClient.JobV1().Jobs().Create(as.newAssemblyJob(assembly, jobv1.ActionDeploy))
	return erro
}

func (as *AssemblyController) reschedule(assembly *corev1.Assembly) error {
	assembly.Status.Phase = corev1.AssemblyPending
	assembly.Status.Reason = corev1.FailureReschedule
	_, err := as.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}

func (as *AssemblyController) newAssemblyJob(assembly *corev1.Assembly, action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Jobs",
			APIVersion: "v1",
		},
		ObjectMeta: assembly.NewObject(),
		Spec: &jobv1.Spec{
			Selector: map[string]string{"assembly_name": assembly.Name},
			Group:    jobv1.AssemblyJob,
			Action:   action,
			NodeID:   assembly.NodeName(),
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: "new job process initialzing",
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}
