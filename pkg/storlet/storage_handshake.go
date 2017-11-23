/* Copyright (c) 2017 RioCorp Inc. */

package storlet

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	dcinformers "gitlab.com/rioos/beedi/pkg/client/informers/datacenter/v1"
	dclisters "gitlab.com/rioos/beedi/pkg/client/listers/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	 "gitlab.com/rioos/beedi/pkg/util/slice"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/pkg/action"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 5
)

// StorletHanshakeManager is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type StorletHanshakeManager struct {
	aranClient clientset.Interface
	// To allow injection of syncDatacenter for testing.

	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewStorletHanshakeManager
	datacenterLister dclisters.DataCenterLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	datacenterListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	updates <-chan StorageUpdate

	hostIP string

	hostname string

	tasks map[string][]*action.Action

	apiStorageConnectorIds map[sv1.StorageType]string
}

// NewStorletHanshakeManager configures a replica set controller with the specified event recorder
func NewStorletHanshakeManager(
	datacenterInformer dcinformers.DatacenterInformer,
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	statusUpdateFrequency time.Duration,
	updates <-chan StorageUpdate) (*StorletHanshakeManager, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("datacenter_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	sp := &StorletHanshakeManager{
		aranClient: aranClient,
		// expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "datacenter"),
		updates: updates,
	}

	if err := sp.volumePluginMgr.InitPlugins(volumePlugins, sp); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for Datacenter Controller: %v", err)
	}

	datacenterInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    sp.enqueueDatacenter,
		UpdateFunc: sp.updateDatacenter,
		DeleteFunc: sp.enqueueDatacenter,
	})

	sp.datacenterLister = datacenterInformer.Lister()
	sp.datacenterListerSynced = datacenterInformer.Informer().HasSynced

	sp.syncHandler = sp.syncDatacenterStorage

	return sp, nil
}

// Run begins watching and syncing.
func (shm *StorletHanshakeManager) Run(stopCh <-chan struct{}) {
	glog.Infof("Starting datacenter server")
	defer utilruntime.HandleCrash()
	defer shm.queue.ShutDown()
	defer glog.Infof("Shutting down  datacenter controller")

	if !controller.WaitForCacheSync("datacenter", stopCh, shm.datacenterListerSynced) {
		return
	}

	go wait.Until(func() { shm.listen(shm.updates) }, 0, wait.NeverStop)

	if len(shm.apiStorageConnectorIds) == 0 {
		glog.V(4).Infof("wait until storage connector cache sync")
		return
	}

	go wait.Until(shm.worker, time.Second, stopCh)

	<-stopCh
}

// callback when RS is updated
func (sp *StorletHanshakeManager) updateDatacenter(old, cur interface{}) {
	sp.enqueueDatacenter(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorletHanshakeManager) enqueueDatacenter(obj interface{}) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if dc, ok := obj.(*dcv1.Datacenter); ok {
		sp.queue.Add(dc.Id)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorletHanshakeManager) enqueueDatacenterAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}
	sp.queue.AddAfter(key, after)*/

	if dc, ok := obj.(*dcv1.Datacenter); ok {
		sp.queue.AddAfter(dc.Id, after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (sp *StorletHanshakeManager) worker() {
	for sp.processNextWorkItem() {
	}
}

func (dc *StorletHanshakeManager) processNextWorkItem() bool {
	key, quit := dc.queue.Get()
	if quit {
		return false
	}
	defer dc.queue.Done(key)

	err := dc.syncHandler(key.(string))
	if err == nil {
		dc.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	dc.queue.AddRateLimited(key)

	return true
}

func (shm *StorletHanshakeManager) isMyStorage(key string) bool {
	for _,id := range shm.apiStorageConnectorIds {
		if key == id {
			return true
		}
	}
	return false
}

func (dc *StorletHanshakeManager) filterDataCenterNodes(ids []string) ([]v1.Node, error) {
	nodes := make([]v1.Node, 0)
	nodelist, err := dc.getAllNodes()
	if err != nil {
		return nodes, err
	}
	for _, node := range nodelist.Items {
		if slice.ContainsString(ids, node.Id) {
			nodes = append(nodes, node)
		}
	}
	if len(nodes) < 1 {
		return nodes, fmt.Errorf("node matches found in api server")
	}
	return nodes, nil
}

func (dc *StorletHanshakeManager) getAllNodes() (*v1.NodeList, error) {
	return dc.aranClient.CoreV1().Nodes().List(metav1.ListOptions{})
}

func (ac *StorletHanshakeManager) syncDatacenterStorage(key string) error {
	glog.V(4).Infof("sync storage pool (%s) for storagepool controller", key)

	dc, err := ac.datacenterLister.Get(key)
	if err != nil {
		return err
	}
	if dc.Status.Phase == "pending" {
		cond := &dcv1.DatacenterCondition{
			ConditionType: dcv1.StorageAccessReady,
			Status:        dcv1.ConditionFalse,
		}
		err = ac.doHandShake(dc)
		if err != nil {
			cond.Message = "failed to grand access to nodes"
			cond.Reason = err.Error()
		} else {
			cond.Status = dcv1.ConditionTrue
			cond.Message = "failed to grand access to nodes"
		}
    dc.Status.Phase = "initializing"  //
		return ac.updateDatacenterCondition(dc, cond)
	} else {
		glog.V(4).Infof("Unable to handle %s state of datacenter", dc.Status.Phase)
	}

	return nil
}

func (shm *StorletHanshakeManager) doHandShake(dc *dcv1.Datacenter) error {
	if !shm.isMyStorage(dc.Storage) {
		glog.V(4).Infof("sync datacenter (%s) doesn't belongs this storage server", dc.Name)
		return nil
	}

	storage, err := shm.getStorage(dc.Storage)
	if err != nil {
		glog.V(4).Infof("Error get storage connector %s : %v ", dc.Storage, err)
		return err
	}

	stgPools, err := shm.getStoragePools(dc.Storage)
	if err != nil {
		glog.V(4).Infof("Error get storage connector's (%s) pools : %v ", dc.Storage, err)
		return err
	}

	if storage.Type == sv1.LocalStorage && len(stgPools.Items) == 0 {
		glog.V(4).Infof("local storage (%s) doesn't have any pools : ", dc.Storage)
		return nil
	}

	nodes, err := shm.filterDataCenterNodes(dc.Nodes)
	if err != nil {
		glog.V(4).Infof("Error filter nodes belongs to the datacenter (%s) : %v ", dc.Id, err)
		return err
	}

	var errorList []error

	for _, stgpool := range stgPools.Items {
		err = shm.provideStorageAccessToNode(storage, &stgpool, nodes)
		if err != nil {
			errorList = append(errorList, err)
		}
	}
	if len(errorList) > 0 {
		return fmt.Errorf("%s", fmt.Sprintf("%v", errorList))
	}

	return nil
}

func (shm *StorletHanshakeManager) provideStorageAccessToNode(storage *sv1.Storage, stgPool *sv1.StoragePool, nodes []v1.Node) error {
	task := STORAGE_HANDSHAKE_CREATE
	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)

	hostIps := []string{}
	nodeIDs := []string{}
	for _, node := range nodes {
		hostIps = append(hostIps, node.InternalIP())
		nodeIDs = append(nodeIDs, node.Id)
	}

	plugin, err := shm.findProvisionablePlugin(storage.Type)
	if err != nil {
		return err
	}

	actions, err := shm.getTask(task)
	if err != nil {
		return err
	}

	pipeline := action.NewPipeline(actions...)
	args := runActionsArgs{
		storage:     storage,
		storagePool: stgPool,
		nodeIPs:     hostIps,
		nodeIDs:     nodeIDs,
		provisioner: plugin,
		phase:       stgPool.Status.Phase,
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.V(4).Infof("--- create storage pool pipeline (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
		return err
	}

	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
	return nil
}

func (shm *StorletHanshakeManager) updateDatacenterCondition(dc *dcv1.Datacenter, cond *dcv1.DatacenterCondition) error {
	if cond != nil {
		dc.RemoveCondition(cond.ConditionType)
	}
	dc.Status.Conditions = append(dc.Status.Conditions, *cond)
	return shm.updateDatacenterStatus(dc)
}

func (shm *StorletHanshakeManager) updateDatacenterAPI(dc *dcv1.Datacenter) error {
	_, err := shm.aranClient.DatacenterV1().Datacenters().Update(dc)
	return err
}

func (shm *StorletHanshakeManager) updateDatacenterStatus(dc *dcv1.Datacenter) error {
	_, err := shm.aranClient.DatacenterV1().Datacenters().UpdateStatus(dc)
	return err
}

func (shm *StorletHanshakeManager) getStorage(id string) (*sv1.Storage, error) {
	return shm.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
}

func (shm *StorletHanshakeManager) getStoragePools(connector_id string) (*sv1.StoragePoolList, error) {
	return shm.aranClient.StorageV1().StoragePools().List(connector_id)
}

func (shm *StorletHanshakeManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	stype := stgtype.String()
	plugin, err := shm.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "riocorp.io/") {
			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
		}
		return nil, err
	}
	return plugin, nil
}

func (sc *StorletHanshakeManager) getStorageId(stype sv1.StorageType) string {
	// sc.mutex.Lock()
	// defer sc.mutex.Unlock()
	if id, found := sc.apiStorageConnectorIds[stype]; found {
		glog.V(4).Infof("storage plugin %q was registered more than once", stype)
		return id
	}

	return ""
}

func (shm *StorletHanshakeManager) setStorageId(id string, stype sv1.StorageType) {
	// shm.mutex.Lock()
	// defer shm.mutex.Unlock()
	oldid := shm.getStorageId(stype)
	if oldid != "" {
		glog.V(4).Infof("storage plugin %q was registered more than once", stype)
		return
	}
	shm.apiStorageConnectorIds[stype] = id
	glog.V(1).Infof("Loaded storage plugin %q", stype)
}

func (spm *StorletHanshakeManager) listen(listenChannel <-chan StorageUpdate) {
	for updates := range listenChannel {
		glog.V(4).Infof("storage pool manager listener receives an storage update")
		for _, sc := range updates.StorageConnectors {
			if id := spm.getStorageId(sc.Type); id == "" {
				spm.Merge(sc.Id, sc.Type)
			}
		}
	}
}

//
func (shm *StorletHanshakeManager) Merge(id string, stype sv1.StorageType) {
	shm.setStorageId(id, stype)
}

func (shm *StorletHanshakeManager) getTask(name string) ([]*action.Action, error) {
	var ok bool
	actions := make([]*action.Action, 0)
	actions, ok = shm.tasks[name]
	if !ok {
		return actions, fmt.Errorf("No such task (%s) group initialized", name)
	}
	return actions, nil
}
