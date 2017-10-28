/* Copyright (c) 2017 RioCorp Inc. */

package storlet

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	storageinformers "gitlab.com/rioos/beedi/pkg/client/informers/storage/v1"
	sv1listers "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	// "gitlab.com/rioos/beedi/pkg/controller"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	sv1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
)

// StorletPoolManager is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type StorletPoolManager struct {
	aranClient clientset.Interface

	// To allow injection of syncStoragePool for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewStorletPoolManager
	storagePoolLister sv1listers.StoragePoolLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	storagePoolListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	statusUpdateFrequency time.Duration

	hostIP string

	hostname string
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
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	sp := &StorletPoolManager{
		aranClient:            aranClient,
		statusUpdateFrequency: statusUpdateFrequency,
		hostIP:                hostIP,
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
	return sp, nil
}

// Run begins watching and syncing.
func (sp *StorletPoolManager) Run(stopCh <-chan struct{}) {

	defer utilruntime.HandleCrash()
	defer sp.queue.ShutDown()
	defer glog.Infof("Shutting down  storagepool controller")

	glog.Infof("Starting storage pool server")

	if !WaitForCacheSync("storagepool", stopCh, sp.storagePoolListerSynced) {
		return
	}

	go wait.Until(sp.worker, time.Second, stopCh)

	go wait.Until(sp.syncStoragePoolStatus, sp.statusUpdateFrequency, wait.NeverStop)

	<-stopCh
}

// callback when RS is updated
func (sp *StorletPoolManager) updateStoragePool(old, cur interface{}) {
	sp.enqueueStoragePool(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorletPoolManager) enqueueStoragePool(obj interface{}) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if asm, ok := obj.(*sv1.StoragePool); ok {
		sp.queue.Add(asm.Id)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorletPoolManager) enqueueStoragePoolAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	sp.queue.AddAfter(key, after)*/

	if asm, ok := obj.(*sv1.StoragePool); ok {
		sp.queue.AddAfter(asm.Id, after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (sp *StorletPoolManager) worker() {
	for sp.processNextWorkItem() {
	}
}

func (sp *StorletPoolManager) processNextWorkItem() bool {
	key, quit := sp.queue.Get()
	if quit {
		return false
	}
	defer sp.queue.Done(key)

	err := sp.syncHandler(key.(string))
	if err == nil {
		sp.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	sp.queue.AddRateLimited(key)

	return true
}

func (ac *StorletPoolManager) syncStoragePoolStatus() {

}

func (ac *StorletPoolManager) syncStoragePool(key string) error {
	glog.V(4).Infof("sync storage pool (%s) for storagepool controller", key)
	stgPool, err := ac.storagePoolLister.Get(key)
	if err != nil {
		return err
	}

	if stgPool.Status.Phase == "pending" && !ac.isStoragePoolCreated(stgPool) && slice.ContainsString(WatchableStorageConnectors, stgPool.ConnectorId) {
		err = ac.createStoragePool(stgPool)
		if err != nil {
			glog.V(4).Infof("Error create storagepool (%s) storage : %v ", stgPool.Name, err)
			cond := &sv1.Condition{
				ConditionType: sv1.StorageReady,
				Status:        sv1.ConditionFalse,
				Message:       "error creating vm storage storage pool",
				Reason:        err.Error(),
			}
			if err := ac.UpdateStorageConditionStatus(stgPool, cond); err != nil {
				glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ", stgPool.Name, cond.ConditionType, err)
				return err
			}
			return err
		}

		stgPool.Status.Phase = string(sv1.StoragePoolReady)
		cond := &sv1.Condition{
			ConditionType: sv1.StorageReady,
			Status:        sv1.ConditionTrue,
			Message:       "Storage Pool created",
			Reason:        "Storage Pool Available",
		}
		err = ac.UpdateStorageConditionStatus(stgPool, cond)
		if err != nil {
			glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ", stgPool.Name, cond.ConditionType, err)
		}

		err = ac.updateStoragePoolAPI(stgPool)
		if err != nil {
			glog.V(4).Infof("Error updating assembly (%s) : %v ", stgPool.Name, err)
		}
		return nil
	}

	return nil
}

func (ac *StorletPoolManager) isStoragePoolCreated(stgPool *sv1.StoragePool) bool {
	for _, cond := range stgPool.Status.Conditions {
		if cond.ConditionType == sv1.StorageReady && cond.Status == sv1.ConditionTrue {
			return true
		}
	}
	return false
}

func (ac *StorletPoolManager) isStorageConnectorReady(storage *sv1.Storage) bool {
	return storage.Status.Phase == "ready"
}

func (ac *StorletPoolManager) createStoragePool(stgPool *sv1.StoragePool) error {
	// region := assembly.Region()
	// dc, err := ac.getDatacenter(region)
	// if err != nil {
	// 	glog.V(4).Infof("****************getDC******cannot find**************%s ",region)
	// 	return  err
	// }
	storage, err := ac.getStorage(stgPool.ConnectorId)
	if err != nil {
		glog.V(4).Infof("****************getStorage******cannot find**************%s ", storage.Name)
		return err
	}

	if !ac.isStorageConnectorReady(storage) {
		return fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

	//
	// stgPool,err := ac.filerStoragePools(storageId, assembly.Storage())
	// if err != nil {
	// 	glog.V(4).Infof("****************filerStoragePools******cannot find**************%s ",storage.Name)
	// 	return  err
	// }

	plugin, err := ac.findProvisionablePlugin(storage.StorageType)
	if err != nil {
		return err
	}

	conn, err := plugin.NewConnector(&vol.Spec{Storage: storage, StoragePool: stgPool})
	if err != nil {
		return err
	}
	// root_disk := "/dev/sdb1"
	return conn.DiskCluster()
}

// func (ac *StorletPoolManager) filerStoragePools(storageId, requireSize string) (*sv1.StoragePool, error) {
// 	storagePools, err := ac.getStoragePools(storageId)
// 	if err != nil {
// 		glog.V(4).Infof("****************getStoragePoolList******cannot find**************%s ",storageId)
// 		return nil, err
// 	}
// 	if len(storagePools.Items) > 0 {
//     return nil, fmt.Errorf("storage (%s) doesn't have any pool",storageId)
// 	}
// 	for _, item := range storagePools.Items {
//      if ac.isStorageAvail(item, requireSize) {
// 			 return &item, nil
// 		 }
// 	}
//   return nil, fmt.Errorf("storage doesn't have sufficient storage")
// }
//
// func (ac *StorletPoolManager) isStorageAvail(pool sv1.StoragePool, requireSize string) bool {
// 	return true
// }

func (ac *StorletPoolManager) UpdateStorageConditionStatus(spool *sv1.StoragePool, cond *sv1.Condition) error {
	spool.Status.Conditions = append(spool.Status.Conditions, *cond)
	return ac.updateStoragePoolStatus(spool)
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

func (ac *StorletPoolManager) getStoragePools(id string) (*sv1.StoragePoolList, error) {
	return ac.aranClient.StorageV1().StoragePools().List(id)
}

func (ac *StorletPoolManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	glog.V(4).Infof("****************findProvisionablePlugin********************%s ", stype)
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
