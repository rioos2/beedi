/*Copyright 2017 The Rioos Authors.*/

package assembly

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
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

	deployActionInterval = 1 * time.Minute

	defaultVncProtocal = "http"
)

type handlerFunc func(assembly *corev1.Assembly) error

// AssemblyJob is responsible for actually launch a VM/container
type AssemblyJob struct {
	aranClient clientset.Interface
	// // A store of pods, populated by the shared informer passed to NewAssemblyController
	// assemblyLister corelisters.AssemblyLister
	//
	// // assemblyInformer coreinformers.AssemblyInformer
	//
	// // podListerSynced returns true if the pod store has been synced at least once.
	// // Added as a member to the struct to allow injection for testing.
	// assemblyListerSynced cache.InformerSynced

	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner

	volumePluginMgr vol.VolumePluginMgr

	nodeID string

	nodeIP string

	portMgr jobs.PortManager

	vnetMgr jobs.VnetManager

	bridgeMgr *bridge.BridgeManager

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	actionHandlers map[v1.ActionType]handlerFunc

	processQueue map[string]v1.ActionType

	instanceIDs map[string]string

	cloner clone.Interface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewAssemblyJob(
	aranClient clientset.Interface,
	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner,
	bridgeMgr *bridge.BridgeManager,
) jobs.JobInterface {

	glog.V(4).Infof("initializing  assembly job controller")

	aj := &AssemblyJob{
		queue:        assemblyJob,
		aranClient:   aranClient,
		runtimes:     runtimes,
		portMgr:      jobs.NewPortAllocator(utilnet.PortRange{Base: 5900, Size: 255}, aranClient),
		vnetMgr:      jobs.NewVirtualNetworkAllocator(aranClient, "", bridgeMgr),
		bridgeMgr:    bridgeMgr,
		processQueue: make(map[string]v1.ActionType, 0),
		instanceIDs:  make(map[string]string, 0),
	}

	aj.actionHandlers = map[v1.ActionType]handlerFunc{
		v1.ActionDeploy:         aj.handleDeploy,
		v1.ActionDelete:         aj.handleDelete,
		v1.ActionReleaseCompute: aj.handleReleaseCompute,
		v1.ActionScaleUp:        aj.handleResizeResources,
		v1.ActionScaleDown:      aj.handleResizeResources,
	}
	return aj
}

// Run begins watching and syncing.
func (aj *AssemblyJob) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	defer utilruntime.HandleCrash()

	glog.Infof("Starting Assembly watch Job for the node (%s)", nodeID)

	defer glog.Infof("Shutting down Assembly Job")

	aj.nodeID = nodeID
	aj.nodeIP = nodeIP

	aj.vnetMgr.SetNodeID(nodeID)
	//watch channel and if any data received then send to worker

	glog.Infof("Starting assembly job worker")

	go wait.Until(aj.SyncJob, time.Second, stopCh)

	<-stopCh
}

func (aj *AssemblyJob) SyncJob() {
	for updates := range aj.queue {
		glog.V(4).Infof("Assembly worker received some jobs ")
		for _, job := range updates.Jobs {
			glog.V(4).Infof("Assembly worker  job receives a job(%s) Group %v with action %v", job.Id, job.Spec.Group, job.Spec.Action)
			go aj.serve(job)
		}
		glog.V(4).Infof("Assembly worker sent serve request OK jobs ")
	}
}

func (aj *AssemblyJob) FindPluginByType(virt rioruntime.Virtualization) (rioruntime.Provisioner, error) {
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

func (aj *AssemblyJob) ProvisionableMachineVolume() (rioruntime.VolumeInterface, error) {
	runtime, err := aj.FindPluginByType(rioruntime.MACHINE)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.VolumeInterface); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("could not convert to machine runtime volume manager")
}

func (aj *AssemblyJob) ProvisionableContainer() (rioruntime.Containers, error) {
	runtime, err := aj.FindPluginByType(rioruntime.CONTAINER)
	if err != nil {
		return nil, err
	}
	if container, ok := runtime.(rioruntime.Containers); ok {
		return container, nil
	}
	return nil, fmt.Errorf("could not convert to container runtime")
}

func (aj *AssemblyJob) SetJob(job nodetypes.JobUpdate) {
	glog.V(4).Infof("assemblyJob controller received %d jobs", len(job.Jobs))
	assemblyJob <- job
}

func (aj *AssemblyJob) deployAssemblyMachine(assembly *corev1.Assembly) error {
	glog.V(4).Infof("deploying machine for assembly (%s)", assembly.Name)
	var err error
	networkMap := make([]rioruntime.Network, 0)
	if len(assembly.Spec.Endpoints.Subsets.Addresses) == 0 {
		networkMap, err = aj.addNewNetwork(assembly)
		if err != nil {
			return err
		}
	}

	if err := aj.setNewVNCPortInAssembly(assembly); err != nil {
		return err
	}

	provisioner, err := aj.ProvisionableMachine()
	if err != nil {
		return err
	}

	config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, networkMap)
	if err != nil {
		return err
	}

	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	if !assembly.IsConditionTrue(corev1.AssemblyStorageReady) || len(assembly.Spec.Volumes) == 0 {
		err = aj.createPrimaryVolume(assembly, config)
		if err != nil {
			return err
		}
	}

	if err := aj.createContextISO(assembly, config); err != nil {
		glog.V(4).Infof("error create machine context iso (%s) : %v", assembly.Name, err)
	}

	vmid, err := provisioner.CreateMachine(config)
	if err != nil {
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("failed to create machine %s on %s  : %v", assembly.Name, vmid, err), "red", "", "bold"))

		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = err.Error()
	} else {
		aj.instanceIDs[assembly.Id] = vmid

		assembly.Metadata[corev1.RioosInstanceID] = vmid
		assembly.Status.Phase = corev1.AssemblyBooting
		assembly.Status.Reason = "assembly created successfully"
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("machine created successfully %s/%v", assembly.Name, vmid), "cyan", "", "bold"))
	}

	if vmid != "" {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("failed to update assembly %s  internalID %s : %v", assembly.Name, vmid, err)
		}
	}

	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, assembly.Status.Phase, err)
	}

	return nil
}

func (aj *AssemblyJob) createPrimaryVolume(assembly *corev1.Assembly, config *rioruntime.MachineConfig) error {
	provisioner, err := aj.ProvisionableMachineVolume()
	if err != nil {
		return err
	}

	glog.V(4).Infof("primary disk creating for assembly (%s)", assembly.Name)
	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.AssemblyStorageReady,
		Status:        corev1.ConditionFalse,
	}
	vol, spool, volErr := provisioner.CreatePrimaryVolume(config)
	if volErr != nil {
		glog.V(4).Infof("primary disks create failed : %v", volErr)
		cond.Reason = volErr.Error()
		cond.Message = "primary storage failed"
	} else {
		glog.V(4).Infof("assembly primary storage created successfully")
		cond.Reason = "storage ready"
		cond.Message = "storage created successfully"
		cond.Status = corev1.ConditionTrue
		cond.LastTransitionTime = metav1.Now().String()
		cond.LastProbeTime = metav1.Now().String()
		assembly.Status.Phase = corev1.AssemblyInitialized
		assembly.Status.Reason = "assembly primary storage created successfully"
	}

	if err := aj.updateAssemblyStatus(assembly, cond); err != nil {
		glog.V(4).Infof("failed to update assembly %s condition %v ", assembly.Name, corev1.AssemblyStorageReady)
	}

	emptyVol := rioruntime.Volume{}
	if vol == emptyVol {
		glog.V(4).Infof("primary disk not available for assembly (%s)", assembly.Name)
		return fmt.Errorf("cloud not create assembly primary volumes : %v", volErr)
	}

	config.Volumes = append(config.Volumes, vol)

	volume := vol.NewAssemblyVolume(assembly, spool)

	newvolume, err := aj.createVolume(volume)
	if err != nil {
		glog.V(4).Infof("failed to update assembly %s  : %v", assembly.Name, err)
		return err
	}

	assembly.Spec.Volumes = append(assembly.Spec.Volumes, *newvolume)

	return volErr
}

func (aj *AssemblyJob) createContextISO(assembly *corev1.Assembly, config *rioruntime.MachineConfig) error {
	glog.V(4).Infof("create new context for assembly (%s)", assembly.Name)
	provisioner, err := aj.ProvisionableMachineVolume()
	if err != nil {
		return err
	}
	vol, volErr := provisioner.CreateContextISO(config)
	if volErr != nil {
		glog.V(4).Infof("create new context iso failed : %v", volErr)
	} else {
		glog.V(4).Infof("assembly context storage created successfully")
	}

	emptyVol := rioruntime.Volume{}
	if vol == emptyVol {
		glog.V(4).Infof("context iso available for assembly (%s)", assembly.Name)
		return fmt.Errorf("cloud not context iso  assembly (%s) : %v", assembly.Name, volErr)
	}

	volume := corev1.Volume{
		Target: vol.VolumePath,
		// Id:           vol.VolumeId,
		// VolumeType:   vol.VolumeType,
		Size: strconv.Itoa(int(vol.SizeInMB)),
	}
	tmpVolumes := []corev1.Volume{}
	for _, volm := range assembly.Spec.Volumes {
		if vol.VolumePath != volm.Target {
			tmpVolumes = append(tmpVolumes, volm)
		}
	}

	assembly.Spec.Volumes = append(tmpVolumes, volume)

	// update vmid assembly instance_id field
	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s  : %v", assembly.Name, err)
	}
	tempvolumes := rioruntime.Volumes{}
	for _, volm := range config.Volumes {
		if vol.VolumePath != volm.VolumePath {
			tempvolumes = append(tempvolumes, volm)
			// config.Volumes = append(config.Volumes[:i], config.Volumes[i+1:]...)
		}
	}

	config.Volumes = append(tempvolumes, vol)

	return volErr
}

func (aj *AssemblyJob) deployAssemblyContainer(assembly *corev1.Assembly) error {
	var instance_id string
	provisioner, err := aj.ProvisionableContainer()
	if err != nil {
		return err
	}
	netLabels := make([]rioruntime.Network, 0)
	if len(assembly.Spec.Endpoints.Subsets.Addresses) == 0 {
		netLabels, err = aj.addNewNetwork(assembly)
		if err != nil {
			return err
		}
	}

	config := converter.NewContainer().ConvertAssemblyToContainer(assembly, netLabels)
	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	instanceId, err := provisioner.CreateContainer(config)
	if err != nil {
		glog.V(4).Infof("failed to create container %s on %s  : %v", assembly.Name, instanceId.Type, err)
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = err.Error()
		// return err
	} else {
		instance_id = instanceId.ID
		assembly.Metadata[corev1.RioosInstanceID] = instanceId.ID
		assembly.Status.Phase = corev1.AssemblyRunning
		assembly.Status.Reason = "assembly created successfully"
		glog.V(4).Infof("conatiner created Successfully %v", instanceId.ID)
	}
	if instance_id != "" || len(config.Volumes) > 0 {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}

	err = aj.updateAssemblyStatus(assembly, nil)
	if err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyBooting, err)
	}

	return err
}

func (aj *AssemblyJob) sessionOK(id string, action v1.ActionType) error {
	if act, ok := aj.processQueue[id]; ok && act == action {
		return fmt.Errorf("cannot process assembly action before time interval")
	}
	aj.processQueue[id] = action
	aj.startActionTimer(id)
	return nil
}

func (aj *AssemblyJob) handleDeploy(assembly *corev1.Assembly) error {
	if err := aj.sessionOK(assembly.Id, v1.ActionDeploy); err != nil {
		return err
	}
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		return aj.deployAssemblyContainer(assembly)
	case strings.Contains(pr, "machine"):
		return aj.deployAssemblyMachine(assembly)
	case strings.Contains(pr, "blockchain"):
		return fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("unknown provision type (%s)", pr)
	}

	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyBooting, err)
	}

	return nil
}

func (aj *AssemblyJob) handleReleaseCompute(assembly *corev1.Assembly) error {
	provisioner, err := aj.ProvisionableMachine()
	pr := assembly.ProvisionerType()

	if err != nil {
		return err
	}
	switch {
	case strings.Contains(pr, "container"):
		//Need to update
		return fmt.Errorf("does not implemented")
	case strings.Contains(pr, "machine"):
		netLabels := make([]rioruntime.Network, 0)
		config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels)
		if err != nil {
			return err
		}
		return provisioner.DeleteMachine(config)
	default:
		return fmt.Errorf("unknown provision type (%s)", pr)
	}

	return nil
}

func (aj *AssemblyJob) handleResizeResources(assembly *corev1.Assembly) error {
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		return fmt.Errorf("not yet implemented")
	case strings.Contains(pr, "machine"):
		return aj.machineResize(assembly)
	case strings.Contains(pr, "blockchain"):
		return fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("unknown provision type (%s)", pr)
	}
	return nil
}

func (aj *AssemblyJob) machineResize(assembly *corev1.Assembly) error {

	// netLabels, err := aj.assemblyToNetworkMap(assembly)
	// if err != nil {
	// 	return err
	// }
	//
	// config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels)
	// if err != nil {
	// 	return err
	// }
	//
	// config.Object.Secrets = []corev1.Secret{}
	// config.Object.BackOff = &flowcontrol.Backoff{}

	return nil

}

func (aj *AssemblyJob) handleDelete(assembly *corev1.Assembly) error {
	return nil
}

func (aj *AssemblyJob) handleLifecycle(assembly *corev1.Assembly, action v1.ActionType) error {
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		return aj.containerLifeCycle(assembly, action)
	case strings.Contains(pr, "machine"):
		return aj.machineLifeCycle(assembly, action)
	case strings.Contains(pr, "blockchain"):
		return fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("unknown provision type (%s)", pr)
	}
	return nil
}

var actionStatusMap = map[v1.ActionType]corev1.AssemblyPhase{
	v1.ActionStop:      corev1.AssemblyStopped,
	v1.ActionRestart:   corev1.AssemblyRunning,
	v1.ActionStart:     corev1.AssemblyRunning,
	v1.ActionForceStop: corev1.AssemblyStopped,
}

func (aj *AssemblyJob) machineLifeCycle(assembly *corev1.Assembly, action v1.ActionType) error {
	glog.V(4).Infof("requested to perform action %v assembly %s ", action, assembly.Name)

	instanceid := assembly.InstanceID()
	if instanceid == "" {
		return fmt.Errorf("cloud not process with empty instanceid")
	}
	in := rioruntime.InstanceID{
		ID:   instanceid,
		Type: assembly.InstanceType(),
	}
	provisioner, err := aj.ProvisionableMachine()
	if err != nil {
		return err
	}

	switch action {
	case v1.ActionStop:
		err = provisioner.Stop(in)
	case v1.ActionStart:
		netLabels, err := aj.assemblyToNetworkMap(assembly)
		if err != nil {
			return err
		}

		config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels)
		if err != nil {
			return err
		}

		config.Object.Secrets = []corev1.Secret{}
		config.Object.BackOff = &flowcontrol.Backoff{}

		if err := aj.createContextISO(assembly, config); err != nil {
			glog.V(4).Infof("error create machine context iso (%s) : %v", assembly.Name, err)
		}
		// err = provisioner.Start(in)
		_, err = provisioner.CreateMachine(config)
	case v1.ActionRestart:
		err = provisioner.Reboot(in)
	case v1.ActionForceStop:
		err = provisioner.ForceStop(in)
	default:
		return fmt.Errorf("unknown action type (%v)", action)
	}

	if err != nil {
		glog.V(4).Infof("failed to perform action %v assembly %s : %v", action, assembly.Name, err)
		return err
	}

	assembly.Status.Phase = actionStatusMap[action]
	assembly.Status.Reason = fmt.Sprintf("assembly %v action success", action)
	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, assembly.Status.Phase, err)
	}

	return nil
}

func (aj *AssemblyJob) containerLifeCycle(assembly *corev1.Assembly, action v1.ActionType) error {
	return nil
}

func (aj *AssemblyJob) startActionTimer(id string) {
	go func() {
		for {
			select {
			case <-time.After(deployActionInterval):
				delete(aj.processQueue, id)
				break
			}
		}
	}()
}

func (aj *AssemblyJob) serve(job *v1.Job) {
	glog.V(4).Infof("serve job %s  reference : %s", job.Name, job.Ref())
	var err error
	action := job.Spec.Action
	ref := job.Ref()
	assembly, err := aj.getAssembly(ref)
	if err != nil {
		glog.V(4).Infof("failed to get assembly (%s) from api server : %v", ref, err)
		return
	}

	switch action {
	case v1.ActionDeploy, v1.ActionDelete, v1.ActionScaleUp, v1.ActionScaleDown:
		fn := aj.actionHandlers[action]
		err = fn(assembly)
	case v1.ActionStop, v1.ActionStart, v1.ActionRestart:
		err = aj.handleLifecycle(assembly, action)
	default:
		glog.V(4).Infof("unsupported on process assembly(%v) job (%v) action (%v)", ref, job.Id, action)
	}

	if err != nil {
		glog.V(4).Infof("error on process assembly(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
		return
	}

	job.Status.Phase = v1.JobInitializing
	if err := aj.updateJobStatus(job); err != nil {
		glog.V(4).Infof("failed update job (%s) from informer chache : %v", job.Id, err)
	}
}

func (aj *AssemblyJob) getAssembly(id string) (*corev1.Assembly, error) {
	return aj.aranClient.CoreV1().Assemblys().Get(id, metav1.GetOptions{})
}

func (aj *AssemblyJob) updateJobStatus(job *v1.Job) error {
	_, err := aj.aranClient.JobV1().Jobs().UpdateStatus(job)
	if err != nil {
		glog.V(4).Infof("failed update job (%s) from informer chache : %v", job.Id, err)
	}
	return nil
}

func (v *AssemblyJob) updateAssembly(assembly *corev1.Assembly) error {
	clonedAsm, err := converter.CloneUpdateAssembly(assembly)
	if err != nil {
		glog.Infof("unable to clone image for update")
	}

	resp, err := v.aranClient.CoreV1().Assemblys().Update(clonedAsm)
	glog.V(4).Infof("update response assembly  (%#v)", resp)
	return err
}

func (v *AssemblyJob) createVolume(volume *corev1.Volume) (*corev1.Volume, error) {
	return v.aranClient.CoreV1().Volumes().Create(volume)
}

func (v *AssemblyJob) updateAssemblyStatus(assembly *corev1.Assembly, cond *corev1.AssemblyCondition) error {
	if cond != nil {
		assembly.RemoveOldCondition(cond.ConditionType)
		assembly.Status.Conditions = append(assembly.Status.Conditions, *cond)
	}
	_, err := v.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}
