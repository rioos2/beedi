/* Copyright (c) 2017 RioCorp Inc. */

package storage

import (
	"fmt"
	"strconv"
	"time"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/meta"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	// sv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/storage/v1"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	storageinformers "gitlab.com/rioos/beedi/pkg/client/informers/storage/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	// storagelisters "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/util/goroutinemap"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	vol "gitlab.com/rioos/beedi/pkg/volume"

	"github.com/golang/glog"
)

// This file contains the controller base functionality, i.e. framework to
// process PV/PVC added/updated/deleted events. The real binding, provisioning,
// recycling and deleting is done in pv_controller.go

// ControllerParameters contains arguments for creation of a new
// PersistentVolume controller.
type ControllerParameters struct {
	RioClient                 clientset.Interface
	SyncPeriod                time.Duration
	VolumePlugins             []vol.VolumePlugin
	Cloud                     cloudprovider.Interface
	ClusterName               string
	ClassInformer             storageinformers.StoragePoolInformer
	EventRecorder             record.EventRecorder
	EnableDynamicProvisioning bool
	Mounter                   mount.Interface
}

// NewController creates a new PersistentVolume controller
func NewController(p ControllerParameters) (*StorageController, error) {
	eventRecorder := p.EventRecorder
	if eventRecorder == nil {
		broadcaster := record.NewBroadcaster()
		//	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: clientv1.New(p.RioClient.Core().RESTClient()).Events("")})
		eventRecorder = broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "storage-controller"})
	}

	controller := &StorageController{
		claims:            cache.NewStore(cache.DeletionHandlingMetaNamespaceKeyFunc),
		rioClient:         p.RioClient,
		eventRecorder:     eventRecorder,
		runningOperations: goroutinemap.NewGoRoutineMap(true /* exponentialBackOffOnError */),
		cloud:             p.Cloud,
		enableDynamicProvisioning:          p.EnableDynamicProvisioning,
		clusterName:                        p.ClusterName,
		createProvisionedStorageRetryCount: createProvisionedStorageRetryCount,
		createProvisionedStorageInterval:   createProvisionedStorageInterval,
		storageQueue:                       workqueue.NewNamed("storagepools"),
		mounter:                            mount.New(""),
	}

	if err := controller.volumePluginMgr.InitPlugins(p.VolumePlugins, controller); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for PersistentVolume Controller: %v", err)
	}

	p.ClassInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    func(obj interface{}) { controller.enqueueWork(controller.storageQueue, obj) },
			UpdateFunc: func(oldObj, newObj interface{}) { controller.enqueueWork(controller.storageQueue, newObj) },
			DeleteFunc: func(obj interface{}) { controller.enqueueWork(controller.storageQueue, obj) },
		},
		p.SyncPeriod,
	)

	controller.storagePoolLister = p.ClassInformer.Lister()
	controller.storagePoolListerSynced = p.ClassInformer.Informer().HasSynced
	return controller, nil
}

// // initializeCaches fills all controller caches with initial data from etcd in
// // order to have the caches already filled when first addClaim/addVolume to
// // perform initial synchronization of the controller.
// func (ctrl *StorageController) initializeCaches(storageLister storagelisters.StorageLister) {
// 	storageList, err := storageLister.List(labels.Everything())
// 	if err != nil {
// 		glog.Errorf("StorageController can't initialize caches: %v", err)
// 		return
// 	}
// 	for _, storage := range storageList {
// 		clone, err := api.Scheme.DeepCopy(storage)
// 		if err != nil {
// 			glog.Errorf("error cloning storage %q: %v", storage.Name, err)
// 			continue
// 		}
// 		storageClone := clone.(*sv1.Storage)
// 		if _, err = ctrl.storeVolumeUpdate(storageClone); err != nil {
// 			glog.Errorf("error updating storage cache: %v", err)
// 		}
// 	}
//
// 	glog.V(4).Infof("controller initialized")
// }

// enqueueWork adds volume or claim to given work queue.
func (ctrl *StorageController) enqueueWork(queue workqueue.Interface, obj interface{}) {
	glog.V(4).Infof("enqueued %q for sync")
	// Beware of "xxx deleted" events
	if unknown, ok := obj.(cache.DeletedFinalStateUnknown); ok && unknown.Obj != nil {
		obj = unknown.Obj
	}
	objName, err := controller.KeyFunc(obj)
	if err != nil {
		glog.Errorf("failed to get key from object: %v", err)
		return
	}
	glog.V(5).Infof("enqueued %q for sync", objName)
	queue.Add(objName)
}

func (ctrl *StorageController) storeStorageUpdate(storage interface{}) (bool, error) {
	return storeObjectUpdate(ctrl.storages.store, storage, "storage")
}

// updateClaim runs in worker thread and handles "claim added",
// "claim updated" and "periodic sync" events.
func (ctrl *StorageController) updateStorage(storage *sv1.StoragePool) {
	glog.V(4).Infof(" sync storage %s ", storagePoolKey(storage))
	// Store the new claim version in the cache and do not process it if this is
	// an old version.
	// new, err := ctrl.storeStorageUpdate(storage)
	// if err != nil {
	// 	glog.Errorf("%v", err)
	// }
	// if !new {
	// 	return
	// }
	// glog.V(4).Infof(" new storage %s sync ", storageToStorageKey(storage))

	err := ctrl.syncStorage(storage)
	if err != nil {
		if errors.IsConflict(err) {
			// Version conflict error happens quite often and the controller
			// recovers from it easily.
			glog.V(3).Infof("could not sync claim %q: %+v", storagePoolKey(storage), err)
		} else {
			glog.Errorf("could not sync volume %q: %+v", storagePoolKey(storage), err)
		}
	}
}

//
// // deleteClaim runs in worker thread and handles "claim deleted" event.
// func (ctrl *StorageController) deleteClaim(claim *v1.PersistentVolumeClaim) {
// 	_ = ctrl.claims.Delete(claim)
// 	glog.V(4).Infof("claim %q deleted", storageToStorageKey(claim))
//
// 	// sync the volume when its claim is deleted.  Explicitly sync'ing the
// 	// volume here in response to claim deletion prevents the volume from
// 	// waiting until the next sync period for its Release.
// 	volumeName := claim.Spec.VolumeName
// 	glog.V(5).Infof("deleteClaim[%s]: scheduling sync of volume %q", storageToStorageKey(claim), volumeName)
// 	ctrl.assemblyQueue.Add(volumeName)
// }
//
// Run starts all of this controller's control loops
func (ctrl *StorageController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer ctrl.storageQueue.ShutDown()

	glog.Infof("Starting storage controller")
	defer glog.Infof("Shutting down storage controller")

	if !controller.WaitForCacheSync("storage", stopCh, ctrl.storagePoolListerSynced) {
		return
	}

	// ctrl.initializeCaches(ctrl.storageLister)

	go wait.Until(ctrl.storageWorker, time.Second, stopCh)

	<-stopCh
}

// storageWorker processes items from aFactoryQueue. It must run only once,
// syncClaim is not reentrant.
func (ctrl *StorageController) storageWorker() {
	workFunc := func() bool {
		keyObj, quit := ctrl.storageQueue.Get()
		if quit {
			return true
		}
		defer ctrl.storageQueue.Done(keyObj)
		key := keyObj.(string)
		glog.V(4).Infof("storageWorker [%s]", key)

		// namespace, name, err := cache.SplitMetaNamespaceKey(key)
		// if err != nil {
		// 	glog.V(4).Infof("error getting namespace & name of claim %q to get claim from informer: %v", key, err)
		// 	return false
		// }
		storage, err := ctrl.storagePoolLister.Get(key)
		if err == nil {
			// The claim still exists in informer cache, the event must have
			// been add/update/sync
			ctrl.updateStorage(storage)
			return false
		}
		if !errors.IsNotFound(err) {
			glog.V(2).Infof("error getting claim %q from informer: %v", key, err)
			return false
		}

		// // The claim is not in informer cache, the event must have been "delete"
		// claimObj, found, err := ctrl.claims.GetByKey(key)
		// if err != nil {
		// 	glog.V(2).Infof("error getting claim %q from cache: %v", key, err)
		// 	return false
		// }
		// if !found {
		// 	// The controller has already processed the delete event and
		// 	// deleted the claim from its cache
		// 	glog.V(2).Infof("deletion of claim %q was already processed", key)
		// 	return false
		// }
		// claim, ok := claimObj.(*v1.PersistentVolumeClaim)
		// if !ok {
		// 	glog.Errorf("expected claim, got %+v", claimObj)
		// 	return false
		// }
		// ctrl.deleteClaim(claim)
		return false
	}
	for {
		if quit := workFunc(); quit {
			glog.Infof("claim worker queue shutting down")
			return
		}
	}
}

//
// // setClaimProvisioner saves
// // claim.Annotations[annStorageProvisioner] = class.Provisioner
// func (ctrl *StorageController) setClaimProvisioner(claim *v1.PersistentVolumeClaim, class *storage.Storage) (*v1.PersistentVolumeClaim, error) {
// 	if val, ok := claim.Annotations[annStorageProvisioner]; ok && val == class.Provisioner {
// 		// annotation is already set, nothing to do
// 		return claim, nil
// 	}
//
// 	// The volume from method args can be pointing to watcher cache. We must not
// 	// modify these, therefore create a copy.
// 	clone, err := api.Scheme.DeepCopy(claim)
// 	if err != nil {
// 		return nil, fmt.Errorf("Error cloning pv: %v", err)
// 	}
// 	claimClone, ok := clone.(*v1.PersistentVolumeClaim)
// 	if !ok {
// 		return nil, fmt.Errorf("Unexpected claim cast error : %v", claimClone)
// 	}
// 	metav1.SetMetaDataAnnotation(&claimClone.ObjectMeta, annStorageProvisioner, class.Provisioner)
// 	newClaim, err := ctrl.rioClient.Core().PersistentVolumeClaims(claim.Namespace).Update(claimClone)
// 	if err != nil {
// 		return newClaim, err
// 	}
// 	_, err = ctrl.storeClaimUpdate(newClaim)
// 	if err != nil {
// 		return newClaim, err
// 	}
// 	return newClaim, nil
// }
//
// // Stateless functions
//
// func getClaimStatusForLogging(claim *v1.PersistentVolumeClaim) string {
// 	bound := metav1.HasAnnotation(claim.ObjectMeta, annBindCompleted)
// 	boundByController := metav1.HasAnnotation(claim.ObjectMeta, annBoundByController)
//
// 	return fmt.Sprintf("phase: %s, bound to: %q, bindCompleted: %v, boundByController: %v", claim.Status.Phase, claim.Spec.VolumeName, bound, boundByController)
// }
//
// func getVolumeStatusForLogging(volume *v1.PersistentVolume) string {
// 	boundByController := metav1.HasAnnotation(volume.ObjectMeta, annBoundByController)
// 	claimName := ""
// 	if volume.Spec.ClaimRef != nil {
// 		claimName = fmt.Sprintf("%s/%s (uid: %s)", volume.Spec.ClaimRef.Namespace, volume.Spec.ClaimRef.Name, volume.Spec.ClaimRef.UID)
// 	}
// 	return fmt.Sprintf("phase: %s, bound to: %q, boundByController: %v", volume.Status.Phase, claimName, boundByController)
// }
//
// // isVolumeBoundToClaim returns true, if given volume is pre-bound or bound
// // to specific claim. Both claim.Name and claim.Namespace must be equal.
// // If claim.UID is present in volume.Spec.ClaimRef, it must be equal too.
// func isVolumeBoundToClaim(volume *v1.PersistentVolume, claim *v1.PersistentVolumeClaim) bool {
// 	if volume.Spec.ClaimRef == nil {
// 		return false
// 	}
// 	if claim.Name != volume.Spec.ClaimRef.Name || claim.Namespace != volume.Spec.ClaimRef.Namespace {
// 		return false
// 	}
// 	if volume.Spec.ClaimRef.UID != "" && claim.UID != volume.Spec.ClaimRef.UID {
// 		return false
// 	}
// 	return true
// }

// storeObjectUpdate updates given cache with a new object version from Informer
// callback (i.e. with events from etcd) or with an object modified by the
// controller itself. Returns "true", if the cache was updated, false if the
// object is an old version and should be ignored.
func storeObjectUpdate(store cache.Store, obj interface{}, className string) (bool, error) {
	objName, err := controller.KeyFunc(obj)
	if err != nil {
		return false, fmt.Errorf("Couldn't get key for object %+v: %v", obj, err)
	}
	oldObj, found, err := store.Get(obj)
	if err != nil {
		return false, fmt.Errorf("Error finding %s %q in controller cache: %v", className, objName, err)
	}

	objAccessor, err := meta.Accessor(obj)
	if err != nil {
		return false, err
	}

	if !found {
		// This is a new object
		glog.V(4).Infof("storeObjectUpdate: adding %s %q, version %s", className, objName, objAccessor.GetResourceVersion())
		if err = store.Add(obj); err != nil {
			return false, fmt.Errorf("Error adding %s %q to controller cache: %v", className, objName, err)
		}
		return true, nil
	}

	oldObjAccessor, err := meta.Accessor(oldObj)
	if err != nil {
		return false, err
	}

	objResourceVersion, err := strconv.ParseInt(objAccessor.GetResourceVersion(), 10, 64)
	if err != nil {
		return false, fmt.Errorf("Error parsing ResourceVersion %q of %s %q: %s", objAccessor.GetResourceVersion(), className, objName, err)
	}
	oldObjResourceVersion, err := strconv.ParseInt(oldObjAccessor.GetResourceVersion(), 10, 64)
	if err != nil {
		return false, fmt.Errorf("Error parsing old ResourceVersion %q of %s %q: %s", oldObjAccessor.GetResourceVersion(), className, objName, err)
	}

	// Throw away only older version, let the same version pass - we do want to
	// get periodic sync events.
	if oldObjResourceVersion > objResourceVersion {
		glog.V(4).Infof("storeObjectUpdate: ignoring %s %q version %s", className, objName, objAccessor.GetResourceVersion())
		return false, nil
	}

	glog.V(4).Infof("storeObjectUpdate updating %s %q with version %s", className, objName, objAccessor.GetResourceVersion())
	if err = store.Update(obj); err != nil {
		return false, fmt.Errorf("Error updating %s %q in controller cache: %v", className, objName, err)
	}
	return true, nil
}
