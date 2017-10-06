// Copyright (c) 2017 RioCorp Inc.

package assembly

import (
	"fmt"
	"time"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	// dcinformers "gitlab.com/rioos/beedi/pkg/client/informers/datacenter/v1"
	// storageinformers "gitlab.com/rioos/beedi/pkg/client/informers/storages/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	// slisters "gitlab.com/rioos/beedi/pkg/client/listers/storage/v1"
	// dclisters "gitlab.com/rioos/beedi/pkg/client/listers/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientv1 "k8s.io/api/core/v1"
	"k8s.io/api/core/v1"
	sv1 "k8s.io/api/storage/v1"
	dcv1 "k8s.io/api/datacenter/v1"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/util/clone"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 1
)

// AssemblyController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type AssemblyController struct {
	aranClient clientset.Interface
	// podControl controller.PodControlInterface
	// A ReplicaSet is temporarily suspended after creating/deleting these many replicas.
	// It resumes normal action after observing the watch events for them.
	burstReplicas int
	// To allow injection of syncAssembly for testing.
	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewAssemblyController
	assemblyLister corelisters.AssemblyLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr         vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval   time.Duration

	cloner  clone.Interface
}

// NewAssemblyController configures a replica set controller with the specified event recorder
func NewAssemblyController(
	assemblyInformer coreinformers.AssemblyInformer,
	volumePlugins             []vol.VolumePlugin,
	aranClient clientset.Interface,
	burstReplicas int) (*AssemblyController, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("assembly_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	acc := &AssemblyController{
		aranClient:    aranClient,
		burstReplicas: burstReplicas,
		expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue:         workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "assembly"),
	}

	if err := acc.volumePluginMgr.InitPlugins(volumePlugins, acc); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for PersistentVolume Controller: %v", err)
	}

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    acc.enqueueAssembly,
		UpdateFunc: acc.updateAssembly,
		DeleteFunc: acc.enqueueAssembly,
	})

	acc.assemblyLister = assemblyInformer.Lister()
	acc.assemblyListerSynced = assemblyInformer.Informer().HasSynced

	acc.syncHandler = acc.syncAssembly
	return acc, nil
}

// Run begins watching and syncing.
func (acc *AssemblyController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer acc.queue.ShutDown()

	glog.Infof("Starting assembly controller")

	defer glog.Infof("Shutting down  assembly controller")

	if !controller.WaitForCacheSync("assembly", stopCh, acc.assemblyListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(acc.worker, time.Second, stopCh)
	}

	<-stopCh
}

// callback when RS is updated
func (acc *AssemblyController) updateAssembly(old, cur interface{}) {
	acc.enqueueAssembly(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (acc *AssemblyController) enqueueAssembly(obj interface{}) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if asm, ok := obj.(*clientv1.Assembly); ok {
		acc.queue.Add(asm.Id)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (acc *AssemblyController) enqueueAssemblyAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	acc.queue.AddAfter(key, after)*/

	if asm, ok := obj.(*clientv1.Assembly); ok {
		acc.queue.AddAfter(asm.Id, after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (acc *AssemblyController) worker() {
	for acc.processNextWorkItem() {
	}
}

func (acc *AssemblyController) processNextWorkItem() bool {
	key, quit := acc.queue.Get()
	if quit {
		return false
	}
	defer acc.queue.Done(key)

	err := acc.syncHandler(key.(string))
	if err == nil {
		acc.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	acc.queue.AddRateLimited(key)

	return true
}

func (ac *AssemblyController) syncAssembly(key string) error {
	glog.V(4).Infof("sync assembly (%s) for assembly controller",key)
	/*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}*/

	/*MEGAM*/
	/* when we get assemblies filter by namespace then using following lister*/
	//assembly, err := acc.assemblyLister.Assemblys(namespace).Get(name)
	assembly, err := ac.assemblyLister.Get(key)
	if err != nil {
		return err
	}

	if assembly.IsContainer() {
		glog.V(4).Infof("sync  assembly (%s) storage skip for container ",assembly.Name)
		return nil
	}

	if assembly.Status.Phase == clientv1.AssemblyPending {

		dest, err := ac.createAssemblyStorage(assembly)
		if err != nil {

			glog.V(4).Infof("Error create assembly (%s) storage : %v ",assembly.Name, err)
			cond := &v1.AssemblyCondition{
				ConditionType: v1.AssemblyStorageReady,
				Status: v1.ConditionFalse,
				Message: "error creating vm storage",
				Reason: err.Error(),
			}
			ac.removeCondition(assembly, v1.AssemblyStorageReady)
      if err := ac.UpdateAssemblyConditionStatus(assembly, cond); err != nil {
			  glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ",assembly.Name, cond.ConditionType, err)
				return err
			}
			return err
		}
		vols := make([]v1.AssemblyVolume, 0)
		val := len(assembly.Volumes)

		vol := v1.AssemblyVolume{Id: "0", VolumeTarget: dest, VolumeType: "disk"}
		if val > 0 {
			assembly.Volumes = append(assembly.Volumes, vol)
		} else {
			vols = append(vols, vol)
			assembly.Volumes = vols
		}

	//  assembly.ObjectMeta.Labels = map[string]string{"root-disk": dest}
	 assembly.Status.Phase = v1.AssemblyLaunchable
   cond := &v1.AssemblyCondition{
			ConditionType: v1.AssemblyStorageReady,
			Status: v1.ConditionTrue,
			Message: "Assembly storage created",
			Reason: "Storage Available",
		}
		ac.removeCondition(assembly, v1.AssemblyStorageReady)
		err = ac.UpdateAssemblyConditionStatus(assembly, cond)
		if err != nil {
			glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ",assembly.Name, cond.ConditionType, err)
		}

		err = ac.updateAssemblyAPI(assembly)
		if err != nil {
			glog.V(4).Infof("Error updating assembly (%s) : %v ",assembly.Name, err)
		}
		return nil
	}

	return nil
}

func (ac *AssemblyController) removeCondition(assembly *v1.Assembly, asmCond v1.AssemblyConditionType) {
	copyCond := make([]v1.AssemblyCondition, 0)
	for _, c := range assembly.Status.Conditions {
   if c.ConditionType != asmCond {
     copyCond = append(copyCond, c)
	 }
	}
	assembly.Status.Conditions = copyCond
}

func (ac *AssemblyController) createAssemblyStorage(assembly *v1.Assembly) (string , error) {
	region := assembly.Region()
	dc, err := ac.getDatacenter(region)
	if err != nil {
		glog.V(4).Infof("****************getDC******cannot find**************%s ",region)
		return "", err
	}
	storageId := dc.Storage
	storage, err := ac.getStorage(storageId)
	if err != nil {
		glog.V(4).Infof("****************getStorage******cannot find**************%s ",storage.Name)
		return "", err
	}

  stgPool,err := ac.filerStoragePools(storageId, assembly.Storage())
	if err != nil {
		glog.V(4).Infof("****************filerStoragePools******cannot find**************%s ",storage.Name)
		return "", err
	}

  plugin, err :=  ac.findProvisionablePlugin(storage.StorageType.String())
	if err != nil {
		glog.V(4).Infof("****************StoragePlugin******cannot find**************%s ",storage.Name)
		return "", err
	}
	conn, err := plugin.NewConnector(&vol.Spec{Storage: storage, StoragePool: stgPool})
	src := assembly.GetImageName()
	if err := conn.IsExist(src); err != nil {
		glog.V(4).Infof("****************source image ******cannot find**************%s ",src)
		return "", err
	}
	root_disk := "disk-0"
  // assembly.Status.Phase = clientv1.AssemblyInitializing
	// cond := &v1.AssemblyCondition{
	// 	 ConditionType: v1.AssemblyStorageReady,
	// 	 Status: v1.ConditionFalse,
	// 	 Message: "Assembly storage tring to create",
	// 	 Reason: "Storage Prologing",
	//  }
	//  err = ac.UpdateAssemblyConditionStatus(assembly, cond)
	//  if err != nil {
	// 	 glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ",assembly.Name, cond.ConditionType, err)
	//  }
	dest, err := conn.Clone(src, root_disk, assembly.Id)
	if err != nil {
    glog.V(4).Infof("****************StoragePlugin******cannot find**************%s ",storage.Name)
    return "", err
	}
  return dest, err
}

func (ac *AssemblyController) filerStoragePools(storageId, requireSize string) (*sv1.StoragePool, error) {
	stroagePools, err := ac.getStoragePools(storageId)
	if err != nil {
		glog.V(4).Infof("****************getStoragePoolList******cannot find**************%s ",storageId)
		return nil, err
	}
	if len(stroagePools.Items) < 1 {
    return nil, fmt.Errorf("storage (%s) doesn't have any pool",storageId)
	}
	for _, item := range stroagePools.Items {
     if ac.isStorageAvail(item, requireSize) {
			 return &item, nil
		 }
	}
  return nil, fmt.Errorf("storage doesn't have sufficient storage")
}

func (ac *AssemblyController) isStorageAvail(pool sv1.StoragePool, requireSize string) bool {
	return true
}

func (ac *AssemblyController) UpdateAssemblyConditionStatus(assembly *v1.Assembly, cond *v1.AssemblyCondition) error {
	assembly.Status.Conditions = append(assembly.Status.Conditions, *cond)
  return ac.updateAssemblyStatus(assembly)
}

func (ac *AssemblyController) updateAssemblyAPI(assembly *v1.Assembly) error {
	_, err := ac.aranClient.CoreV1().Assemblys().Update(assembly)
  return err
}

func (ac *AssemblyController) updateAssemblyStatus(assembly *v1.Assembly) error {
	_, err := ac.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
  return err
}

func (ac *AssemblyController) getDatacenter(id string) (*dcv1.Datacenter, error) {
	dc, err := ac.aranClient.DatacenterV1().Datacenters().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
  return dc, nil
}

func (ac *AssemblyController) getStorage(id string) (*sv1.Storage, error) {
	storage, err := ac.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
  return storage, nil
}

func (ac *AssemblyController) getStoragePools(id string) (*sv1.StoragePoolList, error) {
  return ac.aranClient.StorageV1().StoragePools().List(id)
}

func (ac *AssemblyController) findProvisionablePlugin(stype string) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	glog.V(4).Infof("****************findProvisionablePlugin********************%s ",stype)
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
