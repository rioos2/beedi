/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs/vnet"
	probe "gitlab.com/rioos/beedi/pkg/nodelet/prober"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riostatus "gitlab.com/rioos/beedi/pkg/nodelet/status"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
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

	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner

	volumePluginMgr vol.VolumePluginMgr

	nodeID string

	nodeIP string

	nodePort int32

	portMgr vnet.PortManager

	vnetMgr vnet.VnetManager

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

	assemblyManager rioassembly.Manager

	statusManager riostatus.Manager

	probeManager probe.Manager

	syncHandler func(afKey string) error

	assemblyLister corelisters.AssemblyLister

	assemblyListerSynced cache.InformerSyncedMap

	assemblyQueue workqueue.RateLimitingInterface
}

func NewAssemblyJob(
	secretName string,
	aranClient clientset.Interface,
	runtimes map[rioruntime.Virtualization]rioruntime.Provisioner,
	bridgeMgr *bridge.BridgeManager,
	port int32,
	assemblyManager rioassembly.Manager,
	statusManager riostatus.Manager,
	probeManager probe.Manager,
	assemblyInformer coreinformers.AssemblyInformer,
) jobs.JobInterface {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})
	eventRecorder := eventBroadcaster.NewRecorder(api.Scheme, corev1.EventSource{Component: "assembly-job"})

	glog.V(4).Infof("Initializing  assembly job controller")

	aj := &AssemblyJob{
		queue:            assemblyJob,
		aranClient:       aranClient,
		runtimes:         runtimes,
		portMgr:          vnet.NewPortAllocator(utilnet.PortRange{Base: 5900, Size: 255}, aranClient),
		vnetMgr:          vnet.NewVirtualNetworkAllocator(aranClient, "", bridgeMgr, statusManager),
		bridgeMgr:        bridgeMgr,
		processQueue:     make(map[string]v1.ActionType, 0),
		instanceIDs:      make(map[string]string, 0),
		globalGlupSecret: secretName,
		eventRecorder:    eventRecorder,
		nodePort:         port,
		assemblyManager:  assemblyManager,
		statusManager:    statusManager,
		probeManager:     probeManager,
		assemblyQueue:    workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "assemblyjob-manager"),
	}

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    aj.enqueueAssembly,
		UpdateFunc: aj.updateAssemblys,
		DeleteFunc: aj.enqueueAssembly,
	})
	aj.assemblyLister = assemblyInformer.Lister()
	aj.assemblyListerSynced = map[string]cache.InformerSynced{
		"assembly": assemblyInformer.Informer().HasSynced,
	}
	aj.actionHandlers = map[v1.ActionType]handlerFunc{
		v1.ActionDeploy:         aj.handleDeploy,
		v1.ActionDelete:         aj.handleDelete,
		v1.ActionReleaseCompute: aj.handleReleaseCompute,
		v1.ActionScaleUp:        aj.handleResizeResources,
		v1.ActionScaleDown:      aj.handleResizeResources,
	}
	aj.syncHandler = aj.syncAssembly
	return aj
}

var actionStatusMap = map[v1.ActionType]corev1.AssemblyPhase{
	v1.ActionStop:      corev1.AssemblyStopped,
	v1.ActionRestart:   corev1.AssemblyRunning,
	v1.ActionStart:     corev1.AssemblyRunning,
	v1.ActionForceStop: corev1.AssemblyStopped,
}

func (aj *AssemblyJob) updateAssemblys(old, cur interface{}) {
	aj.enqueueAssembly(cur)
}

func (aj *AssemblyJob) enqueueAssembly(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}
	aj.assemblyQueue.Add(key)
}

func (aj *AssemblyJob) syncAssembly(key string) error {
	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing assembly %q (%v)", key, time.Now().Sub(startTime))
	}()

	account, name, err := cache.SplitMetaCacheKey(key)
	if err != nil {
		return err
	}
	assembly, err := aj.assemblyLister.Assemblys(account).Get(name)
	if errors.IsNotFound(err) {
		glog.V(4).Infof("Assembly (%v) has been deleted", key)
		return nil
	}
	if err != nil {
		return err
	}
	aj.statusManager.SetAssemblyStatus(assembly, assembly.Status)
	aj.assemblyManager.UpdateAssembly(assembly)
	return nil
}

// Run begins watching and syncing.
func (aj *AssemblyJob) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	workers := 1
	defer utilruntime.HandleCrash()

	if !controller.WaitForCacheSyncMap("assembly-worker", stopCh, aj.assemblyListerSynced) {
		return
	}

	glog.Infof("Starting Assembly watch Job for the node (%s)", nodeID)

	defer glog.Infof("Shutting down Assembly Job")

	aj.nodeID = nodeID
	aj.nodeIP = nodeIP

	aj.vnetMgr.SetNodeID(nodeID)
	//watch channel and if any data received then send to worker

	glog.Infof("Starting assembly job workers [%d] ", workers)
	go wait.Until(aj.worker, time.Second, stopCh)
	glog.Infof("Assembly job works [%d] OK", workers)

	go wait.Until(aj.syncJob, time.Second, stopCh)

	<-stopCh
}

func (aj *AssemblyJob) worker() {
	for aj.processNextWorkItem() {
	}
}

func (aj *AssemblyJob) processNextWorkItem() bool {
	key, quit := aj.assemblyQueue.Get()
	if quit {
		return false
	}
	defer aj.assemblyQueue.Done(key)

	err := aj.syncHandler(key.(string))
	if err == nil {
		aj.assemblyQueue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Failed to sync assembly (%s) err: %v", key, err))
	aj.assemblyQueue.AddRateLimited(key)

	return true
}

func (aj *AssemblyJob) syncJob() {
	for updates := range aj.queue {
		glog.V(4).Infof("Assembly worker (%s) received [%d] jobs ", aj.nodeID, len(updates.Jobs))
		for _, job := range updates.Jobs {
			aj.eventRecorder.Eventf(job, nil, corev1.EventTypeNormal, events.NewJobReceived, "Job received (%s) for action (%s)", job.Id, job.Spec.Action)
			glog.V(4).Infof("Assembly worker receives a job(%s) Group (%v) with action (%v)", job.Id, job.Spec.Group, job.Spec.Action)
			switch {
			case job.Status.Phase == v1.JobPending || job.Status.Phase == v1.JobInitializing:
				go aj.serve(job)
			default:
				glog.V(4).Infof("unable to process job phase %s/ %v ", job.Id, job.Status.Phase)
			}
		}
		glog.V(4).Infof("Assembly worker sent serve request OK jobs ")
	}
}

func (aj *AssemblyJob) FindPluginByType(virt rioruntime.Virtualization) (rioruntime.Provisioner, error) {
	if runtime, found := aj.runtimes[virt]; found {
		return runtime, nil
	}
	return nil, fmt.Errorf("Could not find %v virtualization server or not registers ", virt)
}

func (aj *AssemblyJob) ProvisionableMachine() (rioruntime.Machines, error) {
	runtime, err := aj.FindPluginByType(rioruntime.DIGITALCLOUD)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.Machines); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("Could not convert to machine runtime")
}

func (aj *AssemblyJob) SyncJobs(job nodetypes.JobUpdate) {
	glog.V(4).Infof("assemblyJob controller received %d jobs", len(job.Jobs))
	assemblyJob <- job
}

func (aj *AssemblyJob) ReSyncJobs(updates nodetypes.JobUpdate) error {
	glog.V(4).Infof("assemblyJob controller received sync %d jobs", len(updates.Jobs))
	for _, job := range updates.Jobs {
		var err error
		aj.eventRecorder.Eventf(job, nil, corev1.EventTypeNormal, events.NewJobReceived, "Job resync (%s) for action (%s)", job.Id, job.Spec.Action)
		if err = aj.handleJob(job); err != nil {
			return err
		}
	}
	return nil
}

func (aj *AssemblyJob) handleJob(job *v1.Job) error {
	name, _ := job.GetOwnerName()
	action := job.Spec.Action
	glog.V(4).Infof("Going to serve the job (%s) given to me with reference (%s)", job.Name, name)
	assembly, err := aj.assemblyLister.Assemblys(job.ObjectMeta.Account).Get(name)
	if err != nil {
		glog.V(4).Infof("Failed to get assembly (%s) from api server : %v", name, err)
		return err
	}

	switch action {
	case v1.ActionDeploy, v1.ActionDelete, v1.ActionScaleUp, v1.ActionScaleDown:
		fn := aj.actionHandlers[action]
		return fn(assembly)
	case v1.ActionStop, v1.ActionStart, v1.ActionRestart:
		return aj.handleLifecycle(assembly, action)
	default:
		return fmt.Errorf("Unsupported on process assembly(%v) job (%v) action (%v)", name, job.Id, action)
	}

	return nil
}

func (aj *AssemblyJob) serve(job *v1.Job) {
	var err error
	name, _ := job.GetOwnerName()
	action := job.Spec.Action
	glog.V(4).Infof("Going to serve the job (%s) given to me with reference (%s)", job.Name, name)
	assembly, err := aj.assemblyLister.Assemblys(job.ObjectMeta.Account).Get(name)
	if err != nil {
		glog.V(4).Infof("Failed to get assembly (%s) from api server : %v", name, err)
		return
	}

	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.BluePrintReady,
	}

	ok, reason := assembly.ValidateAssemblyBluePrint()
	if !ok {
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = corev1.BluePrintFailReason
		assembly.Status.Message = reason
		cond.Status = corev1.ConditionFalse
		cond.Reason = corev1.BluePrintFailReason
		cond.Message = reason
		job.Status.Phase = v1.JobFailed
		job.Status.Reason = corev1.BluePrintFailReason
		job.Status.Message = reason
	} else {
		cond.Status = corev1.ConditionTrue
		cond.Reason = corev1.BluePrintReadyReason
		job.Status.Phase = v1.JobInitializing
	}

	if err := aj.updateJobStatus(job); err != nil {
		glog.V(4).Infof("Failed update job (%s) from informer chache : %v", job.Id, err)
	}

	aj.updateAssemblyStatus(assembly, cond)

	if !ok {
		return
	}

	switch action {
	case v1.ActionDeploy, v1.ActionDelete, v1.ActionScaleUp, v1.ActionScaleDown:
		fn := aj.actionHandlers[action]
		err = fn(assembly)
	case v1.ActionStop, v1.ActionStart, v1.ActionRestart:
		err = aj.handleLifecycle(assembly, action)
	default:
		glog.V(4).Infof("Unsupported on process assembly(%v) job (%v) action (%v)", name, job.Id, action)
	}

	if err == sessionErr {
		return
	}

	if err != nil {
		job.Status.Phase = v1.JobFailed
		job.Status.Reason = err.Error()
		glog.V(4).Infof("error on process assembly(%v) job (%v) action (%v) : ERROR : %v", name, job.Id, action, err)
	} else {
		job.Status.Phase = v1.JobDone
		aj.assemblyManager.UpdateAssembly(assembly)
		// aj.statusManager.SetAssemblyStatus(assembly, assembly.Status)
		// aj.probeManager.AddAssembly(assembly)
		// aj.probeManager.UpdateAssemblyStatus(assembly, assembly.Status)
		// aj.updateAssemblyStatus(assembly, nil)
	}

	if err := aj.updateJobStatus(job); err != nil {
		glog.V(4).Infof("Failed update job (%s) from informer chache : %v", job.Id, err)
	}

	if assembly.DeletedAt != "" && assembly.Status.Phase == corev1.AssemblyDestroyed {
		aj.assemblyManager.DeleteAssembly(assembly)
		aj.statusManager.TerminateAssembly(assembly)
		// aj.probeManager.RemoveAssembly(assembly)
		// remove assembly id from cache
	}
}

func (aj *AssemblyJob) getAssembly(id string) (*corev1.Assembly, error) {
	return aj.aranClient.CoreV1().Assemblys().Get(id, metav1.GetOptions{})
}

func (aj *AssemblyJob) updateJobStatus(job *v1.Job) error {
	_, err := aj.aranClient.JobV1().Jobs().UpdateStatus(job)
	if err != nil {
		return err
	}
	return nil
}

func (v *AssemblyJob) updateAssembly(assembly *corev1.Assembly) error {
	clonedAsm, err := converter.CloneUpdateAssembly(assembly)
	if err != nil {
		glog.Infof("Unable to clone image for update")
	}
	asmjon, err := json.Marshal(clonedAsm)
	if err != nil {
		glog.V(4).Infof("[Nodelet] assembly  json full update  err %s", err.Error())
	} else {
		glog.V(4).Infof("[Nodelet] assembly  json full update OK  %s", string(asmjon))
	}
	glog.V(4).Infof("[AssemblyJob] assembly update metadata   : %v", clonedAsm.Metadata)
	resp, err := v.aranClient.CoreV1().Assemblys().Update(clonedAsm)
	glog.V(4).Infof("Update response assembly  (%#v)", resp)
	return err
}

func (v *AssemblyJob) createVolume(volume *corev1.Volume) (*corev1.Volume, error) {
	return v.aranClient.CoreV1().Volumes().Create(volume)
}

func (v *AssemblyJob) getCephCredentials(spool *sv1.StoragePool) (map[string]string, error) {
	storageArgs := make(map[string]string, 0)

	storage, err := v.getStorage(spool.ConnectorId)
	if err != nil {
		return nil, err
	}

	storageArgs[sv1.RioosCephPoolName] = spool.Parameters[sv1.RioosCephPoolName]
	storageArgs[sv1.RioOSCephClusterUUID] = spool.Parameters[sv1.RioOSCephClusterUUID]
	storageArgs[sv1.RioosCephUser] = "libvirt"
	storageArgs[sv1.RioosCephMonitorIP] = storage.Parameters[sv1.RioosCephMonitorIP]
	storageArgs[sv1.RioosCephMonitorPort] = storage.Parameters[sv1.RioosCephMonitorPort]

	return storageArgs, nil
}

func (v *AssemblyJob) getStoragePool(id string) (*sv1.StoragePool, error) {
	return v.aranClient.StorageV1().StoragePools().Get(id, metav1.GetOptions{})
}

func (v *AssemblyJob) getStorage(id string) (*sv1.Storage, error) {
	return v.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
}

func (v *AssemblyJob) updateAssemblyStatus(assembly *corev1.Assembly, cond *corev1.AssemblyCondition) {
	if cond != nil {
		assembly.Status.UpdateAssemblyCondition(cond)
	}
	v.statusManager.SetAssemblyStatus(assembly, assembly.Status)
}

func (v *AssemblyJob) removeAssemblyAPI(assemblyId string) error {
	return v.aranClient.CoreV1().Assemblys().Delete(assemblyId, &metav1.DeleteOptions{})
}

func (aj *AssemblyJob) getUserAccount(account string) (*corev1.Account, error) {
	return aj.aranClient.CoreV1().Accounts().Get(account, metav1.GetOptions{})
}

func (aj *AssemblyJob) sessionOK(id string, action v1.ActionType) error {
	if act, ok := aj.processQueue[id]; ok && act == action {
		fmt.Printf("Cannot process assembly action before time interval")
		return fmt.Errorf("Cannot process assembly action before time interval")
	}
	aj.processQueue[id] = action
	return nil
}

func (aj *AssemblyJob) handleDeploy(assembly *corev1.Assembly) error {
	if err := aj.sessionOK(assembly.Id, v1.ActionDeploy); err != nil {
		return sessionErr
	}
	msg := fmt.Sprintf("Assembly (%s) initializing deployment process on node(%s)", assembly.Name, aj.nodeID)
	glog.V(4).Infof(msg)
	assembly.Status.Phase = corev1.AssemblyInitializing
	assembly.Status.Message = msg
	aj.updateAssemblyStatus(assembly, nil)
	var err error
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		err = aj.deployAssemblyContainer(assembly)
		assembly.Status.Phase = corev1.AssemblyRunning
	case strings.Contains(pr, apihelpers.DigitalCloud):
		err = aj.deployAssemblyMachine(assembly)
		assembly.Status.Phase = corev1.AssemblyBooting
	case strings.Contains(pr, "template"):
		err = aj.deployBlockchainApplication(assembly)
	default:
		err = fmt.Errorf("Unknown category (%s), supported are [%s]. Refer %s", pr, strings.Join(corev1.PlanCategories, ", "), apihelpers.RioOSDefaultIntallManager)
	}

	if err != nil {
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = "DeploymentFailed"
		assembly.Status.Message = err.Error()
	} else {
		assembly.Status.Reason = "DeploymentCompleted"
	}

	aj.updateAssemblyStatus(assembly, nil)

	return err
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
		return fmt.Errorf("Not yet implemented")
	case strings.Contains(pr, apihelpers.DigitalCloud):
		netLabels := make([]rioruntime.Network, 0)
		config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels, make(map[string]string, 0))
		if err != nil {
			return err
		}
		return provisioner.DeleteMachine(config)
	default:
		// TODO add refer link
		err = fmt.Errorf("Unknown category (%s), supported are [%s]. Refer %s", pr, strings.Join(corev1.PlanCategories, ", "), apihelpers.RioOSDefaultIntallManager)
	}

	return nil
}

func (aj *AssemblyJob) handleResizeResources(assembly *corev1.Assembly) error {
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		return fmt.Errorf("Not yet implemented")
	case strings.Contains(pr, apihelpers.DigitalCloud):
		return aj.machineResize(assembly)
	case strings.Contains(pr, "blockchain"):
		return fmt.Errorf("Not yet implemented")
	default:
		return fmt.Errorf("Unknown category (%s), supported are [%s]. Refer %s", pr, strings.Join(corev1.PlanCategories, ", "), apihelpers.RioOSDefaultIntallManager)
	}
	return nil
}

func (aj *AssemblyJob) handleDelete(assembly *corev1.Assembly) error {
	if err := aj.sessionOK(assembly.Id, v1.ActionDelete); err != nil {
		return sessionErr
	}
	glog.V(4).Infof("Start deleting assembly (%s)", assembly.Name)
	var err error
	pr := assembly.ProvisionerType()

	switch {
	case strings.Contains(pr, "container"):
		err = aj.containerRemove(assembly)
	case strings.Contains(pr, apihelpers.DigitalCloud):
		err = aj.machineRemove(assembly, false)
	case strings.Contains(pr, "blockchain"):
		err = fmt.Errorf("Not yet implemented")
	default:
		err = fmt.Errorf("Unknown category (%s), supported are [%s]. Refer %s", pr, strings.Join(corev1.PlanCategories, ", "), apihelpers.RioOSDefaultIntallManager)
	}

	if err != nil {
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Message = "Failed to delete machine"
		assembly.Status.Reason = err.Error()
	} else {
		assembly.Status.Phase = corev1.AssemblyDestroyed
		assembly.Status.Reason = "TerminationCompleted"
		assembly.Status.Message = "Delete machine succeeded"
	}
	assembly.Status.RemoveCondition(corev1.DeleteInProgress)
	aj.updateAssemblyStatus(assembly, nil)
	return nil // aj.removeAssemblyAPI(assembly.Id)
}

func (aj *AssemblyJob) handleLifecycle(assembly *corev1.Assembly, action v1.ActionType) error {
	pr := assembly.ProvisionerType()
	switch {
	case strings.Contains(pr, "container"):
		return aj.containerLifeCycle(assembly, action)
	case strings.Contains(pr, apihelpers.DigitalCloud):
		return aj.machineLifeCycle(assembly, action)
	case strings.Contains(pr, "blockchain"):
		return fmt.Errorf("Not yet implemented")
	default:
		return fmt.Errorf("Unknown category (%s), supported are [%s]. Refer %s", pr, strings.Join(corev1.PlanCategories, ", "), apihelpers.RioOSDefaultIntallManager)
	}
	return nil
}
