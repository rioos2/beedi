/* Copyright (c) 2017 The RioCorp. */

package storlet

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"reflect"
	// "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/cadvisor"
	cadvisorapi "github.com/google/cadvisor/info/v1"
	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"net"
	"os"
	"regexp"
	"runtime"
	goruntime "runtime"
	"strings"
	"sync"
	"time"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	// "gitlab.com/rioos/beedi/pkg/nodelet/events"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util"
)

const (
	LabelHostname          = "rioos.io/hostname"
	LabelZoneFailureDomain = "failure-domain.beta.rioos.io/zone"
	LabelZoneRegion        = "failure-domain.beta.rioos.io/region"

	LabelInstanceType = "beta.rioos.io/instance-type"

	LabelOS   = "beta.rioos.io/os"
	LabelArch = "beta.rioos.io/arch"
	// storageStatusUpdateRetry specifies how many times nodelet retries when posting storage status failed.
	storageStatusUpdateRetry = 5
)

// registerWithApiServer registers the node with the cluster master. It is safe
// to call multiple times, but not concurrently (scs.registrationCompleted is
// not locked).

var WatchableStorageConnectors = []string{}

type StorageUpdate struct {
	StorageConnectors []*sv1.Storage
}

// StorletConnectorServer is responsible for synchronizing ReplicaSet objects stored
// in the system with actual running pods.
type StorletConnectorServer struct {
	aranClient clientset.Interface

	volumePluginMgr vol.VolumePluginMgr

	apiStorageConnectors map[sv1.StorageType]*sv1.Storage

	setStorageStatusFuncs []func(*sv1.Storage) error

	broadCaster map[string]StorageBroadcast

	hostIP string

	hostname string

	nodeIP net.IP

	cAdvisor cadvisor.Interface
	// Cached MachineInfo returned by cadvisor.
	machineInfo *cadvisorapi.MachineInfo

	storletLabels map[string]string

	registerStorage bool

	supportedStorages []sv1.StorageType

	mutex sync.Mutex

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	statusUpdateFrequency time.Duration

	statusUpdateRetries int

	connectUpdateFrequency time.Duration
}

// NewStorletConnectorManager configures storage connector manager with the specified event recorder
func NewStorletConnectorManager(
	volumePlugins []vol.VolumePlugin,
	aranClient clientset.Interface,
	registerStorage bool,
	hostIP string,
	statusUpdateFrequency time.Duration,
	broadCaster map[string]StorageBroadcast,
	cAdvisor cadvisor.Interface,
	statusUpdateMaxRetry int) (*StorletConnectorServer, error) {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	scs := &StorletConnectorServer{
		aranClient:             aranClient,
		registerStorage:        registerStorage,
		statusUpdateFrequency:  statusUpdateFrequency,
		connectUpdateFrequency: statusUpdateFrequency, // have to change
		hostIP:                 hostIP,
		apiStorageConnectors:   make(map[sv1.StorageType]*sv1.Storage, 0),
		broadCaster:            broadCaster,
		statusUpdateRetries:    statusUpdateMaxRetry,
		cAdvisor: cAdvisor,
	}
	if scs.statusUpdateRetries == 0 {
		scs.statusUpdateRetries = storageStatusUpdateRetry
	}
	// have to change use comman volume manager struct

	if err := scs.newInitializedVolumePluginMgr(volumePlugins); err != nil {
		return nil, err
	}

	scs.supportedStorages = scs.getSupportedPlugins()
	if len(scs.supportedStorages) < 1 {
		glog.Infof("No storage connectors supported... ")
		return scs, fmt.Errorf("No storage connectors supported... ")
	}

	scs.setStorageStatusFuncs = scs.defaultStorageStatusFuncs()
	return scs, nil
}

// newInitializedVolumePluginMgr returns a new instance of
// volume.VolumePluginMgr initialized with nodelets implementation of the
// volume.VolumeHost interface.
//
// storlet - used by VolumeHost methods to expose nodelet specific parameters
// plugins - used to initialize volumePluginMgr
func (storlet *StorletConnectorServer) newInitializedVolumePluginMgr(plugins []vol.VolumePlugin) error {
	// storlet.volumePluginMgr =  vol.VolumePluginMgr{}
	if err := storlet.volumePluginMgr.InitPlugins(plugins, storlet); err != nil {
		return fmt.Errorf(
			"Could not initialize volume plugins for StorletConnectorServer VolumePluginMgr: %v",
			err)
	}
	return nil
}

// Run begins watching and syncing.
func (scs *StorletConnectorServer) Run(stopCh <-chan struct{}) {

	defer utilruntime.HandleCrash()
	defer glog.Infof("Shutting down  storlet connector server")

	glog.Infof("Starting storlet connector server")

	go wait.Until(scs.syncStorageConnectors, scs.connectUpdateFrequency, wait.NeverStop)
	// wait for some time to register
	time.Sleep(5 * time.Second)

	go wait.Until(scs.syncStorageStatus, scs.statusUpdateFrequency, wait.NeverStop)

	<-stopCh
}

func (scs *StorletConnectorServer) registerWithApiServer(stgType sv1.StorageType) {
	glog.Infof("Attempting to register storage Server %s:%v", scs.hostIP, stgType)
	step := 100 * time.Millisecond
	for {
		time.Sleep(step)
		step = step * 2
		if step >= 7*time.Second {
			step = 7 * time.Second
		}

		storage, err := scs.initialStorage()
		if err != nil {
			glog.Errorf("Unable to construct sv1.Storage object for nodelet: %v", err)
			continue
		}
		storage.Name = fmt.Sprintf("%s:%s", storage.HostIP, string(stgType))
		storage.Type = stgType
		// ** RioOS ** have to write storagepool watcher to support multiple storage type concurrently

		// storage.StorageTypes = append(storage.StorageTypes, stgType)
		glog.Infof("Attempting to register storage Server %s:%s", storage.HostIP)
		id, registered := scs.tryRegisterWithApiServer(storage)
		if registered && id != "" {
			glog.Infof("Successfully registered node %s    %s", storage.HostIP, id)
			return
		}
	}
}

func (scs *StorletConnectorServer) healthStatus(pluginName sv1.StorageType) (sv1.PhaseType, string, string) {
	fmt.Println("find plugin for ", pluginName)
	stype := pluginName.String()
	if stype == "" {
		glog.V(4).Infof("cannot find storage plugin (%v) ", pluginName)
		return sv1.StorageNotReady, "Unknown storage type", ""
	}
	plugin, err := scs.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil || plugin == nil {
		glog.V(4).Infof("cannot find storage plugin (%v) ", pluginName)
		return sv1.StorageNotReady, fmt.Sprintf("cannot find storage plugin (%v) ", pluginName), ""
	}
	ok, status := plugin.State()
	if ok {
		return sv1.StorageReady, "running perfectly", status
	}
	glog.V(4).Infof("storage server %v not running")
	return sv1.StorageNotReady, "error on running", status
}

func (scs *StorletConnectorServer) getInstalledPlugins() []sv1.StorageType {

	plugins := make([]sv1.StorageType, 0)
	// supportedplugins := scs.getSupportedPlugins()
	// supportedplugins := scs.volumePluginMgr.GetStoragePlugins()
	for _, pluginName := range scs.supportedStorages {
		plugin, err := scs.volumePluginMgr.FindStoragePluginByName(pluginName.String())
		if err != nil {
			glog.V(4).Infof("cannot find storage plugin (%v) ", pluginName)
			continue
		}
		support := plugin.CanSupportServer()
		if support {
			plugins = append(plugins, pluginName)
		}
	}

	// support local storage only at no other storages installed
	if len(plugins) > 1 {
		glog.V(4).Infof("multiple storages (%v) avail so ommit local storage server", plugins)
		plugins = omitLocalStorage(plugins)
	} else {
		glog.V(4).Infof("suppport only local storage server")
	}

	return plugins
}

func isStorageContains(plugins []sv1.StorageType, stype sv1.StorageType) bool {
	for _, plugin := range plugins {
		if plugin == stype {
			return true
		}
	}
	return false
}

func omitLocalStorage(plugins []sv1.StorageType) []sv1.StorageType {
	omitted := make([]sv1.StorageType, 0)
	for _, plugin := range plugins {
		if plugin != sv1.LocalStorage {
			omitted = append(omitted, plugin)
		}
	}
	return omitted
}

func (scs *StorletConnectorServer) getSupportedPlugins() []sv1.StorageType {
	plugins := []sv1.StorageType{}
	supportedplugins := scs.volumePluginMgr.GetStoragePlugins()
	for _, pluginName := range supportedplugins {
		plugins = append(plugins, sv1.Type(pluginName))
	}
	return plugins
}

func (scs *StorletConnectorServer) getStorageId(stype sv1.StorageType) string {
	if storage := scs.getStorage(stype); storage != nil {
		return storage.Id
	}
	return ""
}

func (scs *StorletConnectorServer) setStorage(storage *sv1.Storage) {
	// scs.mutex.Lock()
	// defer scs.mutex.Unlock()
	if scs.apiStorageConnectors == nil {
		scs.apiStorageConnectors = make(map[sv1.StorageType]*sv1.Storage, 0)
	}
	stype := storage.Type
	oldStorage := scs.getStorage(stype)
	if oldStorage != nil {
		glog.V(4).Infof("storage connector %v was replace old storage cache %#v", stype, oldStorage)
	}
	scs.apiStorageConnectors[stype] = storage
	glog.V(1).Infof("Loaded storage plugin %v", stype)
}

func (sc *StorletConnectorServer) getStorage(stype sv1.StorageType) *sv1.Storage {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	if sc.apiStorageConnectors == nil {
		return nil
	}

	if storage, found := sc.apiStorageConnectors[stype]; found {
		return storage
	}
	return nil
}

func NewStorageUpdate(stgs ...*sv1.Storage) StorageUpdate {
	ns := make([]*sv1.Storage, 0)
	for _, s := range stgs {
		if s != nil {
			ns = append(ns, s)
		}
	}
	return StorageUpdate{ns}
}

// tryRegisterWithApiServer makes an attempt to register the given node with
// the API server, returning a boolean indicating whether the attempt was
// successful.  If a node with the same name already exists, it reconciles the
// value of the annotation for controller-managed attach-detach of attachable
// persistent volumes for the node.  If a node of the same name exists but has
// a different externalID value, it attempts to delete that node so that a
// later attempt can recreate it.
func (scs *StorletConnectorServer) tryRegisterWithApiServer(storage *sv1.Storage) (string, bool) {
	resp, err := scs.aranClient.StorageV1().Storages().Create(storage)
	if err == nil {
		scs.setNewStorageChannel(NewStorageUpdate(resp))
		return resp.Id, true
	}

	if !apierrors.IsAlreadyExists(err) {
		glog.Errorf("Unable to register storage connector %q with API server: %v", scs.hostIP, err)
		return "", false
	}
	//
	// existingSC, err := scs.aranClient.StorageV1().Storages().Get(string(scs.hostIP), metav1.GetOptions{})
	// if err != nil {
	// 	glog.Errorf("Unable to register storage_connector %q with API server: error getting existing node: %v", scs.hostIP, err)
	// 	return "", false
	// }
	// if existingSC == nil {
	// 	glog.Errorf("Unable to register storage_connector %q with API server: no storage_connector instance returned", scs.hostIP)
	// 	return "", false
	// }
	// id := existingSC.Id
	// clonedSpool, err := conversion.NewCloner().DeepCopy(existingSC)
	// if err != nil {
	// 	glog.Errorf("Unable to clone %q storage_connector object %#v: %v", scs.hostIP, existingSC, err)
	// 	return id, false
	// }
	//
	// originalSpool, ok := clonedSpool.(*sv1.Storage)
	// if !ok || originalSpool == nil {
	// 	glog.Errorf("Unable to cast %q storage_connector object %#v to v1.Storage", scs.hostIP, clonedSpool)
	// 	return id, false
	// }
	//
	// if existingSC.HostIP == storage.HostIP {
	// 	glog.Infof("StorageConnector %s was previously registered", scs.hostIP)
	// 	return id, true
	// }
	//
	// glog.Errorf(
	// 	"Previously storage_connector %q had externalID %q; now it is %q; will delete and recreate.",
	// 	scs.hostIP, storage.HostIP, existingSC.HostIP,
	// )
	// if err := scs.aranClient.StorageV1().Storages().Delete(storage.Id, nil); err != nil {
	// 	glog.Errorf("Unable to register storage_connector %q with API server: error deleting old node: %v", scs.hostIP, err)
	// } else {
	// 	glog.Infof("Deleted old storage_connector object %q", scs.hostIP)
	// }
	//
	return "", false
}

// initialNode constructs the initial v1.Node for this Nodelet, incorporating node
// labels, information from the cloud provider, and Nodelet configuration.
func (scs *StorletConnectorServer) initialStorage() (*sv1.Storage, error) {
	hostname, _ := os.Hostname()
	scs.hostname = hostname
	storage := &sv1.Storage{
		ObjectMeta: metav1.ObjectMeta{
			Name: string(scs.hostIP),
			Labels: map[string]string{
				LabelHostname: scs.hostname,
				LabelOS:       goruntime.GOOS,
				LabelArch:     goruntime.GOARCH,
			},
		},
		Status: &sv1.Status{
			Conditions: []sv1.Condition{},
		},
	}

	for k, v := range scs.storletLabels {
		if cv, found := storage.ObjectMeta.Labels[k]; found {
			glog.Warningf("the node label %s=%s will overwrite default setting %s", k, v, cv)
		}
		storage.ObjectMeta.Labels[k] = v
	}

	storage.HostIP = scs.hostIP

	// update nodeinfo and status
	scs.setStorageStatus(storage)

	// TODO: only taints added for node register on aran apiserver, have to remove
	// owner_references, capacity, allocatable
	// nodeTaints := make([]v1.Taint, 0)
	ownerReferences := make([]metav1.OwnerReference, 0)
	var trueVar = false
	owner_ref := metav1.OwnerReference{
		Kind:               "",
		APIVersion:         "",
		BlockOwnerDeletion: &trueVar,
	}
	ownerReferences = append(ownerReferences, owner_ref)
	// storage.Status.Capacity[v1.ResourceStorage] = 	resource.MustParse("0Gi")
	// storage.Status.Allocatable[v1.ResourceStorage] = 	resource.MustParse("0Gi")
	storage.ObjectMeta.OwnerReferences = ownerReferences
	storage.Parameters = map[string]string{"host": scs.hostIP}
	return storage, nil
}

func (scs *StorletConnectorServer) setHealthStatus(stg *sv1.Storage) {
	currentphase, msg, reason := scs.healthStatus(stg.Type)
	stg.Status.Phase = currentphase
	stg.Status.Message = msg
	stg.Status.Reason = reason
}

func (scs *StorletConnectorServer) syncStorageConnectors() {
	glog.V(4).Infof("sync storage connectors ***************************** ")
	installedPlugins := scs.getInstalledPlugins()
	glog.V(4).Infof("sync storage connectors *********installedPlugins******************** %v", installedPlugins)

	if len(installedPlugins) == 0 {
		glog.V(4).Infof("no storage server installed")
		return
	}

	if len(scs.apiStorageConnectors) != 0 {
		avail, stype := scs.IsNewStorageAvail(installedPlugins)
		// This will exit immediately if it doesn't need to do anything.
		if avail {
			glog.V(4).Infof("new storage server installed %s", stype)
			scs.registerWithApiServer(sv1.StorageType(stype))
		}
		return
	}

	scs.firstTimeRegister(installedPlugins)

}

func (scs *StorletConnectorServer) firstTimeRegister(installedPlugins []sv1.StorageType) {
	glog.V(4).Infof("first Time Register *********installedPlugins******************** %v", installedPlugins)

	opts := metav1.ListOptions{} // FieldSelector: "host_ip=192.168.2.100"
	// if tryNumber == 0 {
	// 	util.FromApiserverCache(&opts)
	// }
	if scs.nodeIP == nil {
		scs.setAddress()
	}

	glog.V(4).Infof("first time register storage connector %s:", scs.hostIP)
	storageList, err := scs.aranClient.StorageV1().Storages().List(opts)
	var exists bool
	if err == nil {
		if len(storageList.Items) > 0 {
			for _, item := range storageList.Items {
				if item.HostIP == scs.hostIP {
					exists = true
					scs.setStorage(&item)
					scs.setNewStorageChannel(NewStorageUpdate(&item))
				}
			}
		}
	} else {
		glog.V(4).Infof("error getting storage connector %q: %v", scs.hostIP, err)
	}

	if exists {
		return
	}
	for _, plugin := range installedPlugins {
		glog.V(4).Infof("attem to register storage server %v", plugin)
		scs.registerWithApiServer(plugin)
	}
}

func (scs *StorletConnectorServer) IsNewStorageAvail(installedPlugins []sv1.StorageType) (bool, string) {
	// if cache doesn't have storage for installed plugin means new plugin available other than cache
	for _, plugin := range installedPlugins {
		if id := scs.getStorageId(plugin); id == "" {
			return true, plugin.String()
		}
	}
	return false, ""
}

// syncStorageStatus should be called periodically from a goroutine.
// It synchronizes node status to master, registering the nodelet first if
// necessary.
func (scs *StorletConnectorServer) syncStorageStatus() {
	if scs.aranClient == nil || len(scs.apiStorageConnectors) == 0 {
		return
	}
	tempScs := scs.apiStorageConnectors
	for _, storage := range tempScs {
		if storage.Type.String() == "" {
			glog.Errorf("unsupported storage type : %v", storage.Type)
			return
		}
		glog.V(4).Infof("sync status storage (%s)")
		if err := scs.updateStorageStatus(storage.Type); err != nil {
			glog.Errorf("Unable to update node status: %v", err)
		}
	}
}

// updateStorageStatus updates node status to master with retries.
func (scs *StorletConnectorServer) updateStorageStatus(stype sv1.StorageType) error {
	for i := 0; i < statusUpdateRetries; i++ {
		if err := scs.tryupdateStorageStatus(stype, i); err != nil {
			glog.Errorf("Error updating storage connector status, will retry: %v", err)
		} else {
			return nil
		}
	}
	return fmt.Errorf("update storage connector status exceeds retry count")
}

// tryupdateStorageStatus tries to update node status to master. If ReconcileCBR0
// is set, this function will also confirm that cbr0 is configured correctly.
func (scs *StorletConnectorServer) tryupdateStorageStatus(stype sv1.StorageType, tryNumber int) error {
	glog.V(4).Infof("try updating storage connector status for Plugin: %v", stype)
	fmt.Println("try updating storage connector status for Plugin:", stype)
	// In large clusters, GET and PUT operations on Node objects coming
	// from here are the majority of load on apiserver and etcd.
	// To reduce the load on etcd, we are serving GET operations from
	// apiserver cache (the data might be slightly delayed but it doesn't
	// seem to cause more conflict - the delays are pretty small).
	// If it result in a conflict, all retries are served directly from etcd.

	if tryNumber == 0 {
		// util.FromApiserverCache(&opts)
	}
	// opts := metav1.GetOptions{}
	// we don't need to get it from storage
	// storage, err := scs.aranClient.StorageV1().Storages().Get(id, opts)
	// if err != nil {
	// 	return fmt.Errorf("error getting storage %q: %v", id, err)
	// }
	storage := scs.getStorage(stype)
	if storage == nil {
		err := fmt.Sprintf("no such %v storage connector register in cache", stype)
		glog.V(4).Infof(err)
		return fmt.Errorf("%v", err)
	}

	clonedStorage, err := conversion.NewCloner().DeepCopy(storage)
	if err != nil {
		return fmt.Errorf("error clone stroage %q: %v", storage.Name, err)
	}

	originalStorage, ok := clonedStorage.(*sv1.Storage)
	if !ok || originalStorage == nil {
		return fmt.Errorf("failed to cast %q stroage object %#v to sv1.Storage", storage.Name, clonedStorage)
	}
	scs.setStorageStatus(storage)
	scs.setHealthStatus(storage)

	if reflect.DeepEqual(storage, originalStorage) {
		glog.V(4).Infof("no changes in health, so no need to update api/local cache")
		return nil
	}
	// update current local cache
	scs.setStorage(storage)
	return scs.updateAPIStorageStatus(storage)
}

// // recordNodeStatusEvent records an event of the given type with the given
// // message for the node.
// func (scs *StorletConnectorServer) recordNodeStatusEvent(eventType, event string) {
// 	glog.V(2).Infof("Recording %s event message for node %s", event, scs.hostIP)
// 	// TODO: This requires a transaction, either both node status is updated
// 	// and event is recorded or neither should happen, see issue #6055.
// 	scs.recorder.Eventf(scs.nodeRef, eventType, event, "Node %s status is now: %s", scs.hostIP, event)
// }

func NodeIP() (net.IP, error) {
	var hostname string
	var ipAddr net.IP

	// 1) Use nodeIP if set
	// 2) If the user has specified an IP to HostnameOverride, use it
	// 3) Lookup the IP from node name by DNS and use the first non-loopback ipv4 address
	// 4) Try to get the IP from the network interface used as default gateway

	var addrs []net.IP
	hostname, _ = os.Hostname()
	addrs, err := net.LookupIP(hostname)
	for _, addr := range addrs {
		if !addr.IsLoopback() && addr.To4() != nil {
			ipAddr = addr
			break
		}
	}

	if ipAddr == nil {
		ipAddr, err = utilnet.ChooseHostInterface()
	}

	if ipAddr != nil {
		// We tried everything we could, but the IP address wasn't fetchable; error out
		return ipAddr, nil
	}
	
	glog.V(4).Infof("can't get ip address of storage_connector %s. error: %v", hostname, err)
	return net.IP{}, err
}

// Set IP and hostname addresses for the node.
func (scs *StorletConnectorServer) setAddress() {
	if scs.nodeIP != nil {
		if err := scs.validateNodeIP(); err != nil {
			fmt.Errorf("failed to validate nodeIP: %v", err)
			return
		} else {
			glog.V(2).Infof("Using node IP: %q", scs.nodeIP.String())
			return
		}
	}

	var ipAddr net.IP
	var err error
	var hostname string

	// 1) Use nodeIP if set
	// 2) If the user has specified an IP to HostnameOverride, use it
	// 3) Lookup the IP from node name by DNS and use the first non-loopback ipv4 address
	// 4) Try to get the IP from the network interface used as default gateway
	if scs.nodeIP != nil {
		ipAddr = scs.nodeIP
	} else if addr := net.ParseIP(scs.hostIP); addr != nil {
		ipAddr = addr
	} else {
		var addrs []net.IP
		hostname, _ = os.Hostname()
		addrs, err = net.LookupIP(hostname)
		for _, addr := range addrs {
			if !addr.IsLoopback() && addr.To4() != nil {
				ipAddr = addr
				break
			}
		}

		if ipAddr == nil {
			ipAddr, err = utilnet.ChooseHostInterface()
		}
	}

	if ipAddr == nil {
		// We tried everything we could, but the IP address wasn't fetchable; error out
		glog.V(4).Infof("can't get ip address of storage_connector %s. error: %v", hostname, err)
		return
	} else {
		scs.nodeIP = ipAddr
		scs.hostIP = ipAddr.String()
		scs.hostname = hostname
	}
}

// Set IP and hostname addresses for the node.
func (scs *StorletConnectorServer) setStorageAddress(storage *sv1.Storage) error {
	if scs.nodeIP == nil {
		scs.setAddress()
	}

	if err := scs.validateNodeIP(); err != nil {
		return fmt.Errorf("failed to validate nodeIP: %v", err)
	}

	glog.V(2).Infof("Using node ip : %q", scs.nodeIP)
	storage.HostIP = scs.nodeIP.String()
	storage.Name = scs.hostname

	return nil
}

// // Set status for the node.
// func (scs *StorletConnectorServer) setNodeStatusInfo(storage *sv1.Storage) {
// 	scs.setNodeStatusMachineInfo(storage)
// 	scs.setNodeStatusVersionInfo(storage)
// 	scs.setNodeStatusGoRuntime(storage)
// }

// Set status for the node.
func (scs *StorletConnectorServer) setStorageStatusInfo(storage *sv1.Storage) {
	scs.setStorageStatusMachineInfo(storage)
}

func (scs *StorletConnectorServer) setStorageStatusMachineInfo(storage *sv1.Storage) {
	sout, _ := diskInfo()
	disks := parselsblk(strings.Split(sout, "\n"))
	if storage.StorageInfo == nil {
		storage.StorageInfo = &sv1.StorageSettings{Disks: disks}
	} else {
		storage.StorageInfo.Disks = disks
	}
}

func diskInfo() (string, error) {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		sout, err := exe.Command("lsblk").CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	case "darwin":
		sout, err := exe.Command("lsblk").CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	}
	return "", fmt.Errorf("unsupported distro system")
}

func parselsblk(lines []string) []sv1.Disk {
	blk := []sv1.Disk{}
	reg, err := regexp.Compile("[^A-Za-z0-9]+")
	if err != nil {
		fmt.Println(err)
	}
	reg2, err := regexp.Compile("[^-A-Za-z0-9]+")
	if err != nil {
		fmt.Println(err)
	}
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) > 5 && chunks[0] != "NAME" {
			d := sv1.Disk{}
			switch len(chunks) {
			case 6:
				a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
				d.Disk = a
				d.Size = chunks[3]
				d.Type = chunks[5]
				d.Point = ""
			case 7:
				if chunks[6] == "lvm" {
					a := strings.TrimSpace(reg2.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[4]
					d.Type = chunks[6]
					d.Point = ""
				} else {
					a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[3]
					d.Type = chunks[5]
					d.Point = chunks[6]
				}

			}
			blk = append(blk, d)
		}
	}
	return blk
}

// defaultNodeStatusFuncs is a factory that generates the default set of
// setStorageStatus funcs
func (scs *StorletConnectorServer) defaultStorageStatusFuncs() []func(*sv1.Storage) error {
	// initial set of node status update handlers, can be modified by Option's
	withoutError := func(f func(*sv1.Storage)) func(*sv1.Storage) error {
		return func(n *sv1.Storage) error {
			f(n)
			return nil
		}
	}
	return []func(*sv1.Storage) error{
		scs.setStorageAddress,
		withoutError(scs.setStorageStatusInfo),
		// withoutError(scs.setNodeMemoryPressureCondition),
		// withoutError(scs.setStorageType),
		// withoutError(scs.setNodeStatusInfo),
		withoutError(scs.setStorageReadyCondition), //
		// withoutError(scs.setNodeVolumesInUseStatus),

	}
}

// // have to find based on which storage server packages installed in that storage node
// func (scs *StorletConnectorServer) getStorageTypes() []sv1.StorageType {
// 	types := make([]sv1.StorageType, 0)
// 	types = append(types, sv1.StorageNFS)
// 	return types
// }

// setNodeStatus fills in the Status fields of the given Node, overwriting
// any fields that are currently set.
// TODO(madhusudancs): Simplify the logic for setting node conditions and
// refactor the node status condition code out to a different file.
func (scs *StorletConnectorServer) setStorageStatus(storage *sv1.Storage) {
	for _, f := range scs.setStorageStatusFuncs {
		if err := f(storage); err != nil {
			storage.Status.Phase = sv1.StorageNotReady
			storage.Status.Reason = fmt.Sprintf("Failed to set some storage connector status fields: %s", err)
			glog.Warningf("Failed to set some storage connector status fields: %s", err)
		}
		storage.Status.Phase = sv1.StorageReady
	}
}

// Validate given node IP belongs to the current host
func (scs *StorletConnectorServer) validateNodeIP() error {
	if scs.nodeIP == nil {
		return nil
	}

	if scs.nodeIP.IsLoopback() {
		return fmt.Errorf("nodeIP can't be loopback address")
	}
	if scs.nodeIP.To4() == nil {
		return fmt.Errorf("nodeIP must be IPv4 address")
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return err
	}
	for _, addr := range addrs {
		var ip net.IP
		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip != nil && ip.Equal(scs.nodeIP) {
			return nil
		}
	}
	return fmt.Errorf("Node IP: %q not found in the host's network interfaces", scs.nodeIP.String())
}

// Set Ready condition for the node.
func (scs *StorletConnectorServer) setStorageReadyCondition(storage *sv1.Storage) {
	// NOTE(aaronlevy): NodeReady condition needs to be the last in the list of node conditions.
	// This is due to an issue with version skewed nodelet and master components.
	// ref: https://github.com/rioos/rioos/issues/16961
	currentTime := time.Now() // metav1.NewTime(time.Now())
	if storage.Status == nil {
		storage.Status = &sv1.Status{Conditions: make([]sv1.Condition, 0)}
	}
	newNodeReadyCondition := sv1.Condition{
		ConditionType: sv1.StorageConditionReady,
		Status:        sv1.ConditionTrue,
		Reason:        "StorletReady",
		Message:       "storlet is posting ready status",
		LastProbeTime: currentTime.String(),
	}
	storage.Status.Conditions = append(storage.Status.Conditions, newNodeReadyCondition)
}

func (scs *StorletConnectorServer) setNewStorageChannel(stype StorageUpdate) {
	for receiverName, sb := range scs.broadCaster {
		glog.V(4).Infof("storage connector send to receiver %s ", receiverName)
		for _, stg := range stype.StorageConnectors {
			sb.SetStorageId(stg.Type, stg.Id)
		}
	}
}

func (ac *StorletConnectorServer) updateAPIStorageStatus(stg *sv1.Storage) error {
	_, err := ac.aranClient.StorageV1().Storages().UpdateStatus(stg)
	return err
}
