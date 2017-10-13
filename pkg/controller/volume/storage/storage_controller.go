/* Copyright (c) 2017 RioCorp Inc. */

package storage

import (
	"fmt"
	"strings"
	"time"

	"k8s.io/api/core/v1"
	sv1 "k8s.io/api/storage/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	storagelisters "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/controller/volume/events"
	"gitlab.com/rioos/beedi/pkg/util/goroutinemap"
	// "gitlab.com/rioos/beedi/pkg/util/goroutinemap/exponentialbackoff"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/golang/glog"
)


// annBindCompleted annotation applies to PVCs. It indicates that the lifecycle
// of the PVC has passed through the initial setup. This information changes how
// we interpret some observations of the state of the objects. Value of this
// annotation does not matter.
const annBindCompleted = "pv.riocorp.io/bind-completed"

// annBoundByController annotation applies to PVs and PVCs.  It indicates that
// the binding (PV->PVC or PVC->PV) was installed by the controller.  The
// absence of this annotation means the binding was done by the user (i.e.
// pre-bound). Value of this annotation does not matter.
const annBoundByController = "pv.riocorp.io/bound-by-controller"

// This annotation is added to a PV that has been dynamically provisioned by
// RioOS. Its value is name of volume plugin that created the volume.
// It serves both user (to show where a PV comes from) and RioOS (to
// recognize dynamically provisioned PVs in its decisions).
const annDynamicallyProvisioned = "pv.riocorp.io/provisioned-by"

// This annotation is added to a PVC that is supposed to be dynamically
// provisioned. Its value is name of volume plugin that is supposed to provision
// a volume for this PVC.
const annStorageProvisioner = "volume.beta.riocorp.io/storage-provisioner"

// CloudVolumeCreatedForClaimNamespaceTag is a name of a tag attached to a real volume in cloud (e.g. AWS EBS or GCE PD)
// with namespace of a persistent volume claim used to create this volume.
const CloudVolumeCreatedForClaimNamespaceTag = "riocorp.io/created-for/pvc/namespace"

// CloudVolumeCreatedForClaimNameTag is a name of a tag attached to a real volume in cloud (e.g. AWS EBS or GCE PD)
// with name of a persistent volume claim used to create this volume.
const CloudVolumeCreatedForClaimNameTag = "riocorp.io/created-for/pvc/name"

// CloudVolumeCreatedForVolumeNameTag is a name of a tag attached to a real volume in cloud (e.g. AWS EBS or GCE PD)
// with name of appropriate RioOS persistent volume .
const CloudVolumeCreatedForVolumeNameTag = "riocorp.io/created-for/pv/name"

// Number of retries when we create a PV object for a provisioned volume.
const createProvisionedStorageRetryCount = 5

// Interval between retries when we create a PV object for a provisioned volume.
const createProvisionedStorageInterval = 10 * time.Second

var (
	ErrAlreadyMounted error = fmt.Errorf("mount path already mounted")
)
// StorageController is a controller that synchronizes
// PersistentVolumeClaims and PersistentVolumes. It starts two
// cache.Controllers that watch PersistentVolume and PersistentVolumeClaim
// changes.
type StorageController struct {
	storagePoolLister        storagelisters.StoragePoolLister
	storagePoolListerSynced  cache.InformerSynced

	storageLister        storagelisters.StorageLister
	storageListerSynced  cache.InformerSynced

	rioClient                 clientset.Interface
	eventRecorder             record.EventRecorder
	cloud                     cloudprovider.Interface
	volumePluginMgr           vol.VolumePluginMgr
	enableDynamicProvisioning bool
	clusterName               string

	// Cache of the last known version of volumes and claims. This cache is
	// thread safe as long as the volumes/claims there are not modified, they
	// must be cloned before any modification. These caches get updated both by
	// "xxx added/updated/deleted" events from etcd and by the controller when
	// it saves newer version to etcd.
	// Why local cache: binding a volume to a claim generates 4 events, roughly
	// in this order (depends on goroutine ordering):
	// - volume.Spec update
	// - volume.Status update
	// - claim.Spec update
	// - claim.Status update
	// With these caches, the controller can check that it has already saved
	// volume.Status and claim.Spec+Status and does not need to do anything
	// when e.g. volume.Spec update event arrives before all the other events.
	// Without this cache, it would see the old version of volume.Status and
	// claim in the informers (it has not been updated from API server events
	// yet) and it would try to fix these objects to be bound together.
	// Any write to API server would fail with version conflict - these objects
	// have been already written.
	storages storageOrderedIndex
	claims  cache.Store

	// Work queues of claims and volumes to process. Every queue should have
	// exactly one worker thread, especially syncClaim() is not reentrant.
	// Two syncClaims could bind two different claims to the same volume or one
	// claim to two volumes. The controller would recover from this (due to
	// version errors in API server and other checks in this controller),
	// however overall speed of multi-worker controller would be lower than if
	// it runs single thread only.
	storageQueue  *workqueue.Type

	// Map of scheduled/running operations.
	runningOperations goroutinemap.GoRoutineMap

	// For testing only: hook to call before an asynchronous operation starts.
	// Not used when set to nil.
	preOperationHook func(operationName string)

	createProvisionedStorageRetryCount int
	createProvisionedStorageInterval   time.Duration
	mounter  mount.Interface
}

// syncClaim is the main controller method to decide what to do with a claim.
// It's invoked by appropriate cache.Controller callbacks when a claim is
// created, updated or periodically synced. We do not differentiate between
// these events.
// For easier readability, it was split into syncUnboundClaim and syncBoundStorage
// methods.
func (ctrl *StorageController) syncStorage(stg *sv1.StoragePool) error {
	glog.V(4).Infof("synchronizing Storage[%s]: %s", storagePoolKey(stg))

	// if !metav1.HasAnnotation(stg.ObjectMeta, annBindCompleted)
	// 	return ctrl.syncUnboundClaim(stg)
	// } else {
	if stg.Status.Phase == string(sv1.StoragePoolReady) {
			return ctrl.syncBoundStorage(stg)
	} else if stg.Status.Phase == "StorageSucceded" {
		return ctrl.updateStorageQuantity(stg)
	}

  return fmt.Errorf("health status (%s) unknown", stg.Status.Phase)
	// }
}

// ** RioOS ** Have to update size of storage available and used storage pool
func (ctrl *StorageController) updateStorageQuantity(stg *sv1.StoragePool) error {
	return nil
}
// syncBoundStorage is the main controller method to decide what to do with a
// bound claim.
func (ctrl *StorageController) syncBoundStorage(stgPool *sv1.StoragePool) error {
	glog.V(4).Infof("synchronizing storage (%s) initialize ", storagePoolKey(stgPool))
	// HasAnnotation(pvc, annBindCompleted)
	// This PVC has previously been bound
	// OBSERVATION: pvc is not "Pending"
	// [Unit test set 3]
	if stgPool.Name == "" {
		// Claim was bound before but not any more.
		if _, err := ctrl.updateStorageStatusWithEvent(stgPool, "StorageLost", v1.EventTypeWarning, "ClaimLost", "Bound storage has lost reference to PersistentVolume. Data on the volume is lost!"); err != nil {
			return err
		}
		return nil
	}
	// obj, found, err := ctrl.storages.store.GetByKey(stgPool.Name)
	// if err != nil {
	// 	glog.V(4).Infof("storage  [%s] not found in store ", stgPool.Name)
	// 	return err
	// }
	// if !found {
	// 	// Claim is bound to a non-existing volume.
	// 	if _, err = ctrl.updateStorageStatusWithEvent(stgPool, "StorageLost", v1.EventTypeWarning, "ClaimLost", "Bound storage has lost its PersistentVolume. Data on the volume is lost!"); err != nil {
	// 		return err
	// 	}
	// 	return nil
	// } else {
	// 	storage, ok := obj.(*sv1.StoragePool)
	// 	if !ok {
	// 		return fmt.Errorf("Cannot convert object from storage cache to storage %q!?: %#v", stg.Name, obj)
	// 	}


		if stgPool != nil && stgPool.Status.Phase == string(sv1.StoragePoolReady) {
			glog.V(4).Infof("synchronizing storage[%s]: server mount_path: %s", storagePoolKey(stgPool), stgPool.Parameters["mount_path"])
			if err := ctrl.bind(stgPool); err != nil {
				// Objects not saved, next syncPV or syncClaim will try again
				return err
			}
		} else {
			// Claim is bound but volume has a different claimant.
			// Set the claim phase to 'Lost', which is a terminal
			// phase.
			if _, err := ctrl.updateStorageStatusWithEvent(stgPool, "StorageLost",v1.EventTypeWarning, "ClaimMisbound", "Two claims are bound to the same volume, this one is bound incorrectly"); err != nil {
				return err
			}
		}
		if _, err := ctrl.updateStorageStatusWithEvent(stgPool, "StorageSucceded",v1.EventTypeNormal, "StorageConnected", "Connection established between storage server and controller correctly"); err != nil {
			return err
		}
	// }
				return nil
}

// updateStorageStatus saves new claim.Status to API server.
// Parameters:
//  claim - claim to update
//  phase - phase to set
//  volume - volume which Capacity is set into claim.Status.Capacity
func (ctrl *StorageController) updateStorageStatus(stgPool *sv1.StoragePool) (*sv1.StoragePool, error) {
	glog.V(4).Infof("updating storage[%s] status: set phase %s", storagePoolKey(stgPool))

	// dirty := false

	clone, err := api.Scheme.DeepCopy(stgPool)
	if err != nil {
		return nil, fmt.Errorf("Error cloning storage: %v", err)
	}
	storageClone, ok := clone.(*sv1.StoragePool)
	if !ok {
		return nil, fmt.Errorf("Unexpected storage cast error : %v", storageClone)
	}

	newStorage, err := ctrl.rioClient.Storage().StoragePools().UpdateStatus(storageClone)
	if err != nil {
		glog.V(4).Infof("updating Storage[%s] status: set health status %s failed: %v", storagePoolKey(stgPool), stgPool.Status.Phase, err)
		return newStorage, err
	}
	// _, err = ctrl.storeStorageUpdate(newStorage)
	// if err != nil {
	// 	glog.V(4).Infof("updating Storage[%s] status: cannot update internal cache: %v", storagePoolKey(stgPool), err)
	// 	return newStorage, err
	// }
	glog.V(2).Infof("storage %q entered HealthStatus %q", storagePoolKey(stgPool), stgPool.Status.Phase)
	return newStorage, nil
}

// updateStorageStatusWithEvent saves new claim.Status to API server and emits
// given event on the claim. It saves the status and emits the event only when
// the status has actually changed from the version saved in API server.
// Parameters:
//   claim - claim to update
//   phase - phase to set
//   volume - volume which Capacity is set into claim.Status.Capacity
//   eventtype, reason, message - event to send, see EventRecorder.Event()
func (ctrl *StorageController) updateStorageStatusWithEvent(stg *sv1.StoragePool, healthStatus string, eventtype, reason, message string) (*sv1.StoragePool, error) {
	glog.V(4).Infof("updating updateStorageStatusWithEvent[%s]: set HealthStatus %s", storagePoolKey(stg), stg.Status.Phase)
	if stg.Status.Phase == healthStatus {
		// Nothing to do.
		glog.V(4).Infof("updating updateStorageStatusWithEvent[%s]: HealthStatus %s already set", storagePoolKey(stg), healthStatus)
		return stg, nil
	}
  stg.Status.Phase = healthStatus
	stg.Status.Reason = reason
	stg.Status.Message = message
	newStorage, err := ctrl.updateStorageStatus(stg)
	if err != nil {
		return nil, err
	}

	// Emit the event only when the status change happens, not every time
	// syncClaim is called.
	glog.V(3).Infof("storage %q changed status to %q: %s", storagePoolKey(stg), healthStatus, message)
	ctrl.eventRecorder.Event(newStorage, eventtype, reason, message)

	return newStorage, nil
}

// bind saves binding information both to the volume and the claim and marks
// both objects as Bound. Volume is saved first.
// It returns on first error, it's up to the caller to implement some retry
// mechanism.
func (ctrl *StorageController) bind(stg *sv1.StoragePool) error {
	// var err error
	// use updateClaim/updatedVolume to keep the original claim/volume for
	// logging in error cases.
	glog.V(4).Infof("binding storage %s to claim %s", stg.Name, storagePoolKey(stg),stg.Parameters["mount_path"])

	return ctrl.provisionClaim(stg)
}

// provisionClaim starts new asynchronous operation to provision a claim if
// provisioning is enabled.
func (ctrl *StorageController) provisionClaim(stg *sv1.StoragePool) error {
	if !ctrl.enableDynamicProvisioning {
		return nil
	}

	glog.V(4).Infof("provision claim [%s]: started", storagePoolKey(stg))
	// opName := fmt.Sprintf("provision-%s[%s]", storagePoolKey(claim), string(claim.UID))
	// ctrl.scheduleOperation(opName, func() error {
	// 	ctrl.provisionClaimOperation(claim)
	// 	return nil
	// })
	err := ctrl.provisionStorageOperation(stg)
	if err != nil {
		if err == ErrAlreadyMounted {
			glog.V(4).Infof("for storage (%s) mount path [%s]: already mounted", stg.Name, stg.Parameters["mount_path"])
			return nil
		}
	}
	return err
}

// provisionClaimOperation provisions a volume. This method is running in
// standalone goroutine and already has all necessary locks.
func (ctrl *StorageController) provisionStorageOperation(claimObj interface{}) error {
	stgPool, ok := claimObj.(*sv1.StoragePool)
	if !ok {
		glog.Errorf("Cannot convert provisionClaimOperation argument to claim, got %#v", claimObj)
		return fmt.Errorf("Cannnot convert storage object")
	}

	stg, err := ctrl.getStorage(stgPool.ConnectorId)
	if err != nil{
		return fmt.Errorf("error get storage connector %s : %v", storagePoolKey(stgPool), err)
	}

	plugin, err := ctrl.findProvisionablePlugin(stg.StorageType)
	if err != nil {
		ctrl.eventRecorder.Event(stg, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storagePoolKey(stgPool), err)
	}
  // fmt.Println(storageClass)
	connector,err :=  plugin.NewConnector(&vol.Spec{Storage: stg,StoragePool: stgPool})
	if err != nil{
		return fmt.Errorf("error get new storage connector plugin provisioner %s: %v", storagePoolKey(stgPool), err)
	}
 // ok, err := connector.IsAlreadyMountPoint()
 // if !ok {
 //  return ErrAlreadyMounted
 // }
	var connectErr error
	var connected bool
	for i := 0; i < ctrl.createProvisionedStorageRetryCount; i++ {
		connected, connectErr = connector.Connect()
		if connectErr == nil && connected {
			// Delete succeeded
			glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storagePoolKey(stgPool), stg.Name)
			return nil
		}
		if !connected {
			// This is unreachable code, the volume was provisioned by an
			// internal plugin and therefore there MUST be an internal
			// plugin that deletes it.
			glog.Errorf("Error finding internal deleter for volume plugin %q : %v", connectErr, plugin.GetPluginName())
			break
		}
		// Delete failed, try again after a while.
		glog.V(3).Infof("failed to delete volume %q: %v", stg.Name, connectErr)
		time.Sleep(ctrl.createProvisionedStorageInterval)
	}

return fmt.Errorf("failed to delete volume %q: %v", stg.Name, connectErr)

}

// // newRecyclerEventRecorder returns a RecycleEventRecorder that sends all events
// // to given volume.
// func (ctrl *StorageController) newRecyclerEventRecorder(volume *v1.PersistentVolume) vol.RecycleEventRecorder {
// 	return func(eventtype, message string) {
// 		ctrl.eventRecorder.Eventf(volume, eventtype, events.RecyclerPod, "Recycler assembly: %s", message)
// 	}
// }
//
// findProvisionablePlugin finds a provisioner plugin for a given claim.
// It returns either the provisioning plugin or nil when an external
// provisioner is requested.
func (ctrl *StorageController) findProvisionablePlugin(sType sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// class, err := ctrl.storageLister.Get(stg.Name)
	// if err != nil {
	// 	glog.V(4).Infof("****************find rovisionable Plugin******cannot find**************%s ",stg.Name)
	// 	return nil, nil, err
	// }
   stype := sType.String()
	// Find a plugin for the class
	glog.V(4).Infof("****************find Provisionable Plugin********************%s ",stype)
	plugin, err := ctrl.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "riocorp.io/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
		}
		return nil, err
	}
	return plugin, nil
}

	func (ac *StorageController) getStorage(id string) (*sv1.Storage, error) {
		return ac.rioClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	}

	func storagePoolKey(stg *sv1.StoragePool) string {
		return fmt.Sprintf("%s/%s", stg.Namespace, stg.Name)
	}

//
// // findDeletablePlugin finds a deleter plugin for a given volume. It returns
// // either the deleter plugin or nil when an external deleter is requested.
// func (ctrl *StorageController) findDeletablePlugin(volume *v1.PersistentVolume) (vol.DeletableVolumePlugin, error) {
// 	// Find a plugin. Try to find the same plugin that provisioned the volume
// 	var plugin vol.DeletableVolumePlugin
// 	if metav1.HasAnnotation(volume.ObjectMeta, annDynamicallyProvisioned) {
// 		provisionPluginName := volume.Annotations[annDynamicallyProvisioned]
// 		if provisionPluginName != "" {
// 			plugin, err := ctrl.volumePluginMgr.FindDeletablePluginByName(provisionPluginName)
// 			if err != nil {
// 				if !strings.HasPrefix(provisionPluginName, "riocorp.io/") {
// 					// External provisioner is requested, do not report error
// 					return nil, nil
// 				}
// 				return nil, err
// 			}
// 			return plugin, nil
// 		}
// 	}
//
// 	// The plugin that provisioned the volume was not found or the volume
// 	// was not dynamically provisioned. Try to find a plugin by spec.
// 	spec := vol.NewSpecFromPersistentVolume(volume, false)
// 	plugin, err := ctrl.volumePluginMgr.FindDeletablePluginBySpec(spec)
// 	if err != nil {
// 		// No deleter found. Emit an event and mark the volume Failed.
// 		return nil, fmt.Errorf("Error getting deleter volume plugin for volume %q: %v", volume.Name, err)
// 	}
// 	return plugin, nil
// }
