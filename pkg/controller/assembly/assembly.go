// Copyright (c) 2017 RioCorp Inc.

package assembly

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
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
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assembly"),
	}

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    as.enqueueAssembly,
		UpdateFunc: as.updateAssembly,
		DeleteFunc: as.enqueueAssembly,
	})
	as.assemblyLister = assemblyInformer.Lister()
	as.assemblyListerSynced = assemblyInformer.Informer().HasSynced
	as.syncHandler = as.syncAssemblyCreate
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

// callback when RS is updated
func (as *AssemblyController) updateAssembly(old, cur interface{}) {
	as.enqueueAssembly(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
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

func (as *AssemblyController) syncAssemblyCreate(key string) error {
	startTime := time.Now()
	job := &jobv1.Job{}

	defer func() {
		glog.V(4).Infof("Finished syncing replica set %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}
	assembly, err := as.assemblyLister.Get(name)
	if err != nil {
		return err
	}
	glog.V(4).Infof("Finished syncing replica set %v %v", namespace, assembly)

	switch assembly.Status.Phase {

	case clientv1.AssemblyStop:
		job = as.newAssemblyJob(assembly, jobv1.ActionStop)

	case clientv1.AssemblyStart:
		job = as.newAssemblyJob(assembly, jobv1.ActionStart)

	case clientv1.AssemblyReboot:
		job = as.newAssemblyJob(assembly, jobv1.ActionRestart)

	case clientv1.AssemblyForceStop:
		job = as.newAssemblyJob(assembly, jobv1.ActionForceStop)

	default:
		return nil
	}

	_, erro := as.aranClient.JobV1().Jobs().Create(job)
	if erro != nil {
		glog.V(1).Infof("Failed to update service stauts update : %v/%v", job.Name, job.Status.Phase)
		return erro
	}
	return nil
}

func (as *AssemblyController) newAssemblyJob(assembly *clientv1.Assembly, action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Jobs",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        "",
			UID:         "",
			ClusterName: "",
			CreatedAt:   "",
			Annotations: map[string]string{"rioos.io/assembly": "api"},
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "v1",
					Kind:       "Assembly",
					UID:        string(assembly.Id),
					Name:       assembly.Name,
				},
			},
			Labels: map[string]string{"group": "Assembly"},
		},
		Spec: &jobv1.Spec{
			Selector:  map[string]string{"assembly_name": assembly.Name},
			Group:     jobv1.AssemblyJob,
			Action:    action,
			NodeID:    assembly.NodeName(),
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
