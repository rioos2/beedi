/* Copyright (c) 2017 RioCorp Inc. */

package service

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/client"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// riocontainers	"gitlab.com/rioos/beedi/pkg/nodelet/container"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	// "gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

var serviceJob chan nodetypes.JobUpdate

func init() {
	serviceJob = make(chan nodetypes.JobUpdate, 50)
}

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a Deployment job's status.
	statusUpdateRetries = 1
)

type handlerFunc func(id types.UID) error

// ServiceJob is responsible for actually launch a VM/container
type ServiceJob struct {
	aranClient clientset.Interface
	// A store of pods, populated by the shared informer passed to NewServiceController
	serviceLister corelisters.ServiceLister

	serviceInformer coreinformers.ServiceInformer
	// serviceListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	serviceListerSynced cache.InformerSynced

	runtimes map[rioruntime.Virtualization]rioruntime.Runtime

	nodeID string

	actionHandlers map[v1.ActionType]handlerFunc

	cloner clone.Interface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewServiceJob(
	aranClient clientset.Interface,
	serviceInformer coreinformers.ServiceInformer,
	runtimes map[rioruntime.Virtualization]rioruntime.Runtime,
) jobs.JobInterface {

	sj := &ServiceJob{
		queue:               serviceJob,
		aranClient:          aranClient,
		serviceInformer:     serviceInformer,
		serviceLister:       serviceInformer.Lister(),
		serviceListerSynced: serviceInformer.Informer().HasSynced,
		runtimes:            runtimes,
	}
	sj.actionHandlers = map[v1.ActionType]handlerFunc{
		v1.ActionCreate: sj.handleDeploy,
		v1.ActionDelete: sj.handleDelete,
	}
	return sj
}

// Run begins watching and syncing.
func (sj *ServiceJob) Run(stopCh <-chan struct{},nodeID string) {
	defer utilruntime.HandleCrash()
	// defer Close(sj.queue)

	glog.Infof("Starting service Job watch for the node %s", nodeID)

	defer glog.Infof("Shutting down Service Job")

  sj.nodeID = nodeID
	//watch channel and if any data received then send to worker

	if !client.WaitForCacheSync("service", stopCh, sj.serviceListerSynced) {
		return
	}
	glog.Infof("Starting storage pool server")

	go wait.Until(sj.SyncJob, time.Second, stopCh)

	<-stopCh
}

func (sj *ServiceJob) SyncJob() {
	for updates := range sj.queue {
		glog.V(4).Infof("Service worker received some jobs ")
		for _, job := range updates.Jobs {
			glog.V(4).Infof("Service worker job receives a job %v with action %v", job.Spec.Group, job.Spec.Action)
			go sj.serve(job)
		}
	}
}

func (sj *ServiceJob) FindPluginByType(virt rioruntime.Virtualization) (rioruntime.Runtime, error) {
	if runtime, found := sj.runtimes[virt]; found {
		return runtime, nil
	}
	return nil, fmt.Errorf("could not find %v virtualization server or not registers ", virt)
}

func (sj *ServiceJob) ProvinableMachine() (rioruntime.Machines, error) {
	runtime, err := sj.FindPluginByType(rioruntime.MACHINE)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.Machines); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("could not convert to machine runtime")
}

// func (sj *ServiceJob) ProvinableContainer() (riocontainers.Containers, error) {
// 	runtime, err := sj.FindPluginByType(rioruntime.CONTAINER)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if machine, ok := runtime.(rioruntime.Containers); ok {
// 		return machine, nil
// 	}
// 	return nil, fmt.Errorf("could not convert to container runtime")
// }

func (sj *ServiceJob) SetJob(job *nodetypes.JobUpdate) {
	serviceJob <- *job
}

func (sj *ServiceJob) handleDeploy(id types.UID) error {
	service, err := sj.getService(string(id))
	if err != nil {
		return err
	}
	glog.V(4).Infof("Service :%#v", service)

	pr := service.ProvisionerType()
	switch pr {
		// case "container":
		// provisioner, err := sj.ProvinableContainer()
		// if err != nil {
		// 	return err
		// }
		//   provisioner.DeployService(service, []v1.Secret{}, &flowcontrol.Backoff{})
		// case "machine":
		// provisioner, err := sj.ProvinableMachine()
		// if err != nil {
		// 	return err
		// }
		// provisioner.DeployService(service, []corev1.Secret{}, &flowcontrol.Backoff{})
		case "blockchain":
				return fmt.Errorf("not yet implemented")
		default:
				return fmt.Errorf("unknown provision type %s",pr)
		}

	return nil
}

func (sj *ServiceJob) handleDelete(id types.UID) error {
	return nil
}

func (sj *ServiceJob) serve(job *v1.Job) {
	action := job.Spec.Action
	ref := job.Spec.TargetRef
	switch action {
	case v1.ActionDeploy, v1.ActionDelete:
		fn := sj.actionHandlers[action]
		if err := fn(ref); err != nil {
			glog.V(4).Infof("error on process service(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
		}
	default:
		glog.V(4).Infof("unsupported on process service(%v) job (%v) action (%v)", ref, job.Id, action)
	}
}

func (sj *ServiceJob) getService(id string) (*corev1.Service, error) {
	service, err := sj.serviceLister.Get(id)
	if err != nil {
		glog.V(4).Infof("failed get service (%s) from informer chache : %v", id, err)
		return nil, err
	}
	return service, nil
}
