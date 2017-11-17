/* Copyright (c) 2017 RioCorp Inc. */

package service

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/client"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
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

	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner

	nodeID string

	actionHandlers map[v1.ActionType]handlerFunc

	cloner clone.Interface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewServiceJob(
	aranClient clientset.Interface,
	serviceInformer coreinformers.ServiceInformer,
	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner,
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
func (sj *ServiceJob) Run(stopCh <-chan struct{}, nodeID string) {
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

func (sj *ServiceJob) FindPluginByType(virt rioruntime.Virtualization) (rioruntime.Provisioner, error) {
	if runtime, found := sj.runtimes[virt]; found {
		return runtime, nil
	}
	return nil, fmt.Errorf("could not find %v virtualization server or not registers ", virt)
}

func (sj *ServiceJob) ProvisionableMachine() (rioruntime.RuntimeMachine, error) {
	runtime, err := sj.FindPluginByType(rioruntime.MACHINE)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.RuntimeMachine); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("could not convert to machine runtime")
}

func (sj *ServiceJob) ProvisionableContainer() (rioruntime.RuntimeContainer, error) {
	runtime, err := sj.FindPluginByType(rioruntime.CONTAINER)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.RuntimeContainer); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("could not convert to container runtime")
}

func (sj *ServiceJob) SetJob(job *nodetypes.JobUpdate) {
	serviceJob <- *job
}

func (sj *ServiceJob) handleDeploy(id types.UID) error {
	instance_id := ""
	service, err := sj.getService(string(id))
	if err != nil {
		return err
	}

	cond := &corev1.ServiceCondition{
		ConditionType:      corev1.ServiceLBInitializing,
		Message:            "Service initializing",
		Status:             corev1.ConditionFalse,
		Reason:             "",
		LastTransitionTime: metav1.Now().String(),
		LastProbeTime:      metav1.Now().String(),
	}

	assemblyfactory, err := sj.getAssemblyFactory(service.Spec.Selector[corev1.RioOsAssemblyFactoryId])
	if err != nil {
		return err
	}

	glog.V(4).Infof("Service :%#v", service)

	pr := service.ProvisionerType()
	switch pr {
	case "container":
		provisioner, err := sj.ProvisionableContainer()
		if err != nil {
			return err
		}
		config := converter.NewContainer().ConvertServiceToContainer(service, assemblyfactory)
		config.Object.Secrets = []corev1.Secret{}
		config.Object.BackOff = &flowcontrol.Backoff{}

		cid, err := provisioner.Containers().CreateContainer(config)
		if err != nil {
			service.Status.Phase = corev1.ServiceFailed
			service.Status.Reason = err.Error()
		} else {
			service.Spec.Selector[corev1.RioOSServiceInstanceId] = cid.ID
			instance_id = cid.ID
			service.Status.Phase = corev1.ServiceSucceeded
			cond.Status = corev1.ConditionTrue
			service.Status.Reason = "Service created successfully"
		}
		glog.V(4).Infof("container created Successfully %v", cid)
	case "machine":
		provisioner, err := sj.ProvisionableMachine()
		if err != nil {
			return err
		}
		config := converter.NewMachine().ConvertServiceToMachine(service, assemblyfactory)
		config.Object.Secrets = []corev1.Secret{}
		config.Object.BackOff = &flowcontrol.Backoff{}
		vmid, err := provisioner.Machines().CreateMachine(config)
		if err != nil {
			service.Status.Phase = corev1.ServiceFailed
			cond.Reason = err.Error()
			service.Status.Reason = err.Error()
		} else {
			service.Spec.Selector[corev1.RioOSServiceInstanceId] = vmid
			instance_id = vmid
			service.Status.Phase = corev1.ServiceSucceeded
			cond.Status = corev1.ConditionTrue
			service.Status.Reason = "Service created successfully"
		}
		glog.V(4).Infof("machine created Successfully %s", vmid)

	case "blockchain":
		return fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("unknown provision type %s", pr)
	}
	if instance_id != "" {
		if err := sj.updateService(service); err != nil {
			glog.V(4).Infof("failed to update service %s internalID %v : %v", service.Name, instance_id, err)
		}
	}

	if err := sj.updateServiceStatus(service, cond); err != nil {
		glog.V(4).Infof("failed to update service %s status %v : %v", service.Name, service.Status.Phase, err)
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

func (c *ServiceJob) getAssemblyFactory(id string) (*corev1.AssemblyFactory, error) {
	return c.aranClient.CoreV1().AssemblyFactorys().Get(id, metav1.GetOptions{})
}

func (c *ServiceJob) updateService(service *corev1.Service) error {
	_, err := c.aranClient.CoreV1().Services().Update(service)
	return err
}

func (c *ServiceJob) updateServiceStatus(service *corev1.Service, cond *corev1.ServiceCondition) error {
	if cond != nil {
		service.RemoveOldCondition(cond.ConditionType)
		service.Status.Conditions = append(service.Status.Conditions, *cond)
	}
	_, err := c.aranClient.CoreV1().Services().UpdateStatus(service)
	return err
}
