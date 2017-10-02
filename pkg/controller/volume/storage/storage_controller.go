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
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	storagelisters "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/controller/volume/events"
	"gitlab.com/rioos/beedi/pkg/util/goroutinemap"
	// "gitlab.com/rioos/beedi/pkg/util/goroutinemap/exponentialbackoff"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/util/mount"

	"github.com/golang/glog"
)

// ==================================================================
// PLEASE DO NOT ATTEMPT TO SIMPLIFY THIS CODE.
// KEEP THE SPACE SHUTTLE FLYING.
// ==================================================================
//
// This controller is intentionally written in a very verbose style.  You will
// notice:
//
// 1.  Every 'if' statement has a matching 'else' (exception: simple error
//     checks for a client API call)
// 2.  Things that may seem obvious are commented explicitly
//
// We call this style 'space shuttle style'.  Space shuttle style is meant to
// ensure that every branch and condition is considered and accounted for -
// the same way code is written at NASA for applications like the space
// shuttle.
//
// Originally, the work of this controller was split amongst three
// controllers.  This controller is the result a large effort to simplify the
// PV subsystem.  During that effort, it became clear that we needed to ensure
// that every single condition was handled and accounted for in the code, even
// if it resulted in no-op code branches.
//
// As a result, the controller code may seem overly verbose, commented, and
// 'branchy'.  However, a large amount of business knowledge and context is
// recorded here in order to ensure that future maintainers can correctly
// reason through the complexities of the binding behavior.  For that reason,
// changes to this file should preserve and add to the space shuttle style.
//
// ==================================================================
// PLEASE DO NOT ATTEMPT TO SIMPLIFY THIS CODE.
// KEEP THE SPACE SHUTTLE FLYING.
// ==================================================================

// Design:
//
// The fundamental key to this design is the bi-directional "pointer" between
// PersistentVolumes (PVs) and PersistentVolumeClaims (PVCs), which is
// represented here as pvc.Name and pv.Spec.ClaimRef. The bi-
// directionality is complicated to manage in a transactionless system, but
// without it we can't ensure sane behavior in the face of different forms of
// trouble.  For example, a rogue HA controller instance could end up racing
// and making multiple bindings that are indistinguishable, resulting in
// potential data loss.
//
// This controller is designed to work in active-passive high availability
// mode. It *could* work also in active-active HA mode, all the object
// transitions are designed to cope with this, however performance could be
// lower as these two active controllers will step on each other toes
// frequently.
//
// This controller supports pre-bound (by the creator) objects in both
// directions: a PVC that wants a specific PV or a PV that is reserved for a
// specific PVC.
//
// The binding is two-step process. PV.Spec.ClaimRef is modified first and
// PVC.Name second. At any point of this transaction, the PV or PVC
// can be modified by user or other controller or completely deleted. Also,
// two (or more) controllers may try to bind different volumes to different
// claims at the same time. The controller must recover from any conflicts
// that may arise from these conditions.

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
func (ctrl *StorageController) syncStorage(stg *sv1.Storage) error {
	glog.V(4).Infof("synchronizing Storage[%s]: %s", storageToStorageKey(stg))

	// if !metav1.HasAnnotation(stg.ObjectMeta, annBindCompleted)
	// 	return ctrl.syncUnboundClaim(stg)
	// } else {
	if stg.Status.HealthStatus == "initializing" {
			return ctrl.syncBoundStorage(stg)
	} else if stg.Status.HealthStatus == "StorageSucceded" {
		return ctrl.updateStorageQuantity(stg)
	}

  return fmt.Errorf("health status (%s) unknown", stg.Status.HealthStatus)
	// }
}

// ** RioOS ** Have to update size of storage available and used storage pool
func (ctrl *StorageController) updateStorageQuantity(stg *sv1.Storage) error {
	return nil
}
// syncBoundStorage is the main controller method to decide what to do with a
// bound claim.
func (ctrl *StorageController) syncBoundStorage(stg *sv1.Storage) error {
	glog.V(4).Infof("synchronizing storage (%s) initialize ", storageToStorageKey(stg))
	// HasAnnotation(pvc, annBindCompleted)
	// This PVC has previously been bound
	// OBSERVATION: pvc is not "Pending"
	// [Unit test set 3]
	if stg.Name == "" {
		// Claim was bound before but not any more.
		if _, err := ctrl.updateStorageStatusWithEvent(stg, "StorageLost", v1.EventTypeWarning, "ClaimLost", "Bound storage has lost reference to PersistentVolume. Data on the volume is lost!"); err != nil {
			return err
		}
		return nil
	}
	// obj, found, err := ctrl.storages.store.GetByKey(stg.Name)
	// if err != nil {
	// 	glog.V(4).Infof("storage  [%s] not found in store ", stg.Name)
	// 	return err
	// }
	// if !found {
	// 	// Claim is bound to a non-existing volume.
	// 	if _, err = ctrl.updateStorageStatusWithEvent(stg, "StorageLost", v1.EventTypeWarning, "ClaimLost", "Bound storage has lost its PersistentVolume. Data on the volume is lost!"); err != nil {
	// 		return err
	// 	}
	// 	return nil
	// } else {
	// 	storage, ok := obj.(*sv1.Storage)
	// 	if !ok {
	// 		return fmt.Errorf("Cannot convert object from storage cache to storage %q!?: %#v", stg.Name, obj)
	// 	}

		glog.V(4).Infof("synchronizing storage[%s]: server %q mount_path: %s", storageToStorageKey(stg), stg.HostIP, stg.Parameters["mount_path"])
		if stg != nil && stg.Status.HealthStatus == "initializing" {
			glog.V(4).Infof("synchronizing bound PersistentVolumeClaim[%s]: storage is already correctly bound", storageToStorageKey(stg))
			if err := ctrl.bind(stg); err != nil {
				// Objects not saved, next syncPV or syncClaim will try again
				return err
			}
		} else {
			// Claim is bound but volume has a different claimant.
			// Set the claim phase to 'Lost', which is a terminal
			// phase.
			if _, err := ctrl.updateStorageStatusWithEvent(stg, "StorageLost",v1.EventTypeWarning, "ClaimMisbound", "Two claims are bound to the same volume, this one is bound incorrectly"); err != nil {
				return err
			}
		}
		if _, err := ctrl.updateStorageStatusWithEvent(stg, "StorageSucceded",v1.EventTypeNormal, "StorageConnected", "Connection established between storage server and controller correctly"); err != nil {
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
func (ctrl *StorageController) updateStorageStatus(stg *sv1.Storage) (*sv1.Storage, error) {
	glog.V(4).Infof("updating storage[%s] status: set phase %s", storageToStorageKey(stg))

	// dirty := false

	clone, err := api.Scheme.DeepCopy(stg)
	if err != nil {
		return nil, fmt.Errorf("Error cloning storage: %v", err)
	}
	storageClone, ok := clone.(*sv1.Storage)
	if !ok {
		return nil, fmt.Errorf("Unexpected storage cast error : %v", storageClone)
	}

	newStorage, err := ctrl.rioClient.Storage().Storages().UpdateStatus(storageClone)
	if err != nil {
		glog.V(4).Infof("updating Storage[%s] status: set health status %s failed: %v", storageToStorageKey(stg), stg.Status.HealthStatus, err)
		return newStorage, err
	}
	// _, err = ctrl.storeStorageUpdate(newStorage)
	// if err != nil {
	// 	glog.V(4).Infof("updating Storage[%s] status: cannot update internal cache: %v", storageToStorageKey(stg), err)
	// 	return newStorage, err
	// }
	glog.V(2).Infof("storage %q entered HealthStatus %q", storageToStorageKey(stg), stg.Status.HealthStatus)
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
func (ctrl *StorageController) updateStorageStatusWithEvent(stg *sv1.Storage, healthStatus string, eventtype, reason, message string) (*sv1.Storage, error) {
	glog.V(4).Infof("updating updateStorageStatusWithEvent[%s]: set HealthStatus %s", storageToStorageKey(stg), stg.Status.HealthStatus)
	if stg.Status.HealthStatus == healthStatus {
		// Nothing to do.
		glog.V(4).Infof("updating updateStorageStatusWithEvent[%s]: HealthStatus %s already set", storageToStorageKey(stg), healthStatus)
		return stg, nil
	}
  stg.Status.HealthStatus = healthStatus
	stg.Status.Reason = reason
	stg.Status.Message = message
	newStorage, err := ctrl.updateStorageStatus(stg)
	if err != nil {
		return nil, err
	}

	// Emit the event only when the status change happens, not every time
	// syncClaim is called.
	glog.V(3).Infof("storage %q changed status to %q: %s", storageToStorageKey(stg), healthStatus, message)
	ctrl.eventRecorder.Event(newStorage, eventtype, reason, message)

	return newStorage, nil
}

// bind saves binding information both to the volume and the claim and marks
// both objects as Bound. Volume is saved first.
// It returns on first error, it's up to the caller to implement some retry
// mechanism.
func (ctrl *StorageController) bind(stg *sv1.Storage) error {
	// var err error
	// use updateClaim/updatedVolume to keep the original claim/volume for
	// logging in error cases.
	glog.V(4).Infof("binding storage %s to claim %s", stg.Name, storageToStorageKey(stg),stg.Parameters["mount_path"])

	return ctrl.provisionClaim(stg)
}

// provisionClaim starts new asynchronous operation to provision a claim if
// provisioning is enabled.
func (ctrl *StorageController) provisionClaim(stg *sv1.Storage) error {
	if !ctrl.enableDynamicProvisioning {
		return nil
	}

	glog.V(4).Infof("provisionClaim [%s]: started", storageToStorageKey(stg))
	// opName := fmt.Sprintf("provision-%s[%s]", storageToStorageKey(claim), string(claim.UID))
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
	stg, ok := claimObj.(*sv1.Storage)
	if !ok {
		glog.Errorf("Cannot convert provisionClaimOperation argument to claim, got %#v", claimObj)
		return fmt.Errorf("Cannnot convert storage object")
	}

	plugin, err := ctrl.findProvisionablePlugin(stg)
	if err != nil {
		ctrl.eventRecorder.Event(stg, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
  // fmt.Println(storageClass)
	connector,err :=  plugin.NewConnector(&vol.Spec{Storage: stg}, stg)
	if err != nil{
		return fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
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
			glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return nil
		}
		if !connected {
			// This is unreachable code, the volume was provisioned by an
			// internal plugin and therefore there MUST be an internal
			// plugin that deletes it.
			glog.Errorf("Error finding internal deleter for volume plugin %q", plugin.GetPluginName())
			break
		}
		// Delete failed, try again after a while.
		glog.V(3).Infof("failed to delete volume %q: %v", stg.Name, connectErr)
		time.Sleep(ctrl.createProvisionedStorageInterval)
	}

return fmt.Errorf("failed to delete volume %q: %v", stg.Name, connectErr)

}
//
// // getProvisionedVolumeNameForClaim returns PV.Name for the provisioned volume.
// // The name must be unique.
// func (ctrl *StorageController) getProvisionedVolumeNameForClaim(claim *sv1.Storage) string {
// 	return "pvc-" + string(claim.UID)
// }
//
// // scheduleOperation starts given asynchronous operation on given volume. It
// // makes sure the operation is already not running.
// func (ctrl *StorageController) scheduleOperation(operationName string, operation func() error) {
// 	glog.V(4).Infof("scheduleOperation[%s]", operationName)
//
// 	// Poke test code that an operation is just about to get started.
// 	if ctrl.preOperationHook != nil {
// 		ctrl.preOperationHook(operationName)
// 	}
//
// 	err := ctrl.runningOperations.Run(operationName, operation)
// 	if err != nil {
// 		switch {
// 		case goroutinemap.IsAlreadyExists(err):
// 			glog.V(4).Infof("operation %q is already running, skipping", operationName)
// 		case exponentialbackoff.IsExponentialBackoff(err):
// 			glog.V(4).Infof("operation %q postponed due to exponential backoff", operationName)
// 		default:
// 			glog.Errorf("error scheduling operation %q: %v", operationName, err)
// 		}
// 	}
// }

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
func (ctrl *StorageController) findProvisionablePlugin(stg *sv1.Storage) (vol.ProvisionableStoragePlugin, error) {
	// class, err := ctrl.storageLister.Get(stg.Name)
	// if err != nil {
	// 	glog.V(4).Infof("****************findProvisionablePlugin******cannot find**************%s ",stg.Name)
	// 	return nil, nil, err
	// }

	// Find a plugin for the class
	glog.V(4).Infof("****************findProvisionablePlugin********************%s ",stg.StorageType.String())
	plugin, err := ctrl.volumePluginMgr.FindStoragePluginByName(stg.StorageType.String())
	if err != nil {
		if !strings.HasPrefix(stg.StorageType.String(), "riocorp.io/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
		}
		return nil, err
	}
	return plugin, nil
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
