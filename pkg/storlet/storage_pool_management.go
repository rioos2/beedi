/* Copyright (c) 2018 Rio Advancement Inc. */

package storlet

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	storageinformers "gitlab.com/rioos/beedi/pkg/client/informers/storage/v1"
	sv1listers "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	// "gitlab.com/rioos/beedi/pkg/controller"
	coreclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	// "gitlab.com/rioos/beedi/pkg/util/slice"
	"gitlab.com/rioos/beedi/pkg/action"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

const (
	// maxRetries is the number of times a deployment will be retried before it is dropped out of the queue.
	// With the current rate-limiter in use (5ms*2^(maxRetries-1)) the following numbers represent the times
	// a deployment is going to be requeued:
	//
	// 5ms, 10ms, 20ms, 40ms, 80ms, 160ms, 320ms, 640ms, 1.3s, 2.6s, 5.1s, 10.2s, 20.4s, 41s, 82s
	maxRetries = 5
)

// StorletPoolManager is responsible for synchronizing ReplicaSet objects stored
// in the system with available storagepools.
type StorletPoolManager struct {
	aranClient clientset.Interface

	// To allow injection of syncStoragePool for testing.
	syncHandler func(key string) error

	// A TTLCache of storagepool creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of storagepools, populated by the shared informer passed to NewStorletPoolManager
	storagePoolLister sv1listers.StoragePoolLister
	// storagePoolListerSynced returns true if the storagepool store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	storagePoolListerSynced cache.InformerSynced

	tasks map[string][]*action.Action

	processQueue map[string]string

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	statusUpdateFrequency time.Duration

	apiStorageConnectorIds map[sv1.StorageType]string

	hostIP string
}

// NewStorletPoolManager configures a replica set controller with the specified event recorder
func NewStorletPoolManager(
	storagePoolInformer storageinformers.StoragePoolInformer,
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	hostIP string,
	statusUpdateFrequency time.Duration) (*StorletPoolManager, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("storagepool_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&coreclient.EventSinkImpl{Interface: coreclient.New(aranClient.Core().RESTClient()).Events("")})

	sp := &StorletPoolManager{
		aranClient:            aranClient,
		statusUpdateFrequency: statusUpdateFrequency,
		hostIP:                hostIP,
		processQueue:          make(map[string]string, 0),
		// expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "storagepool"),
	}

	if err := sp.volumePluginMgr.InitPlugins(volumePlugins, sp); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for PersistentVolume Controller: %v", err)
	}

	storagePoolInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    sp.enqueueStoragePool,
		UpdateFunc: sp.updateStoragePool,
		DeleteFunc: sp.enqueueStoragePool,
	})
	sp.storagePoolLister = storagePoolInformer.Lister()
	sp.storagePoolListerSynced = storagePoolInformer.Informer().HasSynced

	sp.syncHandler = sp.syncStoragePool
	sp.init()
	return sp, nil
}

// Run begins watching and syncing.
func (spm *StorletPoolManager) Run(stopCh <-chan struct{}) {
	glog.V(4).Infof("starting storage pool manager...")
	defer utilruntime.HandleCrash()
	defer spm.queue.ShutDown()
	defer glog.Infof("Shutting down  storagepool controller")

	glog.Infof("Starting storage pool server")
	// wait for some time to register update
	time.Sleep(5 * time.Second)

	if !WaitForCacheSync("storagepool", stopCh, spm.storagePoolListerSynced) {
		return
	}

	go wait.Until(spm.worker, 0, stopCh)

	go wait.Until(spm.syncStoragePoolStatus, spm.statusUpdateFrequency, wait.NeverStop)

	<-stopCh
}

// callback when RS is updated
func (spm *StorletPoolManager) updateStoragePool(old, cur interface{}) {
	spm.enqueueStoragePool(cur)
}

func (spm *StorletPoolManager) GetStorageId(stype sv1.StorageType) string {
	return spm.apiStorageConnectorIds[stype]
}

func (spm *StorletPoolManager) SetStorageId(stype sv1.StorageType, id string) {
	if spm.apiStorageConnectorIds == nil {
		spm.apiStorageConnectorIds = make(map[sv1.StorageType]string, 0)
	}
	oldid := spm.getStorageId(stype)
	if oldid != "" {
		glog.V(4).Infof("storage plugin %q was registered more than once", stype)
		return
	}
	spm.apiStorageConnectorIds[stype] = id
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (spm *StorletPoolManager) enqueueStoragePool(obj interface{}) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if sp, ok := obj.(*sv1.StoragePool); ok {
		spm.queue.Add(sp.Name)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (spm *StorletPoolManager) enqueueStoragePoolAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	sp.queue.AddAfter(key, after)*/

	if sp, ok := obj.(*sv1.StoragePool); ok {
		spm.queue.AddAfter(sp.Name, after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (spm *StorletPoolManager) worker() {
	if len(spm.apiStorageConnectorIds) == 0 {
		glog.V(4).Infof("wait until storage connector cache sync")
		return
	}
	for spm.processNextWorkItem() {
	}
}

func (dc *StorletPoolManager) processNextWorkItem() bool {
	key, quit := dc.queue.Get()
	if quit {
		return false
	}
	defer dc.queue.Done(key)
	skey := key.(string)
	if _, found := dc.processQueue[skey]; found {
		glog.V(4).Infof("sync storage pool (%s) skip sync in progress", key)
		return true
	}
	dc.processQueue[skey] = "InProgress"
	err := dc.syncHandler(skey)
	dc.handleErr(err, key)

	return true
}

func (dc *StorletPoolManager) handleErr(err error, key interface{}) {
	delete(dc.processQueue, key.(string))
	if err == nil {
		dc.queue.Forget(key)
		return
	}

	if dc.queue.NumRequeues(key) < maxRetries {
		glog.V(2).Infof("Error syncing deployment %v: %v", key, err)
		dc.queue.AddRateLimited(key)
		return
	}

	utilruntime.HandleError(err)
	glog.V(2).Infof("Dropping deployment %q out of the queue: %v", key, err)
	dc.queue.Forget(key)
}

func (spm *StorletPoolManager) syncStoragePoolStatus() {
	if spm.aranClient == nil || len(spm.apiStorageConnectorIds) == 0 {
		return
	}
	tempScs := spm.apiStorageConnectorIds
	for _, scId := range tempScs {
		if err := spm.updateStoragePoolsStatus(scId); err != nil {
			glog.Errorf("Unable to update node status: %v", err)
		}
	}
}

func (spm *StorletPoolManager) updateStoragePoolsStatus(scId string) error {
	var errlist []error
	spoolList, err := spm.getStoragePools(scId)
	if err != nil {
		glog.V(4).Infof("error getting storagepool for the connector %s")
	}
	for _, spool := range spoolList.Items {
		if err = spm.healthStatus(&spool); err != nil {
			errlist = append(errlist, err)
			glog.V(4).Infof("error updating health status of storagepool %s  : %v", spool.Id, err)
		}
	}
	if len(errlist) > 0 {
		return fmt.Errorf("error on status update [ERROR]: %v", errlist)
	}
	return nil
}

func (spm *StorletPoolManager) checkHealthz(spool *sv1.StoragePool) error {
	clonedSpool, err := conversion.NewCloner().DeepCopy(spool)
	if err != nil {
		return fmt.Errorf("error clone node %q: %v", spm.hostIP, err)
	}

	originalSpool, ok := clonedSpool.(*sv1.StoragePool)
	if !ok || originalSpool == nil {
		return fmt.Errorf("failed to cast %q node object %#v to v1.Node", spm.hostIP, clonedSpool)
	}

	if err = spm.healthStatus(originalSpool); err != nil {
		return err
	}

	if reflect.DeepEqual(spool, originalSpool) {
		glog.V(4).Infof("no changes in health, so no need to update api")
		return nil
	}

	return spm.updateStoragePoolStatus(originalSpool)
}

func (spm *StorletPoolManager) healthStatus(spool *sv1.StoragePool) error {
	storage, err := spm.getStorage(spool.ConnectorId)
	if err != nil {
		return err
	}

	if !storage.IsReady() {
		spm.updateStoragePoolStatus(spool)
		return fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

	plugin, err := spm.findProvisionablePlugin(storage.Type)
	if err != nil {
		return err
	}

	conn, err := plugin.NewConnector(&vol.Spec{Storage: storage, StoragePool: spool})
	if err != nil {
		return err
	}

	if ok, status := conn.HealthState(); ok {
		spool.Status.Phase = "Ready"
		spool.Status.Reason = status
	} else {
		spool.Status.Phase = "NotReady"
		spool.Status.Reason = status
		spm.updateStoragePoolStatus(spool)
	}

	return nil
}

func (ac *StorletPoolManager) syncStoragePool(key string) error {

	glog.V(4).Infof("sync storage pool (%s) for storagepool controller", key)
	stgPool, err := ac.storagePoolLister.Get(key)
	if err != nil {
		return err
	}

	if stgPool.Status.Phase == sv1.StoragePoolPending && !ac.isStoragePoolCreated(stgPool) && containsValue(ac.apiStorageConnectorIds, stgPool.ConnectorId) {
		glog.V(4).Infof("creating storagepool (%s) storage : %v ", stgPool.Name)
		return ac.createStoragePool(stgPool)
	} else {
		glog.V(4).Infof("sync storage pool (%s) for storagepool controller", key)
	}

	return nil
}

func (ac *StorletPoolManager) isStoragePoolCreated(stgPool *sv1.StoragePool) bool {
	for _, cond := range stgPool.Status.Conditions {
		if cond.Type == sv1.DiskClusterReady && cond.Status == sv1.ConditionTrue {
			return true
		}
	}
	return false
}

func (spm *StorletPoolManager) createStoragePool(stgPool *sv1.StoragePool) error {
	task := STORAGE_POOL_CREATE
	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
	storage, err := spm.getStorage(stgPool.ConnectorId)
	if err != nil {
		return err
	}

	if !storage.IsReady() {
		return fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

	plugin, err := spm.findProvisionablePlugin(storage.Type)
	if err != nil {
		return err
	}

	actions, err := spm.getTask(task)
	if err != nil {
		return err
	}

	pipeline := action.NewPipeline(actions...)
	args := runActionsArgs{
		storage:     storage,
		storagePool: stgPool,
		provisioner: plugin,
		aranClient:  spm.aranClient,
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.V(4).Infof("--- create storage pool pipeline (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
		return err
	}

	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
	return nil
}

func (spm *StorletPoolManager) getTask(name string) ([]*action.Action, error) {
	var ok bool
	actions := make([]*action.Action, 0)
	actions, ok = spm.tasks[name]
	if !ok {
		return actions, fmt.Errorf("No such task (%s) group initialized", name)
	}
	return actions, nil
}

func (ac *StorletPoolManager) updateStoragePoolAPI(spool *sv1.StoragePool) error {
	_, err := ac.aranClient.StorageV1().StoragePools().Update(spool)
	return err
}

func (ac *StorletPoolManager) updateStoragePoolStatus(spool *sv1.StoragePool) error {
	_, err := ac.aranClient.StorageV1().StoragePools().UpdateStatus(spool)
	return err
}

func (ac *StorletPoolManager) getStorage(id string) (*sv1.Storage, error) {
	storage, err := ac.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return storage, nil
}

func (ac *StorletPoolManager) getStoragePools(scid string) (*sv1.StoragePoolList, error) {
	return ac.aranClient.StorageV1().StoragePools().List(scid)
}

func (ac *StorletPoolManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	plugin, err := ac.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "riocorp.io/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
		}
		return nil, err
	}
	return plugin, nil
}

func storageToStorageKey(stg *sv1.Storage) string {
	return toKey(stg.Namespace, stg.Name)
}

func toKey(namespace, name string) string {
	return fmt.Sprintf("%s/%s", namespace, name)
}

func containsValue(m map[sv1.StorageType]string, val string) bool {
	for _, v := range m {
		if v == val {
			return true
		}
	}
	return false
}

func (sc *StorletPoolManager) getStorageId(stype sv1.StorageType) string {
	// sc.mutex.Lock()
	// defer sc.mutex.Unlock()
	if id, found := sc.apiStorageConnectorIds[stype]; found {
		glog.V(4).Infof("storage plugin %q was registered more than once", stype)
		return id
	}

	return ""
}

func (spm *StorletPoolManager) setStorageId(id string, stype sv1.StorageType) {
	// spm.mutex.Lock()
	// defer spm.mutex.Unlock()

	spm.apiStorageConnectorIds[stype] = id
	glog.V(1).Infof("Loaded storage plugin %q", stype)
}
