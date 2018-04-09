/* Copyright (c) 2018 Rio Advancement Inc. */

package storlet

import (
	"fmt"
	"time"
	"strings"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	jobinformers "gitlab.com/rioos/beedi/pkg/client/informers/job/v1"
	corev1listers "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	jobv1listers "gitlab.com/rioos/beedi/pkg/client/listers/job/v1"

	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	imageserver "gitlab.com/rioos/beedi/pkg/imagemanager"
	libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

// JobManager is responsible for synchronizing jobs objects stored
// in the system with actual launchable VM/Container images.
type JobManager struct {
	aranClient clientset.Interface

	// To allow injection of syncJob for testing.
	syncHandler func(key string) error

	imageManager imageserver.ImageManager

	// A TTLCache of job creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of plans, populated by the shared informer passed to JobManager
	jobLister jobv1listers.JobLister
	// planListerSynced returns true if the plan store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	jobListerSynced cache.InformerSynced

	// A store of plans, populated by the shared informer passed to JobManager
	planLister corev1listers.PlanLister
	// planListerSynced returns true if the plan store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	planListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr vol.VolumePluginMgr

	apiStorageConnectorIds map[sv1.StorageType]string

	hostIP string
}

// NewJobManager configures a replica set controller with the specified event recorder
func NewJobManager(
	jobInformer jobinformers.JobInformer,
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	dockerClient libdocker.Interface,
	hostIP string,
	tempImageStore string) (*JobManager, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("storlet_job_manager", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&coreclient.EventSinkImpl{Interface: coreclient.New(aranClient.Core().RESTClient()).Events("")})
	imageManager, err := imageserver.NewImageServer(
		aranClient,
		volumePlugins,
		dockerClient,
		tempImageStore,
	)
	if err != nil {
		return nil, err
	}
	sp := &JobManager{
		aranClient:   aranClient,
		hostIP:       hostIP,
		imageManager: imageManager,
		// expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "storlet_job"),
	}

	jobInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    sp.enqueueJob,
		UpdateFunc: sp.updateJob,
		DeleteFunc: sp.enqueueJob,
	})
	sp.jobLister = jobInformer.Lister()
	sp.jobListerSynced = jobInformer.Informer().HasSynced

	sp.syncHandler = sp.syncStorageJob
	// sp.init()
	return sp, nil
}

// Run begins watching and syncing.
func (jb *JobManager) Run(stopCh <-chan struct{}) {
	glog.V(4).Infof("starting storage pool manager...")
	defer utilruntime.HandleCrash()
	defer jb.queue.ShutDown()
	defer glog.Infof("Shutting down  storagepool controller")

	glog.Infof("Starting storage pool server")
	// wait for some time to register update
	time.Sleep(5 * time.Second)

	if !WaitForCacheSync("storagejob", stopCh, jb.jobListerSynced) {
		return
	}

	go wait.Until(jb.worker, 0, stopCh)

	<-stopCh
}

func (jb *JobManager) IsValidStorageJob(job *jobv1.Job) error {
	var err []string
  if job.Status.Phase != jobv1.JobPending {
		err = append(err , fmt.Sprintf("wrong state (%v) to sync", job.Status.Phase))
	}
	if !containsValue(jb.apiStorageConnectorIds, job.Spec.NodeID) {
		err = append(err , fmt.Sprintf("job does not belongs this storlet connectors [%v]", jb.apiStorageConnectorIds))
	}

	if !job.IsValid() {
		err = append(err , "job data invalid")
	}
	if len(err) > 0 {
		return fmt.Errorf("%v",strings.Join(err, "; "))
	}
	return nil
}

func (jb *JobManager) syncStorageJob(key string) error {
	glog.V(4).Infof("Sync storage job  (%s) for storage job manager", key)
	job, err := jb.jobLister.Get(key)
	if err != nil {
		return err
	}

	if err := jb.IsValidStorageJob(job); err != nil {
		glog.V(4).Infof("Sync storlet job (%s) skip for invalid job [%v]", job.Name, err )
		return nil
	}

	err = jb.handleJob(job)

	if err != nil {
		job.Status.Phase = jobv1.JobFailed
		job.Status.Reason = err.Error()
		ownerId, _ := job.Ref()
		glog.V(4).Infof("Error on process planjob (%v) job (%v) action (%v) : ERROR : %v", ownerId, job.Id, job.Spec.Action, err)
	} else {
		job.Status.Phase = jobv1.JobDone
	}

	if err := jb.updateJobStatus(job); err != nil {
		glog.V(4).Infof("Failed update job (%s) from informer chache : %v", job.Id, err)
	}
	return nil
}

func (jm *JobManager) updateJobStatus(job *jobv1.Job) error {
	_, err := jm.aranClient.JobV1().Jobs().UpdateStatus(job)
	return err
}

func (jb *JobManager) handleJob(job *jobv1.Job) error {
	owner := job.GetOwnerReference("PlanFactory")
	if owner == nil {
		_, kind := job.Ref()
		return fmt.Errorf("Unsupported job owner kind %s for storlet, supported jobs [%v]. Refer %s ", kind, jobv1.StorletGroups, apihelpers.RioOSAdminReferenceURL)
	}
	return jb.handlePlanJob(job.NodeID(), owner.UID)
}

func (jb *JobManager) handlePlanJob(connectorID, targetRef string) error {
	plan, err := jb.getPlan(targetRef)
	if err != nil {
		return err
	}

	if plan.IsPhaseTrue(corev1.PlanJobInitialized) && !plan.IsConditionTrue(corev1.PlanImageReady) {
		img := &imageserver.ImageCreateRequest{
			Plan:    plan,
			Secrets: []corev1.Secret{},
		}
		err = jb.imageManager.CreateImage(img)
		return err
	}
	glog.V(4).Infof("skip plan process job %s/%s", plan.ImageName(), plan.Id)
	return nil
}

func (jb *JobManager) isStoragePoolCreated(stgPool *sv1.StoragePool) bool {
	for _, cond := range stgPool.Status.Conditions {
		if cond.Type == sv1.DiskClusterReady && cond.Status == sv1.ConditionTrue {
			return true
		}
	}
	return false
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (jb *JobManager) enqueueJob(obj interface{}) {
	if sp, ok := obj.(*jobv1.Job); ok && sp.IsValid() {
		jb.queue.Add(sp.Name)
	} else {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v", obj))
		return
	}

}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (jb *JobManager) worker() {
	if len(jb.apiStorageConnectorIds) == 0 {
		glog.V(4).Infof("Wait until storage connector cache sync")
		return
	}
	for jb.processNextWorkItem() {
	}
}

func (jb *JobManager) processNextWorkItem() bool {
	key, quit := jb.queue.Get()
	if quit {
		return false
	}
	defer jb.queue.Done(key)

	err := jb.syncHandler(key.(string))
	jb.handleErr(err, key)

	return true
}

func (jb *JobManager) handleErr(err error, key interface{}) {
	if err == nil {
		jb.queue.Forget(key)
		return
	}

	if jb.queue.NumRequeues(key) < maxRetries {
		glog.V(2).Infof("Error syncing deployment %v: %v", key, err)
		jb.queue.AddRateLimited(key)
		return
	}

	utilruntime.HandleError(err)
	glog.V(2).Infof("Dropping deployment %q out of the queue: %v", key, err)
	jb.queue.Forget(key)
}

// callback when RS is updated
func (jb *JobManager) updateJob(old, cur interface{}) {
	jb.enqueueJob(cur)
}

func (jb *JobManager) GetStorageId(stype sv1.StorageType) string {
	return jb.getStorageId(stype)
}

func (jb *JobManager) SetStorageId(stype sv1.StorageType, id string) {
	if jb.apiStorageConnectorIds == nil {
		jb.apiStorageConnectorIds = make(map[sv1.StorageType]string, 0)
	}
	if oldid := jb.getStorageId(stype); oldid != "" {
		glog.V(4).Infof("Storage plugin %q was registered more than once", stype)
	}
	jb.apiStorageConnectorIds[stype] = id
}

func (jb *JobManager) getStorageId(stype sv1.StorageType) string {
	if id, found := jb.apiStorageConnectorIds[stype]; found {
		return id
	}
	glog.V(4).Infof("storage plugin %q was not registered yet", stype)
	return ""
}

func (jb *JobManager) getPlan(id string) (*corev1.PlanFactory, error) {
	return jb.aranClient.CoreV1().Plans().Get(id, metav1.GetOptions{})
}

func (jb *JobManager) updatePlanStatus(plan *corev1.PlanFactory) error {
	_, err := jb.aranClient.CoreV1().Plans().UpdateStatus(plan)
	return err
}

func (jb *JobManager) getStorage(id string) (*sv1.Storage, error) {
	storage, err := jb.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return storage, nil
}

func (jb *JobManager) getStoragePools(scid string) (*sv1.StoragePoolList, error) {
	return jb.aranClient.StorageV1().StoragePools().List(scid)
}
