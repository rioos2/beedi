/* Copyright (c) 2017 RioCorp Inc. */

package datacenter

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	dcinformers "gitlab.com/rioos/beedi/pkg/client/informers/datacenter/v1"
	dclisters "gitlab.com/rioos/beedi/pkg/client/listers/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"k8s.io/api/core/v1"
	dcv1 "k8s.io/api/datacenter/v1"
	sv1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/rioos/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	// "gitlab.com/rioos/beedi/pkg/util/clone"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	"gitlab.com/rioos/beedi/pkg/nodelet/storagepool"
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a ReplicaSet's status.
	statusUpdateRetries = 5
)

// DatacenterController is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type DatacenterController struct {
	aranClient clientset.Interface
	// To allow injection of syncDatacenter for testing.

	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewDatacenterController
	datacenterLister dclisters.DatacenterLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	datacenterListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	isStorage bool

	storageType sv1.StorageType

	hostIP string

	hostname string

	apiStorageConnectorId string
}

// NewDatacenterController configures a replica set controller with the specified event recorder
func NewDatacenterNodeController(
	datacenterInformer dcinformers.DatacenterInformer,
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	isStorage bool,
	statusUpdateFrequency time.Duration) (*DatacenterController, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("datacenter_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	sp := &DatacenterController{
		aranClient: aranClient,
		isStorage:  isStorage,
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
	if sp.isStorage {
		sp.syncHandler = sp.syncDatacenterStorage
	} else {
		sp.syncHandler = sp.syncDatacenterCompute
	}

	return sp, nil
}

// Run begins watching and syncing.
func (sp *DatacenterController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer sp.queue.ShutDown()
	defer glog.Infof("Shutting down  datacenter controller")

	glog.Infof("Starting datacenter server")

	if !controller.WaitForCacheSync("datacenter", stopCh, sp.datacenterListerSynced) {
		return
	}

	if sp.isStorage && storagepool.RioApiStorageConnectorID == "" {
		glog.V(4).Infof("stroage controller not yet ready wait untill storage ready ")
		return
	} else {
		if nodelet.RioApiNodeID == "" {
			glog.V(4).Infof("Nodelet not yet ready wait untill nodelet ready ")
			return
		}
	}

	go wait.Until(sp.worker, time.Second, stopCh)

	<-stopCh
}

// callback when RS is updated
func (sp *DatacenterController) updateDatacenter(old, cur interface{}) {
	sp.enqueueDatacenter(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *DatacenterController) enqueueDatacenter(obj interface{}) {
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
func (sp *DatacenterController) enqueueDatacenterAfter(obj interface{}, after time.Duration) {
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
func (sp *DatacenterController) worker() {
	for sp.processNextWorkItem() {
	}
}

func (dc *DatacenterController) processNextWorkItem() bool {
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

func (dcc *DatacenterController) isMyStorage(key string) bool {
	return key == storagepool.RioApiStorageConnectorID
}

func (dcc *DatacenterController) isContainMyNode(nodes []string) bool {
	for _, node := range nodes {
		if node == nodelet.RioApiNodeID {
			return true
		}
	}
	return false
}

func (dc *DatacenterController) filterDataCenterNodes(ids []string) ([]v1.Node, error) {
	nodes := make([]v1.Node, 0)
	nodelist, err := dc.getAllNodes()
	if err != nil {
		return nodes, err
	}
	for _, node := range nodelist.Items {
		if stringContaines(ids, node.Id) {
			nodes = append(nodes, node)
		}
	}
	if len(nodes) < 1 {
		return nodes, fmt.Errorf("node matches found in api server")
	}
	return nodes, nil
}

func stringContaines(slice []string, item string) bool {
	for _, str := range slice {
		if str == item {
			return true
		}
	}
	return false
}

func (dc *DatacenterController) getAllNodes() (*v1.NodeList, error) {
	return dc.aranClient.CoreV1().Nodes().List(metav1.ListOptions{})
}

func (dc *DatacenterController) getMyNodes() (*v1.Node, error) {
	return dc.aranClient.CoreV1().Nodes().Get(nodelet.RioApiNodeID, metav1.GetOptions{})
}

func (ac *DatacenterController) syncDatacenterCompute(key string) error {
	glog.V(4).Infof("sync stroage pool (%s) for storagepool controller", key)
	dc, err := ac.datacenterLister.Get(key)
	if err != nil {
		return err
	}

	if !ac.isContainMyNode(dc.Nodes) {
		glog.V(4).Infof("sync datacenter (%s) doesn't belongs this nodelet server", key)
		return nil
	}

	storage, err := ac.getStorage(dc.Storage)
	if err != nil {
		glog.V(4).Infof("Error get storage connector %s : %v ", dc.Storage, err)
		return err
	}

	stgPools, err := ac.getStoragePools(dc.Storage)
	if err != nil {
		glog.V(4).Infof("Error get storage connector's (%s) pools : %v ", dc.Storage, err)
		return err
	}
	node, err := ac.getMyNodes()
	if err != nil {
		glog.V(4).Infof("Error get nodelet (%s) : %v ", ac.hostIP, err)
		return err
	}

	var errorList []error
	var errorStr string
	cond := v1.NodeCondition{
		Type:   v1.NodeStorageConnectionReady,
		Status: v1.ConditionFalse,
	}

	for _, stgpool := range stgPools.Items {
		err = ac.connectToStorageServer(storage, &stgpool)
		if err != nil {
			errorList = append(errorList, err)
			errorStr = strings.Join([]string{errorStr, ",  "}, err.Error())
		}
	}
	if len(errorList) > 0 {
		glog.V(4).Infof("Error create storagepool (%s) storage : %v ", storage.Name, err)
		cond.Status = v1.ConditionFalse
		cond.Reason = errorStr
		cond.Message = fmt.Sprintf("failed to connect storage pools %s ", string(storage.StorageType))
	} else {
		cond.Status = v1.ConditionTrue
		cond.Reason = fmt.Sprintf("Storage connector (%s) works well", string(storage.StorageType))
		cond.Message = fmt.Sprintf("successfully storage connection created to Node (%s)", storage.HostIP)
	}

	if err := ac.UpdateNodeConditionStatus(node, cond); err != nil {
		glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ", storage.Name, cond.Type, err)
		//  return err
	}

	return nil
}

func (ac *DatacenterController) syncDatacenterStorage(key string) error {
	glog.V(4).Infof("sync stroage pool (%s) for storagepool controller", key)

	dc, err := ac.datacenterLister.Get(key)
	if err != nil {
		return err
	}

	if !ac.isMyStorage(dc.Storage) {
		glog.V(4).Infof("sync datacenter (%s) doesn't belongs this storage server", key)
		return nil
	}

	storage, err := ac.getStorage(dc.Storage)
	if err != nil {
		glog.V(4).Infof("Error get storage connector %s : %v ", dc.Storage, err)
		return err
	}

	stgPools, err := ac.getStoragePools(dc.Storage)
	if err != nil {
		glog.V(4).Infof("Error get storage connector's (%s) pools : %v ", dc.Storage, err)
		return err
	}
	nodes, err := ac.filterDataCenterNodes(dc.Nodes)
	if err != nil {
		glog.V(4).Infof("Error filter nodes belongs to the datacenter (%s) : %v ", dc.Id, err)
		return err
	}

	var errorList []error
	var errorStr string
	cond := v1.NodeCondition{
		Type:   v1.NodeStorageAccessReady,
		Status: v1.ConditionFalse,
	}
	for _, node := range nodes {
		for _, stgpool := range stgPools.Items {
			err = ac.provideStorageAccessToNode(storage, &stgpool, node.InternalIP())
			if err != nil {
				errorList = append(errorList, err)
				errorStr = strings.Join([]string{errorStr, err.Error()}, ", ")
			}
		}

		if len(errorList) > 0 {
			glog.V(4).Infof("Error create storagepool (%s) storage : %v ", storage.Name, err)
			cond.Status = v1.ConditionFalse
			cond.Reason = errorStr
			cond.Message = fmt.Sprintf("failed to connect storage pools %s ", string(storage.StorageType))
		} else {
			cond.Status = v1.ConditionTrue
			cond.Reason = fmt.Sprintf("Storage connector (%s) works well", string(storage.StorageType))
			cond.Message = fmt.Sprintf("successfully storage access granted to Node (%s)", node.InternalIP())
		}

		if err := ac.UpdateNodeConditionStatus(&node, cond); err != nil {
			glog.V(4).Infof("Error updating assembly (%s) condition (%v) : %v ", storage.Name, cond.Type, err)
			//  return err
		}

	}

	return nil
}

func (ctrl *DatacenterController) provideStorageAccessToNode(stg *sv1.Storage, stgPool *sv1.StoragePool, hostIP string) error {
	plugin, err := ctrl.findProvisionablePlugin(stg.StorageType)
	if err != nil {
		// ac.eventRecorder.Event(stg, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
	// fmt.Println(storageClass)
	connector, err := plugin.NewConnector(&vol.Spec{Storage: stg, StoragePool: stgPool})
	if err != nil {
		return fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
	}
	// ok, err := connector.IsAlreadyMountPoint()
	// if !ok {
	//  return ErrAlreadyMounted
	// }
	var connectErr error
	for i := 0; i < ctrl.createProvisionedStorageRetryCount; i++ {
		connectErr = connector.GrandAccess(hostIP)
		if connectErr == nil {
			// Delete succeeded
			glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return nil
		} else {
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

func (ctrl *DatacenterController) connectToStorageServer(stg *sv1.Storage, stgPool *sv1.StoragePool) error {
	plugin, err := ctrl.findProvisionablePlugin(stg.StorageType)
	if err != nil {
		// ac.eventRecorder.Event(stg, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
	// fmt.Println(storageClass)
	connector, err := plugin.NewConnector(&vol.Spec{Storage: stg})
	if err != nil {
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

func (ac *DatacenterController) UpdateDatacenterConditionStatus(dc *dcv1.Datacenter, cond dcv1.DatacenterCondition) error {
	dc.Status.Conditions = append(dc.Status.Conditions, cond)
	return ac.updateDatacenterStatus(dc)
}

func (ac *DatacenterController) updateDatacenterAPI(dc *dcv1.Datacenter) error {
	_, err := ac.aranClient.DatacenterV1().Datacenters().Update(dc)
	return err
}

func (ac *DatacenterController) updateDatacenterStatus(dc *dcv1.Datacenter) error {
	_, err := ac.aranClient.DatacenterV1().Datacenters().UpdateStatus(dc)
	return err
}

func (ac *DatacenterController) UpdateNodeConditionStatus(node *v1.Node, cond v1.NodeCondition) error {
	node.Status.Conditions = append(node.Status.Conditions, cond)
	return ac.updateNodeStatus(node)
}

func (ac *DatacenterController) updateNodeStatus(node *v1.Node) error {
	_, err := ac.aranClient.CoreV1().Nodes().UpdateStatus(node)
	return err
}

func (ac *DatacenterController) getStorage(id string) (*sv1.Storage, error) {
	storage, err := ac.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return storage, nil
}

func (ac *DatacenterController) getStoragePools(connector_id string) (*sv1.StoragePoolList, error) {
	return ac.aranClient.StorageV1().StoragePools().List(connector_id)
}

func (ac *DatacenterController) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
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
	return toKey(stg.HostIP, string(stg.StorageType))
}

func toKey(host, name string) string {
	return fmt.Sprintf("%s/%s", host, name)
}
