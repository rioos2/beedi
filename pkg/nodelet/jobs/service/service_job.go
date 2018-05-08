/*Copyright (c) 2018 Rio Advancement Inc.*/

package service

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"

	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"

	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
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

type handlerFunc func(id string) error

// ServiceJob is responsible for actually launch a VM/container
type ServiceJob struct {
	aranClient clientset.Interface

	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner

	nodeID string

	nodeIP string

	actionHandlers map[v1.ActionType]handlerFunc

	cloner clone.Interface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewServiceJob(
	aranClient clientset.Interface,
	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner,
) jobs.JobInterface {
	glog.V(4).Infof("Initializing  service job controller")
	sj := &ServiceJob{
		queue:      serviceJob,
		aranClient: aranClient,
		runtimes:   runtimes,
	}
	sj.actionHandlers = map[v1.ActionType]handlerFunc{
		v1.ActionDeploy: sj.handleDeploy,
		v1.ActionDelete: sj.handleDelete,
	}
	return sj
}

// Run begins watching and syncing.
func (sj *ServiceJob) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	defer utilruntime.HandleCrash()
	// defer Close(sj.queue)

	glog.Infof("Starting service Job watch for the node %s", nodeID)

	defer glog.Infof("Shutting down Service Job")

	sj.nodeID = nodeID
	sj.nodeIP = nodeIP
	//watch channel and if any data received then send to worker

	glog.Infof("Starting storage pool server")

	go wait.Until(sj.SyncJob, time.Second, stopCh)

	<-stopCh
}

func (sj *ServiceJob) SyncJob() {
	for updates := range sj.queue {
		glog.V(4).Infof("Service worker received some jobs ")
		for _, job := range updates.Jobs {
			glog.V(4).Infof("Service worker job receives a job %v with action %v", job.Spec.Group, job.Spec.Action)
			switch {
			case job.Status.Phase == v1.JobPending:
				go sj.serve(job)
			case job.Status.Phase == v1.JobDone:
				go sj.resyncJobs(job)
			default:
				glog.V(4).Infof("unable to process job phase %s/ %v ", job.Id, job.Status.Phase)
			}
		}
	}
}

func (sj *ServiceJob) resyncJobs(job *v1.Job) error {
	return fmt.Errorf("Not yet implemented")
}

func (sj *ServiceJob) FindPluginByType(virt rioruntime.Virtualization) (rioruntime.Provisioner, error) {
	if runtime, found := sj.runtimes[virt]; found {
		return runtime, nil
	}
	return nil, fmt.Errorf("Could not find %v virtualization server or not registers ", virt)
}

func (sj *ServiceJob) ProvisionableMachine() (rioruntime.Machines, error) {
	runtime, err := sj.FindPluginByType(rioruntime.MACHINE)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.Machines); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("could not convert to machine runtime")
}

func (sj *ServiceJob) ProvisionableContainer() (rioruntime.Containers, error) {
	runtime, err := sj.FindPluginByType(rioruntime.CONTAINER)
	if err != nil {
		return nil, err
	}
	if container, ok := runtime.(rioruntime.Containers); ok {
		return container, nil
	}
	return nil, fmt.Errorf("Could not convert to container runtime")
}

func (sj *ServiceJob) SyncJobs(jobs nodetypes.JobUpdate) {
	glog.V(4).Infof("Service job controller received %d jobs", len(jobs.Jobs))
	serviceJob <- jobs
}

func (sj *ServiceJob) handleDeploy(id string) error {
	instance_id := ""
	service, err := sj.getService(id)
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
	factory_id := service.ParentId()
	assemblyfactory, err := sj.getAssemblyFactory(factory_id)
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

		cid, err := provisioner.CreateContainer(config)
		if err != nil {
			service.Status.Phase = corev1.ServiceFailed
			service.Status.Reason = err.Error()
		} else {
			service.Metadata[corev1.RioosServiceInstanceId] = cid.ID
			instance_id = cid.ID
			service.Status.Phase = corev1.ServiceRunning
			cond.Status = corev1.ConditionTrue
			service.Status.Reason = "Service processed successfully"
		}
		glog.V(4).Infof("container created Successfully %v", cid)
	case "virtualmachine":
		provisioner, err := sj.ProvisionableMachine()
		if err != nil {
			return err
		}
		config := converter.NewMachine().ConvertServiceToMachine(service, assemblyfactory)
		config.Object.Secrets = []corev1.Secret{}
		config.Object.BackOff = &flowcontrol.Backoff{}
		vmid, err := provisioner.CreateMachine(config)
		if err != nil {
			service.Status.Phase = corev1.ServiceFailed
			cond.Reason = err.Error()
			service.Status.Reason = err.Error()
		} else {
			service.Metadata[corev1.RioosServiceInstanceId] = vmid
			instance_id = vmid
			service.Status.Phase = corev1.ServiceRunning
			cond.Status = corev1.ConditionTrue
			service.Status.Reason = "Service created successfully"
		}
		glog.V(4).Infof("machine created Successfully %s", vmid)

	case "blockchain":
		return fmt.Errorf("Not yet implemented")
	default:
		return fmt.Errorf("Unknown provision type %s", pr)
	}
	if instance_id != "" {
		if err := sj.updateService(service); err != nil {
			glog.V(4).Infof("Failed to update service %s internalID %v : %v", service.Name, instance_id, err)
		}
	}

	if err := sj.updateServiceStatus(service, cond); err != nil {
		glog.V(4).Infof("failed to update service %s status %v : %v", service.Name, service.Status.Phase, err)
	}
	return nil
}

func (sj *ServiceJob) handleDelete(id string) error {
	return nil
}

func (sj *ServiceJob) serve(job *v1.Job) {
	action := job.Spec.Action
	var err error
	ref, _ := job.Ref()
	switch action {
	case v1.ActionDeploy, v1.ActionDelete:
		fn := sj.actionHandlers[action]
		if err = fn(ref); err != nil {
			glog.V(4).Infof("Error on process service(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
		}
	default:
		glog.V(4).Infof("Unsupported on process service(%v) job (%v) action (%v)", ref, job.Id, action)
	}

	if err != nil {
		job.Status.Phase = v1.JobFailed
		job.Status.Reason = err.Error()
		glog.V(4).Infof("Error on process assembly(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
	} else {
		job.Status.Phase = v1.JobDone
	}

	if err := sj.updateJobStatus(job); err != nil {
		glog.V(4).Infof("Failed to update job (%s) from informer chache : %v", job.Id, err)
	}
}

func (sj *ServiceJob) getService(id string) (*corev1.Service, error) {
	return sj.aranClient.CoreV1().Services().Get(id, metav1.GetOptions{})
}

func (sj *ServiceJob) getAssemblyFactory(id string) (*corev1.AssemblyFactory, error) {
	return sj.aranClient.CoreV1().AssemblyFactorys().Get(id, metav1.GetOptions{})
}

func (sj *ServiceJob) updateJobStatus(job *v1.Job) error {
	_, err := sj.aranClient.JobV1().Jobs().UpdateStatus(job)
	if err != nil {
		return err
	}
	return nil
}

func (sj *ServiceJob) updateService(service *corev1.Service) error {
	_, err := sj.aranClient.CoreV1().Services().Update(service)
	return err
}

func (sj *ServiceJob) updateServiceStatus(service *corev1.Service, cond *corev1.ServiceCondition) error {
	if cond != nil {
		service.RemoveCondition(cond.ConditionType)
		service.Status.Conditions = append(service.Status.Conditions, *cond)
	}
	_, err := sj.aranClient.CoreV1().Services().UpdateStatus(service)
	return err
}
