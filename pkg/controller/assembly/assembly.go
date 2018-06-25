// Copyright (c) 2018 Rio Advancement Inc.

package assembly

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	helpers "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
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

type stateHandler func(assembly *corev1.Assembly) error

type AssemblyController struct {
	aranClient           clientset.Interface
	burstReplicas        int
	syncHandler          func(afKey string) error
	eventRecorder        record.EventRecorder
	assemblyLister       corelisters.AssemblyLister
	assemblyListerSynced cache.InformerSyncedMap
	queue                workqueue.RateLimitingInterface
	// A TTLCache of assembly creates/deletes each rc expects to see.
	assemblyHandlers map[corev1.AssemblyPhase]stateHandler
	expectations     *controller.UIDTrackingControllerExpectations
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
		eventRecorder: eventBroadcaster.NewRecorder(api.Scheme, corev1.EventSource{Component: "assembly-controller"}),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "assembly-controller"),
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
	}

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    as.enqueueAssembly,
		UpdateFunc: as.updateAssembly,
		DeleteFunc: as.enqueueAssembly,
	})
	as.assemblyLister = assemblyInformer.Lister()
	as.assemblyListerSynced = map[string]cache.InformerSynced{
		"assembly": assemblyInformer.Informer().HasSynced,
	}
	as.syncHandler = as.syncAssembly
	as.init()
	return as
}

func (as *AssemblyController) init() {
	as.assemblyHandlers = map[corev1.AssemblyPhase]stateHandler{
		corev1.AssemblyFailed:       as.handleFailure,
		corev1.AssemblyBooting:      as.handleCreation,
		corev1.AssemblyPending:      as.handleCreation,
		corev1.AssemblyScheduled:    as.handleCreation,
		corev1.AssemblyStop:         as.handleLifecycle,
		corev1.AssemblyReboot:       as.handleLifecycle,
		corev1.AssemblyStart:        as.handleLifecycle,
		corev1.AssemblyForceStop:    as.handleLifecycle,
		corev1.AssemblyInitializing: as.handleCreation,
		corev1.AssemblyInitialized:  as.handleCreation,
		corev1.AssemblyRunning:      as.handleCreation,
		corev1.AssemblyAwaitPending: as.handleCreation,
	}
}

// Run begins watching and syncing.
func (as *AssemblyController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer as.queue.ShutDown()

	glog.Infof("Starting assembly controller")
	defer glog.Infof("Shutting down assembly Controller")

	if !controller.WaitForCacheSyncMap("assembly", stopCh, as.assemblyListerSynced) {
		return
	}

	glog.Infof("Starting assembly controller workers [%d] ", workers)
	for i := 0; i < workers; i++ {
		go wait.Until(as.worker, time.Second, stopCh)
	}
	glog.Infof("Starting assembly controller works [%d] OK", workers)

	<-stopCh
}

func (as *AssemblyController) updateAssembly(old, cur interface{}) {
	as.enqueueAssembly(cur)
}

func (as *AssemblyController) enqueueAssembly(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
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

	utilruntime.HandleError(fmt.Errorf("Failed to sync assembly (%s) err: %v", key, err))
	as.queue.AddRateLimited(key)

	return true
}

func (as *AssemblyController) syncAssembly(key string) error {
	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing assembly %q (%v)", key, time.Now().Sub(startTime))
	}()

	account, name, err := cache.SplitMetaCacheKey(key)
	if err != nil {
		return err
	}
	assembly, err := as.assemblyLister.Assemblys(account).Get(name)
	if errors.IsNotFound(err) {
		glog.V(4).Infof("Assembly (%v) has been deleted", key)
		return nil
	}
	if err != nil {
		return err
	}

	if assembly.Status.Phase == corev1.AssemblyDestroyed {
		as.expectations.DeletionObserved(key, controller.AssemblyKey(assembly))
		return nil
	}
	rsNeedsSync := as.expectations.SatisfiedExpectations(key)
	if rsNeedsSync && assembly.DeletedAt != "" {
		return as.syncStatusDeletion(assembly, key)
	}
	return as.manageAssembly(assembly)
}

func (as *AssemblyController) createVolume(assembly *corev1.Assembly) error {

	plan := assembly.GetPlan()
	for _, volume := range plan.Volumes {
		if volume.Mount.MountPath != "" {
			volumeData, err := as.volume(assembly, volume)
			if err != nil {
				return err
			}
			vol, err := as.aranClient.CoreV1().Volumes().Create(volumeData)
			if err != nil {
				return err
			}
			glog.V(4).Info("%s volume successfully created", vol.Name)
		}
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
	} else {
		assembly.Status.Phase = corev1.AssemblyPending
		assembly.Status.Reason = "volume checking completed"
		cond.Status = corev1.ConditionTrue
		cond.Reason = corev1.BluePrintReadyReason
	}
	as.updateAssemblyStatus(assembly, cond)

	return nil
}

func (as *AssemblyController) handleLifecycle(assembly *corev1.Assembly) error {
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
	}
	return as.allocateJob(assembly, action)
}

func (as *AssemblyController) volume(assembly *corev1.Assembly, volume corev1.StatefulVolumes) (*corev1.Volume, error) {
	block := true
	vol := &corev1.Volume{
		ObjectMeta: helpers.FormObjectMeta(assembly, assembly.Id, helpers.ConcatRandonString(assembly.Name, 3)),
		TypeMeta:   helpers.TypeMeta(corev1.Volume{}),
	}
	vol.HostPath = volume.Volume.HostPath
	vol.Target = volume.Mount.MountPath
	vol.VolumeSource = corev1.VolumeSource{}

	if volume.VolumeSettingsMap.Uri != "" {

		dir, file := filepath.Split(volume.Mount.MountPath)

		vol.SettingMap = &corev1.SettingMapVolumeSource{
			LocalObjectReference: corev1.LocalObjectReference{
				Name: volume.VolumeSettingsMap.Uid,
			},
			Items: []corev1.KeyToPath{{
				Key:  file,
				Path: dir,
			}},
		}
	}

	vol.ObjectMeta.Labels = map[string]string{corev1.RioosStorageInternalDevice: corev1.Device(volume.Mount.MountPath)}

	region := assembly.Region()
	dc, err := as.getDatacenter(region)
	if err != nil {
		return nil, err
	}
	storageId := dc.Storage
	storage, err := as.getStorage(storageId)
	if err != nil {
		return nil, err
	}

	if storage.Type == sv1.LOCAL {
		vol.VolumeSource.HostPath = &corev1.HostPathVolumeSource{
			Path: volume.Mount.MountPath,
		}
	}

	if storage.Type == sv1.NFS {
		vol.NFS = &corev1.NFSVolumeSource{
			Server:   storage.HostIP,
			Path:     volume.Mount.MountPath,
			ReadOnly: true,
		}
	}

	if !as.isStorageConnectorReady(storage) {
		return nil, fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

	stgPool, err := as.filerStoragePools(storageId, assembly.Storage(), storage.Type)
	if err != nil {
		return nil, err
	}

	allOwner := []metav1.OwnerReference{}

	assemblyOwner := metav1.OwnerReference{
		APIVersion:         assembly.APIVersion,
		Kind:               assembly.Kind,
		UID:                assembly.Id,
		Name:               assembly.Name,
		BlockOwnerDeletion: &block,
	}

	storageOwner := metav1.OwnerReference{
		APIVersion:         assembly.APIVersion,
		Kind:               assembly.Kind,
		UID:                storageId,
		Name:               storage.Name,
		BlockOwnerDeletion: &block,
	}

	storagePoolOwner := metav1.OwnerReference{
		APIVersion:         assembly.APIVersion,
		Kind:               assembly.Kind,
		UID:                stgPool.Id,
		Name:               stgPool.Name,
		BlockOwnerDeletion: &block,
	}

	allOwner = append(vol.ObjectMeta.OwnerReferences, assemblyOwner, storageOwner, storagePoolOwner)

	vol.ObjectMeta.OwnerReferences = allOwner

	vol.Status = corev1.VolumeStatus{
		Phase:      corev1.VolumeReady,
		Conditions: []corev1.VolumeCondition{},
	}
	return vol, nil
}

// manageAssembly checks and updates phase lifecycle for the given assembly.
func (as *AssemblyController) manageAssembly(assembly *corev1.Assembly) error {
	fn, found := as.assemblyHandlers[assembly.Status.Phase]
	if !found {
		glog.V(1).Infof("Unknown assembly phase state(%v). Redirecting to handle this failure.", assembly.Status.Phase)
		return as.handleFailure(assembly)
	}
	return fn(assembly)
}

// Nothing to handle here
func (as *AssemblyController) handleCreation(assembly *corev1.Assembly) error {

	if assembly.Status.Phase == corev1.AssemblyAwaitPending {
		if err := as.createVolume(assembly); err != nil {
			return err
		}
	}

	if assembly.Status.Phase == corev1.AssemblyInitializing ||
		assembly.Status.Phase == corev1.AssemblyPending {
	}

	if assembly.Status.Phase == corev1.AssemblyInitialized {
		// Nothing to handle here
	}

	if assembly.Status.Phase == corev1.AssemblyScheduled {
		// Nothing to handle here
	}

	if assembly.Status.Phase == corev1.AssemblyBooting {
		// Nothing to handle here
	}

	if assembly.Status.Phase == corev1.AssemblyRunning {
		// Nothing to handle here
	}
	return nil
}

func (as *AssemblyController) handleFailure(assembly *corev1.Assembly) error {
	var needToDeploy, needToschedule, needToreboot bool
	var err error
	if assembly.DeletedAt == "" {
		needToschedule, needToDeploy, needToreboot, err = as.manageConditions(assembly)
		if err != nil {
			return err
		}
	}

	if needToDeploy {
		if err := as.redeploy(assembly); err != nil {
			glog.V(4).Infof("Failed to re-deploy assembly (%s) err: %v", assembly.Name, err)
			return err
		}
	}

	if needToschedule {
		if err := as.reschedule(assembly); err != nil {
			glog.V(4).Infof("Failed to re-schedule assembly (%s) err: %v", assembly.Name, err)
			return err
		}
	}

	if needToreboot {
		if err := as.allocateJob(assembly, jobv1.ActionRestart); err != nil {
			glog.V(4).Infof("Failed to re-boot assembly (%s) err: %v", assembly.Name, err)
			return err
		}
	}

	glog.V(4).Infof("Unable to handle error %s", assembly.Name)
	return nil
}

func (as *AssemblyController) syncStatusDeletion(assembly *corev1.Assembly, key string) error {
	as.expectations.DeleteExpectations(key)

	if as.deletionAvoidSatisfied(assembly) {
		assembly.Status.Phase = corev1.AssemblyDestroyed
		assembly.Status.Reason = corev1.PipelineSkipNoOperationNeed
		return as.updateAssemblyStatus(assembly, nil)
	}
	if !assembly.IsConditionTrue(corev1.DeleteInProgress) {
		cond := &corev1.AssemblyCondition{
			ConditionType: corev1.DeleteInProgress,
			Status:        corev1.ConditionTrue,
			Message:       "Assembly has been deleting",
		}
		if err := as.updateAssemblyStatus(assembly, cond); err != nil {
			glog.V(1).Infof("Failed to update assembly status (%s) err : %v", assembly.Name, err)
		}
		err := as.createNewJob(as.newAssemblyJob(assembly, jobv1.ActionDelete))
		if err != nil {
			assembly.Status.RemoveCondition(corev1.DeleteInProgress)
			as.updateAssemblyStatus(assembly, cond)
			msg := fmt.Sprintf("Failed to create assembly (%s) delete job  err : %v", assembly.Name, err)
			glog.V(1).Infof(msg)
			return fmt.Errorf(msg)
		}
		return err
	}
	return nil
}

func (as *AssemblyController) deletionAvoidSatisfied(assembly *corev1.Assembly) bool {
	return ((assembly.Status.Phase == corev1.AssemblyPending ||
		assembly.Status.Phase == corev1.AssemblyFailed) && assembly.Status.IsConditionEmpty()) ||
		assembly.IsDeploymentConditionsFalse()
}

func (as *AssemblyController) getEventInfo(assembly *corev1.Assembly) (map[string]string, error) {
	account, err := as.aranClient.CoreV1().Accounts().Get(assembly.GetAccount(), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	var labels = map[string]string{
		constants.VERTNAME:   assembly.Name,
		constants.CATEGORY:   assembly.ProvisionerType(),
		constants.IMAGE_NAME: assembly.GetImageName(),
		constants.USERMAIL:   account.Email,
		constants.USERNAME:   fmt.Sprintf("%s %s", account.FirstName, account.LastName),
	}
	return labels, nil
}

// Management of condition have to updated properly at both side controller and server
// once problem solved have to remove/update that condition at server side
func (as *AssemblyController) manageConditions(assembly *corev1.Assembly) (reschedule bool, redeploy bool, reboot bool, err error) {
	// refer deployment document failure condition actions
	status := assembly.Status
	labels := make(map[string]string, 0)
	for _, c := range status.Conditions {
		switch {
		// Check Network OK
		case c.ConditionType == corev1.NetworkAddressReady && c.Status == corev1.ConditionFalse:
			reschedule = true
			return
		case c.ConditionType == corev1.NetworkBridgeReady && c.Status == corev1.ConditionFalse:
			reschedule = true
			return
		case c.ConditionType == corev1.ConnectToAPI && c.Status == corev1.ConditionFalse:
			redeploy = true
			return
		case c.ConditionType == corev1.ErrContainerRedeploy && c.Status == corev1.ConditionFalse:
			redeploy = true
			return
		case c.ConditionType == corev1.ErrContainerNeverRedeploy && c.Status == corev1.ConditionTrue:
			glog.V(4).Infof("Failed to pull images (%s) err: [%v] . Refer <%s>", assembly.GetImageName(), c.Message, apihelpers.RioOSAdminReferenceURL)
			labels, err = as.getEventInfo(assembly)
			if err != nil {
				return
			}
			as.eventRecorder.Eventf(assembly, labels, corev1.EventTypeError, apihelpers.LaunchFailed, "Failed to launch instance (%s), docker authentication failure at selected datacenter (%s) try some other datacenters Refer [%s]: reason (%s) ", assembly.Name, assembly.Region(), apihelpers.RioOSUserReferenceURL, status.Message)
			return
		case c.ConditionType == corev1.ImageNotFound && c.Status == corev1.ConditionTrue:
			glog.V(4).Infof("Could not find image (%s) err: [%v] . Refer <%s>", assembly.GetImageName(), c.Message, apihelpers.RioOSAdminReferenceURL)
			labels, err = as.getEventInfo(assembly)
			if err != nil {
				return
			}
			as.eventRecorder.Eventf(assembly, labels, corev1.EventTypeError, apihelpers.LaunchFailed, "Failed to launch instance (%s) at selected datacenter (%s) try some other datacenters Refer [%s]: reason (%s) ", assembly.Name, assembly.Region(), apihelpers.RioOSUserReferenceURL, status.Message)
			return
		case c.ConditionType == corev1.BluePrintReady && c.Status == corev1.ConditionFalse:
			glog.V(4).Infof("Invalid assembly data (%s) err: [%v] . Refer <%s>", assembly.GetImageName(), c.Message, apihelpers.RioOSAdminReferenceURL)
			labels, err = as.getEventInfo(assembly)
			if err != nil {
				return
			}
			as.eventRecorder.Eventf(assembly, labels, corev1.EventTypeError, apihelpers.LaunchFailed, "Failed to launch instance (%s) invalid data refer [%s]: reason (%s) ", assembly.Name, apihelpers.RioOSUserReferenceURL, status.Message)
			return
		case c.ConditionType == corev1.ImageNotCloned && c.Status == corev1.ConditionTrue:
			redeploy = true
			return
		case c.ConditionType == corev1.AssemblyStorageReady && c.Status == corev1.ConditionFalse:
			redeploy = true
			return
		case c.ConditionType == corev1.HypervisorReady && c.Status == corev1.ConditionFalse:
			redeploy = true
			return
		case c.ConditionType == corev1.AssemblyBootstrapReady && c.Status == corev1.ConditionFalse:
			reboot = true
			return
		case c.ConditionType == corev1.MayBeNotReady && c.Status == corev1.ConditionTrue:
			reboot = true
			return
		}
	}

	if status.Phase == corev1.AssemblyFailed && status.Reason == corev1.InsufficientResource {
		labels, err = as.getEventInfo(assembly)
		if err != nil {
			return
		}
		as.eventRecorder.Eventf(assembly, labels, corev1.EventTypeError, apihelpers.LaunchFailed, "Failed to launch instance (%s) at selected datacenter (%s) try with another datacenters Refer [%s]: reason (%s) ", assembly.Name, assembly.Region(), apihelpers.RioOSUserReferenceURL, status.Reason)
		glog.V(4).Infof("Assembly failed. error [%s]", status.Message)
		return
	}

	if status.Phase == corev1.AssemblyFailed && status.Reason == corev1.NoNodesAvailable {
		labels, err = as.getEventInfo(assembly)
		if err != nil {
			return
		}
		as.eventRecorder.Eventf(assembly, labels, corev1.EventTypeError, apihelpers.LaunchFailed, "Failed to launch instance (%s) at selected datacenter (%s) try with another datacenters Refer [%s]: reason (%s) ", assembly.Name, assembly.Region(), apihelpers.RioOSUserReferenceURL, status.Reason)
		glog.V(4).Infof("Assembly failed. error [%s]", status.Message)
		reschedule = true
		return
	}

	if status.Phase == corev1.AssemblyFailed {
		glog.V(1).Infof("Unknown assembly (%s) phase (%s) reason : [%v]", assembly.Name, status.Phase, status.Reason)
		redeploy = true
		return
	}
	return
}

func assemblyKey(assembly *corev1.Assembly) string {
	return fmt.Sprintf("%v/%v", assembly.GetAccount(), assembly.Name)
}

func (as *AssemblyController) allocateJob(assembly *corev1.Assembly, action jobv1.ActionType) error {
	err := as.createNewJob(as.newAssemblyJob(assembly, action))
	if err != nil {
		glog.V(1).Infof("Failed to create assembly (%s) lifecycle job (%v) err : %v ", assembly.Name, action, err)
	}
	return err
}

func (as *AssemblyController) redeploy(assembly *corev1.Assembly) error {
	err := as.createNewJob(as.newAssemblyJob(assembly, jobv1.ActionDeploy))
	if err != nil {
		glog.V(1).Infof("Failed to create assembly (%s) job (%v) err : %v ", assembly.Name, jobv1.ActionDeploy, err)
	}
	return err
}

func (as *AssemblyController) createNewJob(job *jobv1.Job) error {
	if jjson, err := json.Marshal(job); err == nil {
		glog.V(4).Infof("Attempt to create Job : %s", string(jjson))
	} else {
		return fmt.Errorf("Job data struct invalid err: (%v)", err)
	}
	_, err := as.aranClient.JobV1().Jobs().Create(job)
	return err
}

func (ac *AssemblyController) reschedule(assembly *corev1.Assembly) error {
	assembly.Status.Phase = corev1.AssemblyPending
	assembly.Status.Reason = corev1.FailedReschedule
	assembly.Status.Message = corev1.FailureReschedule

	return ac.updateAssemblyStatus(assembly, nil)
}

func (v *AssemblyController) updateAssemblyStatus(assembly *corev1.Assembly, cond *corev1.AssemblyCondition) error {
	if cond != nil {
		assembly.Status.UpdateAssemblyCondition(cond)
	}
	_, err := v.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}

func (as *AssemblyController) newAssemblyJob(assembly *corev1.Assembly, action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta:   apihelpers.TypeMeta(jobv1.Job{}),
		ObjectMeta: apihelpers.FormObjectMeta(assembly, assembly.Id, apihelpers.ConcatRandonString(assembly.Name, 5)),
		Spec: &jobv1.Spec{
			Group:  jobv1.AssemblyJob,
			Action: action,
			NodeID: assembly.GetNodeID(),
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: fmt.Sprintf("Lifecycle job is initializing for (%s)", assembly.Name),
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}

func (v *AssemblyController) getDatacenter(id string) (*dcv1.Datacenter, error) {
	dcList, err := v.aranClient.DatacenterV1().Datacenters().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, item := range dcList.Items {
		if item.Name == id {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("cloud not find region (%s)", id)
}

func (v *AssemblyController) getStorage(id string) (*sv1.Storage, error) {
	storage, err := v.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return storage, nil
}

func (v *AssemblyController) isStorageConnectorReady(storage *sv1.Storage) bool {
	return strings.ToLower(string(storage.Status.Phase)) == "ready"
}

func (v *AssemblyController) filerStoragePools(storageId, requireSize string, stype sv1.StorageType) (*sv1.StoragePool, error) {
	// filter storage bool based on label support like development team / infra
	stroagePools, err := v.getStoragePools(storageId)
	// temp fix untime error message parsing
	if err != nil && !strings.Contains(err.Error(), "the server could not find the requested resource") {
		return nil, err
	}
	if len(stroagePools.Items) < 1 {
		return nil, fmt.Errorf("storage (%s) doesn't have any pool", storageId)
	}

	for _, item := range stroagePools.Items {
		if v.isStorageAvail(item, requireSize) {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("storage doesn't have sufficient storage")
}

func (v *AssemblyController) getStoragePools(scid string) (*sv1.StoragePoolList, error) {
	return v.aranClient.StorageV1().StoragePools().List(scid)
}

func (v *AssemblyController) isStorageAvail(pool sv1.StoragePool, requireSize string) bool {
	return true
}
