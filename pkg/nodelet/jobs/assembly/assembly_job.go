/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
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

var sessionErr error = fmt.Errorf("session error")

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

	eventRecorder record.EventRecorder

	globalGlupSecret string
}

func NewAssemblyJob(
	secretName string,
	aranClient clientset.Interface,
	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner,
	bridgeMgr *bridge.BridgeManager,
) jobs.JobInterface {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	glog.V(4).Infof("initializing  assembly job controller")

	aj := &AssemblyJob{
		queue:            assemblyJob,
		aranClient:       aranClient,
		runtimes:         runtimes,
		portMgr:          jobs.NewPortAllocator(utilnet.PortRange{Base: 5900, Size: 255}, aranClient),
		vnetMgr:          jobs.NewVirtualNetworkAllocator(aranClient, "", bridgeMgr),
		bridgeMgr:        bridgeMgr,
		processQueue:     make(map[string]v1.ActionType, 0),
		instanceIDs:      make(map[string]string, 0),
		globalGlupSecret: secretName,
		eventRecorder:    eventBroadcaster.NewRecorder(api.Scheme, corev1.EventSource{Component: "job-controller"}),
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

var actionStatusMap = map[v1.ActionType]corev1.AssemblyPhase{
	v1.ActionStop:      corev1.AssemblyStopped,
	v1.ActionRestart:   corev1.AssemblyRunning,
	v1.ActionStart:     corev1.AssemblyRunning,
	v1.ActionForceStop: corev1.AssemblyStopped,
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
			aj.eventRecorder.Eventf(job, corev1.EventTypeNormal, events.NewJobReceived, "Assembly worker  job receives a job(%s) for action %v", job.Id, job.Spec.Action)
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

func (aj *AssemblyJob) SetJob(job nodetypes.JobUpdate) {
	glog.V(4).Infof("assemblyJob controller received %d jobs", len(job.Jobs))
	assemblyJob <- job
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

	job.Status.Phase = v1.JobInitializing
	if err := aj.updateJobStatus(job); err != nil {
		glog.V(4).Infof("failed update job (%s) from informer chache : %v", job.Id, err)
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

	if err == sessionErr {
		return
	}

	if err != nil {
		job.Status.Phase = v1.JobFailed
		job.Status.Reason = err.Error()
		glog.V(4).Infof("error on process assembly(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
	} else {
		job.Status.Phase = v1.JobDone
	}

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
	asmjon, err := json.Marshal(clonedAsm)
	if err != nil {
		glog.V(4).Infof("[Nodelet] assembly  json full update  err %s", err.Error())
	} else {
		glog.V(4).Infof("[Nodelet] assembly  json full update OK  %s", string(asmjon))
	}
	glog.V(4).Infof("[AssemblyJob] assembly update metadata   : %v", clonedAsm.Metadata)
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

func (v *AssemblyJob) removeAssemblyAPI(assemblyId string) error {
	return v.aranClient.CoreV1().Assemblys().Delete(assemblyId, &metav1.DeleteOptions{})
}

func (aj *AssemblyJob) getUserAccount(account string) (*corev1.Account, error) {
	return aj.aranClient.CoreV1().Accounts().Get(account, metav1.GetOptions{})
}

func (aj *AssemblyJob) sessionOK(id string, action v1.ActionType) error {
	if act, ok := aj.processQueue[id]; ok && act == action {
		fmt.Printf("cannot process assembly action before time interval")
		return fmt.Errorf("cannot process assembly action before time interval")
	}
	aj.processQueue[id] = action
	aj.startActionTimer(id)
	return nil
}

func (aj *AssemblyJob) handleDeploy(assembly *corev1.Assembly) error {
	if err := aj.sessionOK(assembly.Id, v1.ActionDeploy); err != nil {
		return sessionErr
	}

	assembly.Status.Phase = corev1.AssemblyInitializing
	assembly.Status.Message = fmt.Sprintf("Assembly initializing deployment process on node(%s)", aj.nodeID)
	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("Failed to update assembly (%s/%s) status : %v", assembly.Name, assembly.Status.Phase, err)
	}
	var err error
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		err = aj.deployAssemblyContainer(assembly)
		assembly.Status.Phase = corev1.AssemblyRunning
	case strings.Contains(pr, "machine"):
		err = aj.deployAssemblyMachine(assembly)
		assembly.Status.Phase = corev1.AssemblyBooting
	case strings.Contains(pr, "blockchain"):
		err = fmt.Errorf("not yet implemented")
	default:
		err = fmt.Errorf("unknown provision type (%s)", pr)
	}

	if err != nil {
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = err.Error()
	} else {
		assembly.Status.Reason = "assembly created successfully"
	}

	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("Failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyFailed, err)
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
		config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels, make(map[string]string, 0))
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

func (aj *AssemblyJob) handleDelete(assembly *corev1.Assembly) error {
	if err := aj.sessionOK(assembly.Id, v1.ActionDeploy); err != nil {
		return sessionErr
	}
	var err error
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		err = aj.containerRemove(assembly)
	case strings.Contains(pr, "machine"):
		err = aj.machineRemove(assembly, false)
	case strings.Contains(pr, "blockchain"):
		err = fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("unknown provision type (%s)", pr)
	}

	if err != nil {
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Message = "failed to delete machine"
		assembly.Status.Reason = err.Error()
	} else {
		assembly.Status.Phase = corev1.AssemblyDestroyed
		assembly.Status.Message = "delete machine succeeded"
	}

	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyFailed, err)
	}
	return nil // aj.removeAssemblyAPI(assembly.Id)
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
