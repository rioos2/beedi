/* Copyright (c) 2017 RioCorp Inc. */

package assembly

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
	// "gitlab.com/rioos/beedi/pkg/util/metrics"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	// "gitlab.com/rioos/beedi/pkg/nodelet/config"
	// "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// riomachines "gitlab.com/rioos/beedi/pkg/nodelet/machines"
	// riocontainers	"gitlab.com/rioos/beedi/pkg/nodelet/container"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

var assemblyJob chan nodetypes.JobUpdate

func init() {
	assemblyJob = make(chan nodetypes.JobUpdate, 50)
}

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a Deployment job's status.
	statusUpdateRetries = 1
)

type handlerFunc func(id types.UID) error

// AssemblyJob is responsible for actually launch a VM/container
type AssemblyJob struct {
	aranClient clientset.Interface
	// A store of pods, populated by the shared informer passed to NewAssemblyController
	assemblyLister corelisters.AssemblyLister

	assemblyInformer coreinformers.AssemblyInformer
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	runtimes map[rioruntime.Virtualization]rioruntime.Runtime

	volumePluginMgr vol.VolumePluginMgr

	nodeID string

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	actionHandlers map[v1.ActionType]handlerFunc

	cloner clone.Interface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewAssemblyJob(
	aranClient clientset.Interface,
	assemblyInformer coreinformers.AssemblyInformer,
	runtimes map[rioruntime.Virtualization]rioruntime.Runtime,
) jobs.JobInterface {

	aj := &AssemblyJob{
		queue:                assemblyJob,
		aranClient:           aranClient,
		assemblyInformer:     assemblyInformer,
		assemblyLister:       assemblyInformer.Lister(),
		assemblyListerSynced: assemblyInformer.Informer().HasSynced,
		runtimes:             runtimes,
	}
	aj.actionHandlers = map[v1.ActionType]handlerFunc{
		v1.ActionDeploy: aj.handleDeploy,
		v1.ActionDelete: aj.handleDelete,
	}
	glog.V(4).Infof(" ----> **** NewAssemblyJob  ----> ****")
	glog.V(4).Infof("NewAssemblyJob %v \n", aj)
	glog.V(4).Infof(" ----> **** NewAssemblyJob ----> ****")
	return aj
}

// Run begins watching and syncing.
func (aj *AssemblyJob) Run(stopCh <-chan struct{}, nodeID string) {
	defer utilruntime.HandleCrash()
	// defer Close(aj.queue)

	glog.Infof("Starting Assembly watch Job for the node (%s)", nodeID)

	defer glog.Infof("Shutting down Assembly Job")

	aj.nodeID = nodeID
	//watch channel and if any data received then send to worker

	if !client.WaitForCacheSync("assembly", stopCh, aj.assemblyListerSynced) {
		return
	}
	glog.Infof("Starting storage pool server")

	go wait.Until(aj.SyncJob, time.Second, stopCh)

	<-stopCh
}

func (aj *AssemblyJob) SyncJob() {
	for updates := range aj.queue {
		glog.V(4).Infof("Assembly worker received some jobs ")
		for _, job := range updates.Jobs {
			glog.V(4).Infof("Assembly worker job receives a job %v with action %v", job.Spec.Group, job.Spec.Action)
			go aj.serve(job)
		}
	}
}

func (aj *AssemblyJob) FindPluginByType(virt rioruntime.Virtualization) (rioruntime.Runtime, error) {
	if runtime, found := aj.runtimes[virt]; found {
		return runtime, nil
	}
	return nil, fmt.Errorf("could not find %v virtualization server or not registers ", virt)
}

func (aj *AssemblyJob) ProvisionableMachine() (rioruntime.Machines, error) {
	runtime, err := aj.FindPluginByType(rioruntime.MACHINE)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.Machines); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("could not convert to machine runtime")
}

// func (aj *AssemblyJob) ProvinableContainer() (riocontainers.Containers, error) {
// 	runtime, err := aj.FindPluginByType(rioruntime.CONTAINER)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if machine, ok := runtime.(rioruntime.Containers); ok {
// 		return machine, nil
// 	}
// 	return nil, fmt.Errorf("could not convert to container runtime")
// }

func (aj *AssemblyJob) SetJob(job *nodetypes.JobUpdate) {
	assemblyJob <- *job
}

func (aj *AssemblyJob) handleDeploy(id types.UID) error {
	assembly, err := aj.getAssembly(string(id))
	if err != nil {
		return err
	}
	pr := assembly.ProvisionerType()
	switch pr {
	// case "docker":
	// 	provisioner, err := aj.ProvinableContainer()
	// 	if err != nil {
	// 		return err
	// 	}
	//   provisioner.DeployAssembly(assembly, []v1.Secret{}, &flowcontrol.Backoff{})
	case "machine":
		provisioner, err := aj.ProvisionableMachine()
		if err != nil {
			return err
		}
		provisioner.DeployAssembly(assembly, []corev1.Secret{}, &flowcontrol.Backoff{})
	case "blockchain":
		return fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("unknown provision type %s", pr)
	}
	return nil
}

func (aj *AssemblyJob) handleDelete(id types.UID) error {
	return nil
}

func (aj *AssemblyJob) serve(job *v1.Job) {
	action := job.Spec.Action
	ref := job.Spec.TargetRef
	switch action {
	case v1.ActionDeploy, v1.ActionDelete:
		fn := aj.actionHandlers[action]
		if err := fn(ref); err != nil {
			glog.V(4).Infof("error on process assembly(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
		}
		job.Status.Phase = v1.JobInitializing
		if err := aj.updateJobStatus(job); err != nil {
			glog.V(4).Infof("failed update job (%s) from informer chache : %v", job.Id, err)
		}

	default:
		glog.V(4).Infof("unsupported on process assembly(%v) job (%v) action (%v)", ref, job.Id, action)
	}
}

func (aj *AssemblyJob) getAssembly(id string) (*corev1.Assembly, error) {
	assembly, err := aj.assemblyLister.Get(id)
	if err != nil {
		glog.V(4).Infof("failed get assembly (%s) from informer chache : %v", id, err)
		return nil, err
	}
	glog.V(4).Infof(" ----> **** Assembly Job  ----> ****")
	glog.V(4).Infof(" Assembly %v \n", assembly)
	glog.V(4).Infof(" ----> **** Assembly Job  ----> ****")
	return assembly, nil
}

func (aj *AssemblyJob) updateJobStatus(job *v1.Job) error {
	_, err := aj.aranClient.JobV1().Jobs().UpdateStatus(job)
	if err != nil {
		glog.V(4).Infof("failed update job (%s) from informer chache : %v", job.Id, err)
	}
	return err
}
