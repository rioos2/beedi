// Copyright (c) 2017 RioCorp Inc.

package storagepool

import (
	"fmt"
	"time"
	// "strings"
	"net"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	// coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	// dcinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/datacenter/v1"
  storageinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/storage/v1"
  sv1listers "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	// dclisters "gitlab.com/rioos/beedi/pkg/client/listers/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/api/core/v1"
	sv1 "k8s.io/api/storage/v1"
	v1core "k8s.io/client-go/rioos/typed/core/v1"
	// dcv1 "k8s.io/api/datacenter/v1"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	// "gitlab.com/rioos/beedi/pkg/util/clone"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 5
)

// StoragePoolServer is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type StoragePoolServer struct {
	aranClient clientset.Interface

	// To allow injection of syncStoragePool for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewStoragePoolServer
	storagePoolLister sv1listers.StoragePoolLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	storagePoolListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr         vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval   time.Duration

	statusUpdateFrequency  time.Duration

	registerStorage  bool

	hostIP  string

	hostname string

	registrationCompleted  bool

	apiStorageConnectorId   string

	setStorageStatusFuncs []func(*sv1.Storage) error

	nodeIP  net.IP
}

// NewStoragePoolServer configures a replica set controller with the specified event recorder
func NewStoragePoolServer(
	storagePoolInformer storageinformers.StoragePoolInformer,
	volumePlugins             []vol.VolumePlugin,
	aranClient clientset.Interface,
	registerStorage bool,
	statusUpdateFrequency time.Duration) (*StoragePoolServer, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("assembly_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	sp := &StoragePoolServer{
		aranClient:    aranClient,
		registerStorage: registerStorage,
		statusUpdateFrequency: statusUpdateFrequency,
		// expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "storagepool"),
	}

	if err := sp.volumePluginMgr.InitPlugins(volumePlugins, sp); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for PersistentVolume Controller: %v", err)
	}

	storagePoolInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    sp.enqueueStoragePool,
		UpdateFunc: sp.updateStoragePool,
		DeleteFunc: sp.enqueueStoragePool,
	})
	sp.setStorageStatusFuncs = sp.defaultStorageStatusFuncs()
	sp.storagePoolLister = storagePoolInformer.Lister()
	sp.storagePoolListerSynced = storagePoolInformer.Informer().HasSynced

	sp.syncHandler = sp.syncStoragePool
	return sp, nil
}

// Run begins watching and syncing.
func (sp *StoragePoolServer) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer sp.queue.ShutDown()
	defer glog.Infof("Shutting down  assembly controller")

	glog.Infof("Starting storage pool server")

	if !controller.WaitForCacheSync("storagepool", stopCh, sp.storagePoolListerSynced) {
		return
	}

	go wait.Until(sp.worker, time.Second, stopCh)

	go wait.Until(sp.syncStorageStatus, sp.statusUpdateFrequency, wait.NeverStop)

	<-stopCh
}

// callback when RS is updated
func (sp *StoragePoolServer) updateStoragePool(old, cur interface{}) {
	sp.enqueueStoragePool(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StoragePoolServer) enqueueStoragePool(obj interface{}) {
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
func (sp *StoragePoolServer) enqueueStoragePoolAfter(obj interface{}, after time.Duration) {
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
func (sp *StoragePoolServer) worker() {
	for sp.processNextWorkItem() {
	}
}

func (sp *StoragePoolServer) processNextWorkItem() bool {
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

func (ac *StoragePoolServer) syncStoragePool(key string) error {
	glog.V(4).Infof("sync assembly (%s) for assembly controller",key)
	// /*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	// if err != nil {
	// 	return err
	// }*/
	//
	// /*MEGAM*/
	// /* when we get assemblies filter by namespace then using following lister*/
	// storage, err := sp.storagePoolLister.Storages(namespace).Get(name)
	// storage, err := ac.storagePoolLister.Get(key)
	// if err != nil {
	// 	return err
	// }
	//
	// if storage.Status.Phase == sv1.StorageInitializing {
	//
	// 	dest, err := ac.createStorageStorage(assembly)
	// 	if err != nil {
	// 		glog.V(4).Infof("Error create assembly (%s) storage : %v ",assembly.Name, err)
	// 		cond := &sv1.Condition{
	// 			ConditionType: sv1.StorageReady,
	// 			Status: sv1.ConditionFalse,
	// 			Message: "error creating vm storage",
	// 			Reason: err.Error(),
	// 		}
  //     if err := ac.UpdateStorageConditionStatus(storage, cond); err != nil {
	// 		  glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ",storage.Name, cond.ConditionType, err)
	// 			return err
	// 		}
	// 		return err
	// 	}
	// 	vols := make([]sv1.Disk, 0)
	// 	val := len(sv1.Storage.StorageInfo.Disks)
	// 	vol := sv1.Disk{Disk: "/dev/sdb1"}
	// 	if val > 0 {
	// 		sv1.Storage.StorageInfo.Disks = append(sv1.Storage.StorageInfo.Disks, vol)
	// 	} else {
	// 		vols = append(vols, vol)
	// 		sv1.Storage.StorageInfo.Disks = vols
	// 	}
	//
	//  storage.ObjectMeta.Labels = map[string]string{"root-disk": dest}
	//  storage.Status.Phase = sv1.StorageLaunchable
  //  cond := &sv1.Condition{
	// 		ConditionType: sv1.StorageReady,
	// 		Status: sv1.ConditionTrue,
	// 		Message: "Storage connector created",
	// 		Reason: "Storage connector Available",
	// 	}
	// 	err = ac.UpdateStorageConditionStatus(storage, cond)
	// 	if err != nil {
	// 		glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ",storage.Name, cond.ConditionType, err)
	// 	}
	//
	// 	err = ac.updateStoragePoolAPI(storage)
	// 	if err != nil {
	// 		glog.V(4).Infof("Error updating assembly (%s) : %v ",storage.Name, err)
	// 	}
	// 	return nil
	// }

	return nil
}

func (ac *StoragePoolServer) createStorageStorage(storagepool *sv1.StoragePool) (string , error) {
	// region := assembly.Region()
	// dc, err := ac.getDatacenter(region)
	// if err != nil {
	// 	glog.V(4).Infof("****************getDC******cannot find**************%s ",region)
	// 	return "", err
	// }
	// storageId := dc.Storage
	// storage, err := ac.getStorage(storageId)
	// if err != nil {
	// 	glog.V(4).Infof("****************getStorage******cannot find**************%s ",storage.Name)
	// 	return "", err
	// }
	//
  // stgPool,err := ac.filerStoragePools(storageId, assembly.Storage())
	// if err != nil {
	// 	glog.V(4).Infof("****************filerStoragePools******cannot find**************%s ",storage.Name)
	// 	return "", err
	// }
	//
  // plugin, err :=  ac.findProvisionablePlugin(storage.StorageType.String())
	// if err != nil {
	// 	glog.V(4).Infof("****************StoragePlugin******cannot find**************%s ",storage.Name)
	// 	return "", err
	// }
	// conn, err := plugin.NewConnector(&vol.Spec{Storage: storage, StoragePool: stgPool})
	// src := assembly.GetImageName()
	// if err := conn.IsExist(src); err != nil {
	// 	glog.V(4).Infof("****************source image ******cannot find**************%s ",src)
	// 	return "", err
	// }
	// root_disk := "disk-0"
	// dest, err := conn.Clone(src, root_disk, assembly.Id)
	// if err != nil {
  //   glog.V(4).Infof("****************StoragePlugin******cannot find**************%s ",storage.Name)
  //   return "", err
	// }
  // return dest, err
	return "", nil
}

// func (ac *StoragePoolServer) filerStoragePools(storageId, requireSize string) (*sv1.StoragePool, error) {
// 	stroagePools, err := ac.getStoragePools(storageId)
// 	if err != nil {
// 		glog.V(4).Infof("****************getStoragePoolList******cannot find**************%s ",storageId)
// 		return nil, err
// 	}
// 	if len(stroagePools.Items) > 0 {
//     return nil, fmt.Errorf("storage (%s) doesn't have any pool",storageId)
// 	}
// 	for _, item := range stroagePools.Items {
//      if ac.isStorageAvail(item, requireSize) {
// 			 return &item, nil
// 		 }
// 	}
//   return nil, fmt.Errorf("storage doesn't have sufficient storage")
// }
//
// func (ac *StoragePoolServer) isStorageAvail(pool sv1.StoragePool, requireSize string) bool {
// 	return true
// }
//
// func (ac *StoragePoolServer) UpdateStorageConditionStatus(spool *sv1.StoragePool, cond *sv1.Condition) error {
// 	spool.Status.Conditions = append(spool.Status.Conditions, *cond)
//   return ac.updateStoragePoolStatus(spool)
// }
//
// func (ac *StoragePoolServer) updateStoragePoolAPI(storage *sv1.StoragePool) error {
// 	_, err := ac.aranClient.StorageV1().Storages().Update(storage)
//   return err
// }
//
// func (ac *StoragePoolServer) updateStoragePoolStatus(storage *sv1.StoragePool) error {
// 	_, err := ac.aranClient.StorageV1().Storages().UpdateStatus(storage)
//   return err
// }
//
// func (ac *StoragePoolServer) getDatacenter(id string) (*dcv1.Datacenter, error) {
// 	dc, err := ac.aranClient.DatacenterV1().Datacenters().Get(id, metav1.GetOptions{})
// 	if err != nil {
// 		return nil, err
// 	}
//   return dc, nil
// }
//
// func (ac *StoragePoolServer) getStorage(id string) (*sv1.Storage, error) {
// 	storage, err := ac.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
// 	if err != nil {
// 		return nil, err
// 	}
//   return storage, nil
// }
//
// func (ac *StoragePoolServer) getStoragePools(id string) (*sv1.StoragePoolList, error) {
//   return ac.aranClient.StorageV1().StoragePools().List(id)
// }
//
// func (ac *StoragePoolServer) findProvisionablePlugin(stype string) (vol.ProvisionableStoragePlugin, error) {
// 	// Find a plugin for the class
// 	glog.V(4).Infof("****************findProvisionablePlugin********************%s ",stype)
// 	plugin, err := ac.volumePluginMgr.FindStoragePluginByName(stype)
// 	if err != nil {
// 		if !strings.HasPrefix(stype, "riocorp.io/") {
// 			// External provisioner is requested, do not report error
// 			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
// 		}
// 		return nil, err
// 	}
// 	return plugin, nil
// }
//
// func storageToStorageKey(stg *sv1.Storage) string {
// 	return toKey(stg.Namespace, stg.Name)
// }
//
// func toKey(namespace, name string) string {
// 	return fmt.Sprintf("%s/%s", namespace, name)
// }
