/* Copyright (c) 2018 Rio Advancement Inc. */

package storagehandshake

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	dcinformers "gitlab.com/rioos/beedi/pkg/client/informers/datacenter/v1"
	dclisters "gitlab.com/rioos/beedi/pkg/client/listers/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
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

// StorageHandshakeManager is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type StorageHandshakeManager struct {
	aranClient clientset.Interface
	// To allow injection of syncDatacenter for testing.

	syncHandler func(afKey string) error

	// A TTLCache of pod creates/deletes each rc expects to see.
	// expectations *controller.UIDTrackingControllerExpectations

	// A store of pods, populated by the shared informer passed to NewStorageHandshakeManager
	datacenterLister dclisters.DatacenterLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	datacenterListerSynced cache.InformerSynced

	apiGeneratedNodeId string

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	processQueue map[string]string

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	hostIP string

	hostname string

	apiStorageConnectorId string

	dockerClient libdocker.DockerNetwork
}

// NewStorageHandshakeManager configures a replica set controller with the specified event recorder
func NewStorageHandshakeManager(
	sharedDCinformer dcinformers.DatacenterInformer,
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	statusUpdateFrequency time.Duration,
	nodeID string,
	dockerClient libdocker.DockerNetwork) (*StorageHandshakeManager, error) {
	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("datacenter_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	sp := &StorageHandshakeManager{
		aranClient:                         aranClient,
		processQueue:                       make(map[string]string, 0),
		createProvisionedStorageInterval:   statusUpdateFrequency,
		createProvisionedStorageRetryCount: statusUpdateRetries,
		// expectations:  controller.NewUIDTrackingControllerExpectations(controller.NewControllerExpectations()),
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "datacenter"),
	}

	if err := sp.volumePluginMgr.InitPlugins(volumePlugins, sp); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for Datacenter Controller: %v", err)
	}

	sharedDCinformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    sp.enqueueDatacenter,
		UpdateFunc: sp.updateDatacenter,
		DeleteFunc: sp.enqueueDatacenter,
	})

	sp.datacenterLister = sharedDCinformer.Lister()
	sp.datacenterListerSynced = sharedDCinformer.Informer().HasSynced
	sp.syncHandler = sp.syncDatacenterCompute
	sp.apiGeneratedNodeId = nodeID
	sp.dockerClient = dockerClient

	return sp, nil
}

// Run begins watching and syncing.
func (sp *StorageHandshakeManager) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer sp.queue.ShutDown()
	defer glog.Infof("Shutting down  datacenter controller")

	glog.Infof("Starting datacenter server")

	if !controller.WaitForCacheSync("datacenter", stopCh, sp.datacenterListerSynced) {
		return
	}

	if sp.apiGeneratedNodeId == "" {
		glog.V(4).Infof("Nodelet not yet ready wait untill nodelet ready ")
		return
	}

	go wait.Until(sp.worker, time.Second, stopCh)

	<-stopCh
}

// callback when RS is updated
func (sp *StorageHandshakeManager) updateDatacenter(old, cur interface{}) {
	sp.enqueueDatacenter(cur)
}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorageHandshakeManager) enqueueDatacenter(obj interface{}) {
	if dc, ok := obj.(*dcv1.Datacenter); ok {
		sp.queue.Add(dc.GetName())
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v", obj))
		return
	}

}

// obj could be an *extensions.ReplicaSet, or a DeletionFinalStateUnknown marker item.
func (sp *StorageHandshakeManager) enqueueDatacenterAfter(obj interface{}, after time.Duration) {
	if dc, ok := obj.(*dcv1.Datacenter); ok {
		sp.queue.AddAfter(dc.GetName(), after)
	} else {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, ok))
		return
	}
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (sp *StorageHandshakeManager) worker() {
	for sp.processNextWorkItem() {
	}
}

func (dc *StorageHandshakeManager) processNextWorkItem() bool {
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
	err := dc.syncHandler(key.(string))
	if err == nil {
		delete(dc.processQueue, skey)
		dc.queue.Forget(key)
		return true
	}
	delete(dc.processQueue, skey)
	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	dc.queue.AddRateLimited(key)

	return true
}

func (dc *StorageHandshakeManager) getMyNodes() (*v1.Node, error) {
	return dc.aranClient.CoreV1().Nodes().Get(dc.apiGeneratedNodeId, metav1.GetOptions{})
}

func (dc *StorageHandshakeManager) listNetworks(networkIds []string) ([]*nv1.Network, error) {
	networks := make([]*nv1.Network, 0)
	netList, err := dc.aranClient.NetworkingV1().Network().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, item := range netList.Items {
		if slice.ContainsString(networkIds, item.Id) {
			networks = append(networks, &item)
		}
	}
	return networks, nil
}

func (dc *StorageHandshakeManager) ensureNetworks(networkIds []string) ([]*nv1.Network, error) {
	networks := make([]*nv1.Network, 0)
	netList, err := dc.aranClient.NetworkingV1().Network().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, item := range netList.Items {
		if slice.ContainsString(networkIds, item.Id) {
			networks = append(networks, &item)
		}
	}
	return networks, nil
}

func (ac *StorageHandshakeManager) syncDatacenterCompute(key string) error {
	glog.V(4).Infof("sync stroage pool (%s) for storagepool controller", key)
	dc, err := ac.datacenterLister.Get(key)
	if err != nil {
		return err
	}

	if !slice.ContainsString(dc.Nodes, ac.apiGeneratedNodeId) {
		glog.V(4).Infof("sync datacenter (%s) doesn't belongs this nodelet server", key)
		return nil
	}

	node, err := ac.getMyNodes()
	if err != nil {
		glog.V(4).Infof("Error get nodelet (%s) : %v ", ac.hostIP, err)
		return err
	}
	// TODO: have to support multiple storage conditions
	var needToSkip *bool

	for _, cond := range node.Status.Conditions {
		if cond.Type == v1.NodeStorageConnectionReady && cond.Status == v1.ConditionTrue {
			ok := true
			needToSkip = &ok
			break
		}
	}

	if needToSkip == nil {
		glog.V(4).Infof("node storage connection already ready (%s) ", key)
		// return nil
	}
	ncond := v1.NodeCondition{
		Type:   v1.NodeDockerNetworkReady,
		Status: v1.ConditionFalse,
	}
	err = ac.storageServerHandshake(dc, node)
	if err != nil {
		glog.V(4).Infof("Failed to handshake with storage server (%s) ", err)
	}

	// TODO - when we found solution for docker container network create
	// then we will open this condition

	/*if err := ac.dockerNetworksCreate(node, dc); err != nil {
		glog.V(4).Infof("Error Docker networks create on node (%s) storage : %v ", node.Name, err)
		ncond.Status = v1.ConditionFalse
		ncond.Reason = err.Error()
		ncond.Message = fmt.Sprintf("failed to create docker networks on node %s ", string(node.Name))
	} else {
		ncond.Status = v1.ConditionTrue
		ncond.Reason = fmt.Sprintf("Docker networks created on node (%s)", node.Name)
		ncond.Message = fmt.Sprintf("successfully docker networks created to Node (%s)", node.Name)
	}*/
	// TODO: Temporary fix to set labels in node, Now only one region set in node.
	// But we should have a ability to add multiple region in node labels.
	node.Labels[v1.LabelZoneFailureDomain] = dc.AdvancedSettings[v1.RioOSClusterCountry]
	node.Labels[v1.LabelZoneRegion] = dc.Name
	if err := ac.updateNode(node); err != nil {
		glog.V(4).Infof("Error update label information on Node (%s) : %v ", node.Name, err)
		return err
	}

	if err := ac.UpdateNodeConditionStatus(node, ncond); err != nil {
		glog.V(4).Infof("Error updating node (%s) condition (%v) : %v ", node.Name, ncond.Type, err)
		return err
	}
	return nil
}

func (ac *StorageHandshakeManager) storageServerHandshake(dc *dcv1.Datacenter, node *v1.Node) error {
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

	var errorList []error
	var errorStr string
	var dockerMigrate bool
	cond := v1.NodeCondition{
		Type:   v1.NodeStorageConnectionReady,
		Status: v1.ConditionFalse,
	}

	if len(node.DockerPool()) == 0 {
		//Disable docker slink to defauls storage  https://gitlab.com/rioos/beedi/issues/142
		dockerMigrate = false
	}

	for _, stgpool := range stgPools.Items {
		err = ac.connectToStorageServer(storage, &stgpool)
		if err != nil {
			errorList = append(errorList, err)
			errorStr = strings.Join([]string{errorStr, ",  "}, err.Error())
		}
	}

	if len(errorList) > 0 {
		glog.V(4).Infof("Error create connection storagepool (%s) storage : %v ", storage.Type, err)
		cond.Status = v1.ConditionFalse
		cond.Reason = errorStr
		cond.Message = fmt.Sprintf("failed to connect storage pools %s ", string(storage.Type))
	} else {
		cond.Status = v1.ConditionTrue
		cond.Reason = fmt.Sprintf("Storage connector (%s) works well", string(storage.Type))
		cond.Message = fmt.Sprintf("successfully storage connection created to Node (%s)", storage.HostIP)
	}

	if err := ac.UpdateNodeConditionStatus(node, cond); err != nil {
		glog.V(4).Infof("Error updating node (%s) condition (%v) : %v ", storage.Name, cond.Type, err)
		//  return err
	}

	// by default migrate docker storage
	// TODO: have to change it to user choice

	if dockerMigrate {
		stgpool := ac.pickMaxStorage(stgPools.Items)
		if err := ac.configureDockerDefaulStorage(storage, &stgpool, dockerMigrate); err == nil {
			node.Labels[v1.RioOSDockerStoragePool] = stgpool.Id
			if err := ac.updateNode(node); err != nil {
				glog.V(4).Infof("Error update docker pool id on Node (%s) labels (%s) : %v ", node.Name, stgpool.Id, err)
				// return err
			}
		} else {
			glog.V(4).Infof("Error migrate docker storage to pool (%s) : %v ", stgpool.Id, err)
		}
	}
	return err
}

func (ctrl *StorageHandshakeManager) connectToStorageServer(stg *sv1.Storage, stgPool *sv1.StoragePool) error {
	plugin, err := ctrl.findProvisionablePlugin(stg.Type)
	if err != nil {
		// ac.eventRecorder.Event(stg, nil, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
	connector, err := plugin.NewConnector(&vol.Spec{Storage: stg, StoragePool: stgPool})
	if err != nil {
		return fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
	}
	// ok, err := connector.IsAlreadyMountPoint()
	// if !ok {
	//  return ErrAlreadyMounted
	// }

	run := func() (bool, error) {
		connected, connectErr := connector.Connect()
		if connectErr == nil && connected {
			glog.V(4).Infof("Storage connect operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return true, nil
		}
		if !connected {
			glog.Errorf("Error finding internal deleter for volume plugin %q", plugin.GetPluginName())
		}
		// Delete failed, try again after a while.
		glog.V(3).Infof("failed to connect storage server pool %q: %v try again after a while %v", stg.Name, connectErr, ctrl.createProvisionedStorageInterval)
		return false, connectErr
	}

	err = wait.Poll(ctrl.createProvisionedStorageInterval, (ctrl.createProvisionedStorageInterval * time.Duration(ctrl.createProvisionedStorageRetryCount)), run)
	if err != nil {
		return fmt.Errorf("failed to connect storage server : %v", err)
	}

	return nil
}

func (ac *StorageHandshakeManager) UpdateDatacenterConditionStatus(dc *dcv1.Datacenter, cond dcv1.DatacenterCondition) error {
	dc.Status.Conditions = append(dc.Status.Conditions, cond)
	return ac.updateDatacenterStatus(dc)
}

func (ac *StorageHandshakeManager) updateDatacenterAPI(dc *dcv1.Datacenter) error {
	_, err := ac.aranClient.DatacenterV1().Datacenters().Update(dc)
	return err
}

func (ac *StorageHandshakeManager) updateDatacenterStatus(dc *dcv1.Datacenter) error {
	_, err := ac.aranClient.DatacenterV1().Datacenters().UpdateStatus(dc)
	return err
}

func (ac *StorageHandshakeManager) UpdateNodeConditionStatus(node *v1.Node, cond v1.NodeCondition) error {
	node.RemoveCondition(cond.Type)
	node.Status.Conditions = append(node.Status.Conditions, cond)
	return ac.updateNodeStatus(node)
}

func (ac *StorageHandshakeManager) updateNodeStatus(node *v1.Node) error {
	_, err := ac.aranClient.CoreV1().Nodes().UpdateStatus(node)
	return err
}

func (ac *StorageHandshakeManager) updateNode(node *v1.Node) error {
	_, err := ac.aranClient.CoreV1().Nodes().Update(node)
	return err
}

func (ac *StorageHandshakeManager) getStorage(id string) (*sv1.Storage, error) {
	return ac.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
}

func (ac *StorageHandshakeManager) getStoragePools(connector_id string) (*sv1.StoragePoolList, error) {
	return ac.aranClient.StorageV1().StoragePools().List(connector_id)
}

func (ac *StorageHandshakeManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	plugin, err := ac.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "rioos.sh/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix rioos.sh/")
		}
		return nil, err
	}
	return plugin, nil
}

func storageToStorageKey(stg *sv1.Storage) string {
	return toKey(stg.HostIP, string(stg.Type))
}

func toKey(host, name string) string {
	return fmt.Sprintf("%s/%s", host, name)
}

func (shm *StorageHandshakeManager) pickMaxStorage(pools []sv1.StoragePool) sv1.StoragePool {
	max := uint64(0)
	result := sv1.StoragePool{}
	for _, pool := range pools {
		size := pool.TotalSizeMB()
		if max < size {
			max = size
			result = pool
		}
	}
	return result
}

func (shm *StorageHandshakeManager) configureDockerDefaulStorage(stg *sv1.Storage, stgPool *sv1.StoragePool, dockerMigrate bool) error {
	plugin, err := shm.findProvisionablePlugin(stg.Type)
	if err != nil {
		// ac.eventRecorder.Event(stg, nil, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
	connector, err := plugin.NewConnector(&vol.Spec{Storage: stg, StoragePool: stgPool})
	if err != nil {
		return fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
	}

	run := func() (bool, error) {
		err := connector.DockerRootChange(dockerMigrate)
		if err == nil {
			glog.V(4).Infof("docker default storage migrate to [%s]: succeeded", storageToStorageKey(stg))
			return true, nil
		}
		glog.V(4).Infof("failed to migrate docker default storage : %v", err)
		return false, err
	}

	err = wait.Poll(shm.createProvisionedStorageInterval, (shm.createProvisionedStorageInterval * time.Duration(shm.createProvisionedStorageRetryCount)), run)
	if err != nil {
		return fmt.Errorf("failed to migrate docker default storage  : %v", err)
	}

	return nil
}
