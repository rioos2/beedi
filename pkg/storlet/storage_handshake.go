/* Copyright (c) 2018 Rio Advancement Inc. */

package storlet

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	dcinformers "gitlab.com/rioos/beedi/pkg/client/informers/datacenter/v1"
	dclisters "gitlab.com/rioos/beedi/pkg/client/listers/datacenter/v1"
	kevents "gitlab.com/rioos/beedi/pkg/nodelet/events"
	acs "gitlab.com/rioos/beedi/pkg/storlet/actions"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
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

	syncHandler func(dc *dcv1.Datacenter) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewStorletHanshakeManager
	datacenterLister dclisters.DatacenterLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	datacenterListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	hostIP string

	hostname string

	tasks map[string][]*action.Action

	apiStorageConnectorIds map[sv1.StorageType]string

	recorder record.EventRecorder
}

// NewStorletHanshakeManager configures a replica set controller with the specified event recorder
func NewStorletHanshakeManager(
	datacenterInformer dcinformers.DatacenterInformer,
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	hostIP string,
	statusUpdateFrequency time.Duration) (*StorletHanshakeManager, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("datacenter_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	recorder := eventBroadcaster.NewRecorder(api.Scheme, v1.EventSource{Component: "storelet"})
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	sp := &StorletHanshakeManager{
		aranClient: aranClient,
		hostIP:     hostIP,
		recorder:   recorder,
		// expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "datacenter"),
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
	sp.init()
	return sp, nil
}

// Run begins watching and syncing.
func (shm *StorletHanshakeManager) Run(stopCh <-chan struct{}) {
	glog.Infof("Starting datacenter server")
	defer utilruntime.HandleCrash()
	defer shm.queue.ShutDown()
	defer glog.Infof("Shutting down  datacenter controller")

	if !WaitForCacheSyncMap("datacenter", stopCh, map[string]cache.InformerSynced{"datacenter": shm.datacenterListerSynced}) {
		return
	}

	go wait.Until(shm.worker, 2*time.Second, stopCh)

	<-stopCh
}

// callback when RS is updated
func (sp *StorletHanshakeManager) updateDatacenter(old, cur interface{}) {
	sp.enqueueDatacenter(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorletHanshakeManager) enqueueDatacenter(obj interface{}) {
	/*key, err := controller.OriginKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}*/

	if dc, ok := obj.(*dcv1.Datacenter); ok {
		glog.V(4).Infof("storage datacenter receive new %s", dc.Id)
		sp.queue.Add(obj)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorletHanshakeManager) enqueueDatacenterAfter(obj interface{}, after time.Duration) {
	/*key, err := controller.OriginKeyFunc(obj)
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

func (shm *StorletHanshakeManager) GetStorageId(stype sv1.StorageType) string {
	return shm.apiStorageConnectorIds[stype]
}

func (shm *StorletHanshakeManager) SetStorageId(stype sv1.StorageType, id string) {
	if shm.apiStorageConnectorIds == nil {
		shm.apiStorageConnectorIds = make(map[sv1.StorageType]string, 0)
	}
	oldid := shm.getStorageId(stype)
	if oldid != "" {
		glog.V(4).Infof("storage plugin %q was registered more than once", stype)
	}
	shm.apiStorageConnectorIds[stype] = id
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (shm *StorletHanshakeManager) worker() {
	if len(shm.apiStorageConnectorIds) == 0 {
		glog.V(4).Infof("wait until storage connector cache sync")
		return
	}
	for shm.processNextWorkItem() {
	}
}

func (dc *StorletHanshakeManager) processNextWorkItem() bool {
	key, quit := dc.queue.Get()
	if quit {
		return false
	}
	defer dc.queue.Done(key)

	err := dc.syncHandler(key.(*dcv1.Datacenter))
	if err == nil {
		dc.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	dc.queue.AddRateLimited(key)

	return true
}

func (shm *StorletHanshakeManager) isMyStorage(key string) bool {
	for _, id := range shm.apiStorageConnectorIds {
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
		return nodes, fmt.Errorf("Node matches not found in api server")
	}
	return nodes, nil
}

func (dc *StorletHanshakeManager) getAllNodes() (*v1.NodeList, error) {
	return dc.aranClient.CoreV1().Nodes().List(metav1.ListOptions{})
}

func (shm *StorletHanshakeManager) syncDatacenterStorage(dc *dcv1.Datacenter) error {
	glog.V(4).Infof("sync datacenter client (%s) for handshake controller", dc.Id)

	// dc, err := shm.datacenterLister.Get(key)
	// if err != nil {
	// 	return err
	// }
	if !shm.isMyStorage(dc.Storage) {
		glog.V(4).Infof("sync datacenter (%s) doesn't belongs this storage server", dc.Name)
		return nil
	}

	err := shm.doHandShake(dc)
	if err != nil {
		return err
	}
	// dc.Status.Phase = "initializing"  //
	// return shm.updateDatacenterCondition(dc, cond)
	//

	return nil
}

func (shm *StorletHanshakeManager) doHandShake(dc *dcv1.Datacenter) error {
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

	nodes, err := shm.filterDataCenterNodes(dc.Nodes)
	if err != nil {
		glog.V(4).Infof("Error filter nodes belongs to the datacenter (%s) : %v ", dc.Id, err)
		return err
	}

	var errorList []error

	for _, stgpool := range stgPools.Items {
		if isStoragePoolConditionTrue(&stgpool, sv1.DiskClusterReady) && !isStoragePoolConditionTrue(&stgpool, sv1.StoragePoolAccessReady) {
			err = shm.provideStorageAccessToNode(storage, &stgpool, nodes)
			if err != nil {
				errorList = append(errorList, err)
			}
		} else {
			glog.V(4).Info("skip storage handshake process")
		}
	}

	if len(errorList) > 0 {
		return fmt.Errorf("%s", fmt.Sprintf("%v", errorList))
	}

	return nil
}

func isStoragePoolConditionTrue(stgPool *sv1.StoragePool, ctype sv1.StorageConditionType) bool {
	if stgPool.Status == nil || len(stgPool.Status.Conditions) == 0 {
		return false
	}
	for _, cond := range stgPool.Status.Conditions {
		if cond.Type == ctype && cond.Status == sv1.ConditionTrue {
			return true
		}
	}
	return false
}

func (shm *StorletHanshakeManager) provideStorageAccessToNode(storage *sv1.Storage, stgPool *sv1.StoragePool, nodes []v1.Node) error {
	task := acs.STORAGE_HANDSHAKE_CREATE
	glog.V(4).Infof("Create  datacenter client access pipeline (%s) for pool (%s)OK", task, stgPool.Name)

	hostIps := []string{}
	nodeIDs := []string{}
	for _, node := range nodes {
		if node.ExternalIP() == "" {
			hostIps = append(hostIps, node.InternalIP())
		} else {
			hostIps = append(hostIps, node.ExternalIP())
		}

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
	args := acs.RunActionsArgs{
		Storage:     storage,
		StoragePool: stgPool,
		NodeIPs:     hostIps,
		NodeIDs:     nodeIDs,
		Provisioner: plugin,
		Phase:       stgPool.Status.Phase,
		AranClient:  shm.aranClient,
	}
	shm.recorder.Eventf(storage, nil, v1.EventTypeNormal, kevents.StorageAddToCluster, fmt.Sprintf("Create  datacenter client access pipeline (%s) for pool (%s)OK", task, stgPool.Name))

	err = pipeline.Execute(args)
	if err != nil {
		shm.recorder.Eventf(storage, nil, v1.EventTypeWarning, kevents.StorageRemoveFromCluster, fmt.Sprintf("Failed to create  datacenter client pipeline (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err))
		glog.V(4).Infof("Failed to create  datacenter client pipeline (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
		return err
	}
	glog.V(4).Infof("Create  datacenter client pipeline (%s) for storage pool (%s)OK", task, stgPool.Name)
	return nil
}

func (shm *StorletHanshakeManager) updateDatacenterCondition(dc *dcv1.Datacenter, cond *dcv1.DatacenterCondition) error {
	if cond != nil {
		dc.RemoveCondition(cond.Type)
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
		if !strings.HasPrefix(stype, "rioos.sh/") {
			return nil, fmt.Errorf("storage type doesn't have prefix rioos.sh/")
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

func (shm *StorletHanshakeManager) init() {
	if shm.tasks == nil {
		shm.tasks = make(map[string][]*action.Action, 0)
	}
	// datacenter manage tasks
	shm.tasks[acs.STORAGE_HANDSHAKE_CREATE] = []*action.Action{&acs.MakeNewConnector, &acs.GrantPoolAccessToNodes, &acs.UpdateNodesConditionStatus, &acs.UpdateStatusStoragePool}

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
