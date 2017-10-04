/* Copyright (c) 2017 The RioCorp. */

package storagepool

import (
	"fmt"
	// "math"
	"net"
	goruntime "runtime"
	// "sort"
	// "strings"
  "os"
	"time"

  // "encoding/json"
	"github.com/golang/glog"
	"k8s.io/api/core/v1"
  sv1 "k8s.io/api/storage/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	// "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/conversion"
	// "k8s.io/apimachinery/pkg/types"
	utilnet "k8s.io/apimachinery/pkg/util/net"
	// utilfeature "k8s.io/apiserver/pkg/util/feature"
//	k8s_api_v1 "gitlab.com/rioos/beedi/pkg/api/v1"
	// v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
//	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	// "gitlab.com/rioos/beedi/pkg/features"
	nodeletapis "gitlab.com/rioos/beedi/pkg/nodelet/apis"
	// "gitlab.com/rioos/beedi/pkg/nodelet/events"
	"gitlab.com/rioos/beedi/pkg/nodelet/util"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/sliceutils"
	// nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
	// "gitlab.com/rioos/beedi/pkg/version"
	// "gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
)

// registerWithApiServer registers the node with the cluster master. It is safe
// to call multiple times, but not concurrently (sps.registrationCompleted is
// not locked).
func (sps *StoragePoolServer) registerWithApiServer() {
	if sps.registrationCompleted {
		return
	}
	step := 100 * time.Millisecond

	for {
		time.Sleep(step)
		step = step * 2
		if step >= 7*time.Second {
			step = 7 * time.Second
		}

		storage, err := sps.initialStorage()
		if err != nil {
			glog.Errorf("Unable to construct v1.Node object for nodelet: %v", err)
			continue
		}

		glog.Infof("Attempting to register node %s", storage.HostIP)
		registered := sps.tryRegisterWithApiServer(storage)
		if registered {
			glog.Infof("Successfully registered node %s", storage.HostIP)
			sps.registrationCompleted = true
			return
		}
	}
}

// tryRegisterWithApiServer makes an attempt to register the given node with
// the API server, returning a boolean indicating whether the attempt was
// successful.  If a node with the same name already exists, it reconciles the
// value of the annotation for controller-managed attach-detach of attachable
// persistent volumes for the node.  If a node of the same name exists but has
// a different externalID value, it attempts to delete that node so that a
// later attempt can recreate it.
func (sps *StoragePoolServer) tryRegisterWithApiServer(storage *sv1.Storage) bool {
	_, err := sps.aranClient.StorageV1().Storages().Create(storage)
	if err == nil {
		return true
	}

	if !apierrors.IsAlreadyExists(err) {
		glog.Errorf("Unable to register node %q with API server: %v", sps.hostIP, err)
		return false
	}

	existingSpool, err := sps.aranClient.StorageV1().Storages().Get(string(sps.hostIP), metav1.GetOptions{})
	if err != nil {
		glog.Errorf("Unable to register storage_connector %q with API server: error getting existing node: %v", sps.hostIP, err)
		return false
	}
	if existingSpool == nil {
		glog.Errorf("Unable to register storage_connector %q with API server: no storage_connector instance returned", sps.hostIP)
		return false
	}

	clonedSpool, err := conversion.NewCloner().DeepCopy(existingSpool)
	if err != nil {
		glog.Errorf("Unable to clone %q storage_connector object %#v: %v", sps.hostIP, existingSpool, err)
		return false
	}

	originalSpool, ok := clonedSpool.(*sv1.Storage)
	if !ok || originalSpool == nil {
		glog.Errorf("Unable to cast %q storage_connector object %#v to v1.Storage", sps.hostIP, clonedSpool)
		return false
	}

	if existingSpool.HostIP == storage.HostIP {
		glog.Infof("StorageConnector %s was previously registered", sps.hostIP)
   	return true
	}

	glog.Errorf(
		"Previously storage_connector %q had externalID %q; now it is %q; will delete and recreate.",
		sps.hostIP, storage.HostIP, existingSpool.HostIP,
	)
	if err := sps.aranClient.StorageV1().Storages().Delete(storage.Id, nil); err != nil {
		glog.Errorf("Unable to register storage_connector %q with API server: error deleting old node: %v", sps.hostIP, err)
	} else {
		glog.Infof("Deleted old storage_connector object %q", sps.hostIP)
	}

	return false
}

// initialNode constructs the initial v1.Node for this Nodelet, incorporating node
// labels, information from the cloud provider, and Nodelet configuration.
func (sps *StoragePoolServer) initialStorage() (*sv1.Storage, error) {
  hostname, _ := os.Hostname()
  sps.hostname = hostname
	storage := &sv1.Storage{
		ObjectMeta: metav1.ObjectMeta{
			Name: string(sps.hostIP),
			Labels: map[string]string{
				nodeletapis.LabelHostname: sps.hostname,
				nodeletapis.LabelOS:       goruntime.GOOS,
				nodeletapis.LabelArch:     goruntime.GOARCH,
			},
		},
	}


  // storage.Status.Conditions = append(node.Status.Conditions, v1.NodeCondition{
  //   Type:               v1.NodeNetworkUnavailable,
  //   Status:             v1.ConditionTrue,
  //   Reason:             "NoRouteCreated",
  //   Message:            "Node created without a route",
  //   LastTransitionTime: metav1.NewTime(sps.clock.Now()),
  // })


	// if sps.nodeletConfiguration.KeepTerminatedPodVolumes {
	// 	if node.Annotations == nil {
	// 		node.Annotations = make(map[string]string)
	// 	}
	// 	glog.Infof("Setting node annotation to keep pod volumes of terminated pods attached to the node")
	// 	node.Annotations[volumehelper.KeepTerminatedPodVolumesAnnotation] = "true"
	// }

	// @question: should this be place after the call to the cloud provider? which also applies labels
	// for k, v := range sps.nodeLabels {
	// 	if cv, found := node.ObjectMeta.Labels[k]; found {
	// 		glog.Warningf("the node label %s=%s will overwrite default setting %s", k, v, cv)
	// 	}
	// 	node.ObjectMeta.Labels[k] = v
	// }


		storage.HostIP = sps.hostIP

	// update nodeinfo and status
	sps.setStorageStatus(storage)
	// TODO: only taints added for node register on aran apiserver, have to remove
	// owner_references, capacity, allocatable
	// nodeTaints := make([]v1.Taint, 0)
	ownerReferences := make([]metav1.OwnerReference, 0)
	var trueVar = false
	owner_ref := metav1.OwnerReference{
		Kind: "",
		APIVersion: "",
		BlockOwnerDeletion: &trueVar,
	}
	ownerReferences = append(ownerReferences, owner_ref)
	// storage.Status.Capacity[v1.ResourceStorage] = 	resource.MustParse("0Gi")
	// storage.Status.Allocatable[v1.ResourceStorage] = 	resource.MustParse("0Gi")
  storage.ObjectMeta.OwnerReferences = ownerReferences

	return storage, nil
}

// syncStorageStatus should be called periodically from a goroutine.
// It synchronizes node status to master, registering the nodelet first if
// necessary.
func (sps *StoragePoolServer) syncStorageStatus() {
	if sps.aranClient == nil {
		return
	}
	if sps.registerStorage {
		// This will exit immediately if it doesn't need to do anything.
		sps.registerWithApiServer()
	}
	if err := sps.updateStorageStatus(); err != nil {
		glog.Errorf("Unable to update node status: %v", err)
	}
}


func (sps *StoragePoolServer) getNodeStorageServers() {

}

// updateStorageStatus updates node status to master with retries.
func (sps *StoragePoolServer) updateStorageStatus() error {
	for i := 0; i < statusUpdateRetries; i++ {
		if err := sps.tryupdateStorageStatus(i); err != nil {
			glog.Errorf("Error updating node status, will retry: %v", err)
		} else {
			return nil
		}
	}
	return fmt.Errorf("update node status exceeds retry count")
}

// tryupdateStorageStatus tries to update node status to master. If ReconcileCBR0
// is set, this function will also confirm that cbr0 is configured correctly.
func (sps *StoragePoolServer) tryupdateStorageStatus(tryNumber int) error {
	// In large clusters, GET and PUT operations on Node objects coming
	// from here are the majority of load on apiserver and etcd.
	// To reduce the load on etcd, we are serving GET operations from
	// apiserver cache (the data might be slightly delayed but it doesn't
	// seem to cause more conflict - the delays are pretty small).
	// If it result in a conflict, all retries are served directly from etcd.
	opts := metav1.GetOptions{}
	if tryNumber == 0 {
		util.FromApiserverCache(&opts)
	}
	storage, err := sps.aranClient.StorageV1().Storages().Get(string(sps.hostIP), opts)
	if err != nil {
		return fmt.Errorf("error getting node %q: %v", sps.hostIP, err)
	}

	clonedSpool, err := conversion.NewCloner().DeepCopy(storage)
	if err != nil {
		return fmt.Errorf("error clone node %q: %v", sps.hostIP, err)
	}

	originalSpool, ok := clonedSpool.(*v1.Node)
	if !ok || originalSpool == nil {
		return fmt.Errorf("failed to cast %q node object %#v to v1.Node", sps.hostIP, clonedSpool)
	}

	// sps.updatePodCIDR(node.Spec.PodCIDR)

	sps.setStorageStatus(storage)
	// // Patch the current status on the API server
	// updatedNode, err := nodeutil.PatchNodeStatus(sps.aranClient, types.NodeName(sps.hostIP), originalSpool, storage)
	// if err != nil {
	// 	return err
	// }
	// // If update finishes successfully, mark the volumeInUse as reportedInUse to indicate
	// // those volumes are already updated in the node's status
	// sps.volumeManager.MarkVolumesAsReportedInUse(updatedNode.Status.VolumesInUse)
	return nil
}

// // recordNodeStatusEvent records an event of the given type with the given
// // message for the node.
// func (sps *StoragePoolServer) recordNodeStatusEvent(eventType, event string) {
// 	glog.V(2).Infof("Recording %s event message for node %s", event, sps.hostIP)
// 	// TODO: This requires a transaction, either both node status is updated
// 	// and event is recorded or neither should happen, see issue #6055.
// 	sps.recorder.Eventf(sps.nodeRef, eventType, event, "Node %s status is now: %s", sps.hostIP, event)
// }

// Set IP and hostname addresses for the node.
func (sps *StoragePoolServer) setStorageAddress(storage *sv1.Storage) error {
	if sps.nodeIP != nil {
		if err := sps.validateNodeIP(); err != nil {
			return fmt.Errorf("failed to validate nodeIP: %v", err)
		}
		glog.V(2).Infof("Using node IP: %q", sps.nodeIP.String())
	}

		var ipAddr net.IP
		var err error

		// 1) Use nodeIP if set
		// 2) If the user has specified an IP to HostnameOverride, use it
		// 3) Lookup the IP from node name by DNS and use the first non-loopback ipv4 address
		// 4) Try to get the IP from the network interface used as default gateway
		if sps.nodeIP != nil {
			ipAddr = sps.nodeIP
		} else if addr := net.ParseIP(sps.hostIP); addr != nil {
			ipAddr = addr
		} else {
			var addrs []net.IP
			addrs, err = net.LookupIP(storage.Name)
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
			return fmt.Errorf("can't get ip address of stroage_connector %s. error: %v", storage.Name, err)
		} else {
			storage.HostIP = ipAddr.String()
      storage.Name = sps.hostname
		}

	return nil
}

// Set status for the node.
func (sps *StoragePoolServer) setStorageStatusInfo(storage *sv1.Storage) {
	sps.setStorageStatusMachineInfo(storage)
}

func (sps *StoragePoolServer) setStorageStatusMachineInfo(storage *sv1.Storage) {
	// Note: avoid blindly overwriting the capacity in case opaque
	//       resources are being advertised.
	// if storage.Status.Capacity == nil {
	// 	storage.Status.Capacity = v1.ResourceList{}
	// }
  //
	// // populate GPU capacity.
	// gpuCapacity := sps.gpuManager.Capacity()
	// if gpuCapacity != nil {
	// 	for k, v := range gpuCapacity {
	// 		node.Status.Capacity[k] = v
	// 	}
	// }
  //
	// // TODO: Post NotReady if we cannot get MachineInfo from cAdvisor. This needs to start
	// // cAdvisor locally, e.g. for test-cmd.sh, and in integration test.
	// info, err := sps.GetCachedMachineInfo()
	// if err != nil {
	// 	// TODO(roberthbailey): This is required for test-cmd.sh to pass.
	// 	// See if the test should be updated instead.
	// 	node.Status.Capacity[v1.ResourceCPU] = *resource.NewMilliQuantity(0, resource.DecimalSI)
	// 	node.Status.Capacity[v1.ResourceMemory] = resource.MustParse("0Gi")
	// 	node.Status.Capacity[v1.ResourcePods] = *resource.NewQuantity(int64(sps.maxPods), resource.DecimalSI)
	// 	glog.Errorf("Error getting machine info: %v", err)
	// } else {
	// 	node.Status.NodeInfo.MachineID = info.MachineID
	// 	node.Status.NodeInfo.SystemUUID = info.SystemUUID
  //
	// 	for rName, rCap := range cadvisor.CapacityFromMachineInfo(info) {
	// 		node.Status.Capacity[rName] = rCap
	// 	}
  //
	// 	if sps.podsPerCore > 0 {
	// 		node.Status.Capacity[v1.ResourcePods] = *resource.NewQuantity(
	// 			int64(math.Min(float64(info.NumCores*sps.podsPerCore), float64(sps.maxPods))), resource.DecimalSI)
	// 	} else {
	// 		node.Status.Capacity[v1.ResourcePods] = *resource.NewQuantity(
	// 			int64(sps.maxPods), resource.DecimalSI)
	// 	}
  //
	// 	if node.Status.NodeInfo.BootID != "" &&
	// 		node.Status.NodeInfo.BootID != info.BootID {
	// 		// TODO: This requires a transaction, either both node status is updated
	// 		// and event is recorded or neither should happen, see issue #6055.
	// 		sps.recorder.Eventf(sps.nodeRef, v1.EventTypeWarning, events.NodeRebooted,
	// 			"Node %s has been rebooted, boot id: %s", sps.hostIP, info.BootID)
	// 	}
	// 	node.Status.NodeInfo.BootID = info.BootID
  //
	// 	if utilfeature.DefaultFeatureGate.Enabled(features.LocalStorageCapacityIsolation) {
	// 		// TODO: all the node resources should use GetCapacity instead of deriving the
	// 		// capacity for every node status request
	// 		initialCapacity := sps.containerManager.GetCapacity()
	// 		if initialCapacity != nil {
	// 			node.Status.Capacity[v1.ResourceStorageScratch] = initialCapacity[v1.ResourceStorageScratch]
	// 			imageCapacity, ok := initialCapacity[v1.ResourceStorageOverlay]
	// 			if ok {
	// 				node.Status.Capacity[v1.ResourceStorageOverlay] = imageCapacity
	// 			}
	// 		}
	// 	}
	// }
  //
	// // Set Allocatable.
	// if node.Status.Allocatable == nil {
	// 	node.Status.Allocatable = make(v1.ResourceList)
	// }
	// // Remove opaque integer resources from allocatable that are no longer
	// // present in capacity.
	// for k := range node.Status.Allocatable {
	// 	_, found := node.Status.Capacity[k]
	// 	if !found && v1helper.IsOpaqueIntResourceName(k) {
	// 		delete(node.Status.Allocatable, k)
	// 	}
	// }
	// allocatableReservation := sps.containerManager.GetNodeAllocatableReservation()
	// for k, v := range node.Status.Capacity {
	// 	value := *(v.Copy())
	// 	if res, exists := allocatableReservation[k]; exists {
	// 		value.Sub(res)
	// 	}
	// 	if value.Sign() < 0 {
	// 		// Negative Allocatable resources don't make sense.
	// 		value.Set(0)
	// 	}
	// 	node.Status.Allocatable[k] = value
	// }
  disks := make([]sv1.Disk, 0)
  disk := sv1.Disk{
    Disk: "/dev/sdb",
    Type: "part",
    Point: "",
    Size: "459Gi",
  }
  disks = append(disks, disk)
  storage.StorageInfo.Disks = disks
	// stypes := getStorageTypes()
	// spc.storageType = stypes[0]
}


// defaultNodeStatusFuncs is a factory that generates the default set of
// setStorageStatus funcs
func (sps *StoragePoolServer) defaultStorageStatusFuncs() []func(*sv1.Storage) error {
	// initial set of node status update handlers, can be modified by Option's
	withoutError := func(f func(*sv1.Storage)) func(*sv1.Storage) error {
		return func(n *sv1.Storage) error {
			f(n)
			return nil
		}
	}
	return []func(*sv1.Storage) error{
		sps.setStorageAddress,
		withoutError(sps.setStorageStatusInfo),
		// withoutError(sps.setNodeMemoryPressureCondition),
		// withoutError(sps.setStorageType),
		withoutError(sps.setStorageReadyCondition),
		// withoutError(sps.setNodeVolumesInUseStatus),

}
}

// // have to find based on which storage server packages installed in that storage node
// func (sps *StoragePoolServer) getStorageTypes() []sv1.StorageType {
// 	types := make([]sv1.StorageType, 0)
// 	types = append(types, sv1.StorageNFS)
// 	return types
// }

// setNodeStatus fills in the Status fields of the given Node, overwriting
// any fields that are currently set.
// TODO(madhusudancs): Simplify the logic for setting node conditions and
// refactor the node status condition code out to a different file.
func (sps *StoragePoolServer) setStorageStatus(node *sv1.Storage) {
	for _, f := range sps.setStorageStatusFuncs {
		if err := f(node); err != nil {
			glog.Warningf("Failed to set some storage connector status fields: %s", err)
		}
	}
}



// Validate given node IP belongs to the current host
func (sps *StoragePoolServer) validateNodeIP() error {
	if sps.nodeIP == nil {
		return nil
	}

	// Honor IP limitations set in setStorageStatus()
	if sps.nodeIP.IsLoopback() {
		return fmt.Errorf("nodeIP can't be loopback address")
	}
	if sps.nodeIP.To4() == nil {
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
		if ip != nil && ip.Equal(sps.nodeIP) {
			return nil
		}
	}
	return fmt.Errorf("Node IP: %q not found in the host's network interfaces", sps.nodeIP.String())
}


// Set Ready condition for the node.
func (sps *StoragePoolServer) setStorageReadyCondition(storage *sv1.Storage) {
	// NOTE(aaronlevy): NodeReady condition needs to be the last in the list of node conditions.
	// This is due to an issue with version skewed nodelet and master components.
	// ref: https://github.com/rioos/rioos/issues/16961
	currentTime := time.Now() // metav1.NewTime(time.Now())

  newNodeReadyCondition := sv1.Condition{
    ConditionType:              sv1.StorageReady,
    Status:            sv1.ConditionTrue,
    Reason:            "NodeletReady",
    Message:           "nodelet is posting ready status",
    LastProbeTime:  currentTime.String(),
  }
  storage.Status.Conditions = append(storage.Status.Conditions, newNodeReadyCondition)
}

// // setNodeMemoryPressureCondition for the node.
// // TODO: this needs to move somewhere centralized...
// func (sps *Nodelet) setNodeMemoryPressureCondition(node *v1.Node) {
// 	currentTime := metav1.NewTime(sps.clock.Now())
// 	var condition *v1.NodeCondition
//
// 	// Check if NodeMemoryPressure condition already exists and if it does, just pick it up for update.
// 	for i := range node.Status.Conditions {
// 		if node.Status.Conditions[i].Type == v1.NodeMemoryPressure {
// 			condition = &node.Status.Conditions[i]
// 		}
// 	}
//
// 	newCondition := false
// 	// If the NodeMemoryPressure condition doesn't exist, create one
// 	if condition == nil {
// 		condition = &v1.NodeCondition{
// 			Type:   v1.NodeMemoryPressure,
// 			Status: v1.ConditionUnknown,
// 		}
// 		// cannot be appended to node.Status.Conditions here because it gets
// 		// copied to the slice. So if we append to the slice here none of the
// 		// updates we make below are reflected in the slice.
// 		newCondition = true
// 	}
//
// 	// Update the heartbeat time
// 	condition.LastHeartbeatTime = currentTime
//
// 	// Note: The conditions below take care of the case when a new NodeMemoryPressure condition is
// 	// created and as well as the case when the condition already exists. When a new condition
// 	// is created its status is set to v1.ConditionUnknown which matches either
// 	// condition.Status != v1.ConditionTrue or
// 	// condition.Status != v1.ConditionFalse in the conditions below depending on whether
// 	// the nodelet is under memory pressure or not.
// 	if sps.evictionManager.IsUnderMemoryPressure() {
// 		if condition.Status != v1.ConditionTrue {
// 			condition.Status = v1.ConditionTrue
// 			condition.Reason = "NodeletHasInsufficientMemory"
// 			condition.Message = "nodelet has insufficient memory available"
// 			condition.LastTransitionTime = currentTime
// 			sps.recordNodeStatusEvent(v1.EventTypeNormal, "NodeHasInsufficientMemory")
// 		}
// 	} else {
// 		if condition.Status != v1.ConditionFalse {
// 			condition.Status = v1.ConditionFalse
// 			condition.Reason = "NodeletHasSufficientMemory"
// 			condition.Message = "nodelet has sufficient memory available"
// 			condition.LastTransitionTime = currentTime
// 			sps.recordNodeStatusEvent(v1.EventTypeNormal, "NodeHasSufficientMemory")
// 		}
// 	}
//
// 	if newCondition {
// 		node.Status.Conditions = append(node.Status.Conditions, *condition)
// 	}
// }
//
// // setNodeDiskPressureCondition for the node.
// // TODO: this needs to move somewhere centralized...
// func (sps *Nodelet) setNodeDiskPressureCondition(node *v1.Node) {
// 	currentTime := metav1.NewTime(sps.clock.Now())
// 	var condition *v1.NodeCondition
//
// 	// Check if NodeDiskPressure condition already exists and if it does, just pick it up for update.
// 	for i := range node.Status.Conditions {
// 		if node.Status.Conditions[i].Type == v1.NodeDiskPressure {
// 			condition = &node.Status.Conditions[i]
// 		}
// 	}
//
// 	newCondition := false
// 	// If the NodeDiskPressure condition doesn't exist, create one
// 	if condition == nil {
// 		condition = &v1.NodeCondition{
// 			Type:   v1.NodeDiskPressure,
// 			Status: v1.ConditionUnknown,
// 		}
// 		// cannot be appended to node.Status.Conditions here because it gets
// 		// copied to the slice. So if we append to the slice here none of the
// 		// updates we make below are reflected in the slice.
// 		newCondition = true
// 	}
//
// 	// Update the heartbeat time
// 	condition.LastHeartbeatTime = currentTime
//
// 	// Note: The conditions below take care of the case when a new NodeDiskPressure condition is
// 	// created and as well as the case when the condition already exists. When a new condition
// 	// is created its status is set to v1.ConditionUnknown which matches either
// 	// condition.Status != v1.ConditionTrue or
// 	// condition.Status != v1.ConditionFalse in the conditions below depending on whether
// 	// the nodelet is under disk pressure or not.
// 	if sps.evictionManager.IsUnderDiskPressure() {
// 		if condition.Status != v1.ConditionTrue {
// 			condition.Status = v1.ConditionTrue
// 			condition.Reason = "NodeletHasDiskPressure"
// 			condition.Message = "nodelet has disk pressure"
// 			condition.LastTransitionTime = currentTime
// 			sps.recordNodeStatusEvent(v1.EventTypeNormal, "NodeHasDiskPressure")
// 		}
// 	} else {
// 		if condition.Status != v1.ConditionFalse {
// 			condition.Status = v1.ConditionFalse
// 			condition.Reason = "NodeletHasNoDiskPressure"
// 			condition.Message = "nodelet has no disk pressure"
// 			condition.LastTransitionTime = currentTime
// 			sps.recordNodeStatusEvent(v1.EventTypeNormal, "NodeHasNoDiskPressure")
// 		}
// 	}
//
// 	if newCondition {
// 		node.Status.Conditions = append(node.Status.Conditions, *condition)
// 	}
// }
