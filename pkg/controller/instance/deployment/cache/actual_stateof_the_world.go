/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

/*
Package cache implements data structures used by the attach/detach controller
to keep track of instances, the nodes they are deployed to, and the pods that
reference them.
*/
package cache

import (
	"fmt"
	"sync"
	"time"

	"github.com/golang/glog"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/operationexecutor"
	"gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
)

// ActualStateOfWorld defines a set of thread-safe operations supported on
// the attach/detach controller's actual state of the world cache.
// This cache contains instances->nodes i.e. a set of all instances and the nodes
// the attach/detach controller believes are successfully deployed.
// Note: This is distinct from the ActualStateOfWorld implemented by the kubelet
// instance manager. They both keep track of different objects. This contains
// attach/detach controller specific state.
type ActualStateOfWorld interface {
	// ActualStateOfWorld must implement the methods required to allow
	// operationexecutor to interact with it.
	operationexecutor.ActualStateOfWorldDeployerUpdater

	// AddInstanceNode adds the given  and node to the underlying store
	// indicating the specified  is attached to the specified node.
	// A unique  name is generated from the Spec and returned on
	// success.
	// If Spec is not an attachable  plugin, an error is returned.
	// If no  with the name instanceName exists in the store, the  is
	// added.
	// If no node with the name nodeName exists in list of attached nodes for
	// the specified , the node is added.
	AddInstanceNode(uniqueName v1.UniqueInstanceName, Spec *instance.Spec, nodeName types.NodeName, devicePath string) (v1.UniqueInstanceName, error)

	// // SetInstanceMountedByNode sets the MountedByNode value for the given
	// // and node. When set to true the mounted parameter indicates the
	// // is mounted by the given node, indicating it may not be safe to detach.
	// // If the forceUnmount is set to true the MountedByNode value would be reset
	// // to false even it was not set yet (this is required during a controller
	// // crash recovery).
	// // If no  with the name instanceName exists in the store, an error is
	// // returned.
	// // If no node with the name nodeName exists in list of attached nodes for
	// // the specified , an error is returned.
	// SetInstanceMountedByNode(instanceName v1.UniqueInstanceName, nodeName types.NodeName, mounted bool, forceUnmount bool) error

	// SetNodeStatusUpdateNeeded sets statusUpdateNeeded for the specified
	// node to true indicating the DeployedInstance field in the Node's Status
	// object needs to be updated by the node updater again.
	// If the specifed node does not exist in the nodesToUpdateStatusFor list,
	// log the error and return
	SetNodeStatusUpdateNeeded(nodeName types.NodeName)

	// ResetDestroyRequestTime resets the detachRequestTime to 0 which indicates there is no detach
	// request any more for the
	ResetDestroyRequestTime(instanceName v1.UniqueInstanceName, nodeName types.NodeName)

	// SetDestroyRequestTime sets the detachRequestedTime to current time if this is no
	// previous request (the previous detachRequestedTime is zero) and return the time elapsed
	// since last request
	SetDestroyRequestTime(instanceName v1.UniqueInstanceName, nodeName types.NodeName) (time.Duration, error)

	// DeleteInstanceNode removes the given  and node from the underlying
	// store indicating the specified  is no longer attached to the
	// specified node.
	// If the /node combo does not exist, this is a no-op.
	// If after deleting the node, the specified  contains no other child
	// nodes, the  is also deleted.
	DeleteInstanceNode(instanceName v1.UniqueInstanceName, nodeName types.NodeName)

	// InstanceNodeExists returns true if the specified /node combo exists
	// in the underlying store indicating the specified  is attached to
	// the specified node.
	InstanceNodeExists(instanceName v1.UniqueInstanceName, nodeName types.NodeName) bool

	// GetDeployedInstances generates and returns a list of s/node pairs
	// reflecting which s are attached to which nodes based on the
	// current actual state of the world.
	GetDeployedInstances() []DeployedInstance

	// GetDeployedInstances generates and returns a list of s attached to
	// the specified node reflecting which s are attached to that node
	// based on the current actual state of the world.
	GetDeployedInstancesForNode(nodeName types.NodeName) []DeployedInstance

	GetDeployedInstancesPerNode() map[types.NodeName][]operationexecutor.DeployedInstance

	// GetNodesForInstance returns the nodes on which the  is attached
	GetNodesForInstance(instanceName v1.UniqueInstanceName) []types.NodeName

	// GetInstancesToReportDeployed returns a map containing the set of nodes for
	// which the InstancesDeployed Status field in the Node API object should be
	// updated. The key in this map is the name of the node to update and the
	// value is list of s that should be reported as attached (note that
	// this may differ from the actual list of attached s for the node
	// since s should be removed from this list as soon a detach operation
	// is considered, before the detach operation is triggered).
	GetInstancesToReportDeployed() map[types.NodeName][]v1.DeployedInstance

	// // GetNodesToUpdateStatusFor returns the map of nodeNames to nodeToUpdateStatusFor
	// GetNodesToUpdateStatusFor() map[types.NodeName]nodeToUpdateStatusFor
	//
	// // Removes the given node from the record of attach updates. The node's entire
	// // sToReportAsDeployed list is removed.
	// RemoveNodeFromDeployUpdates(nodeName types.NodeName) error
}

// DeployedInstance represents a instance that is deployed to a node.
type DeployedInstance struct {
	operationexecutor.DeployedInstance

	// MountedByNode indicates that this instance has been been mounted by the
	// node and is unsafe to detach.
	// The value is set and unset by SetInstanceMountedByNode(...).
	MountedByNode bool

	// DestroyRequestedTime is used to capture the desire to detach this instance.
	// When the instance is newly created this value is set to time zero.
	// It is set to current time, when SetDestroyRequestTime(...) is called, if it
	// was previously set to zero (other wise its value remains the same).
	// It is reset to zero on ResetDestroyRequestTime(...) calls.
	DestroyRequestedTime time.Time
}

// NewActualStateOfWorld returns a new instance of ActualStateOfWorld.
func NewActualStateOfWorld(cloudPluginMgr *instance.CloudPluginMgr) ActualStateOfWorld {
	return &actualStateOfWorld{
		deployedInstances:        make(map[v1.UniqueInstanceName]deployedInstance),
		nodesToUpdateStatusFor: make(map[types.NodeName]nodeToUpdateStatusFor),
		cloudPluginMgr:        cloudPluginMgr,
	}
}

type actualStateOfWorld struct {
	// deployedInstances is a map containing the set of instances the attach/detach
	// controller believes to be successfully deployed to the nodes it is
	// managing. The key in this map is the name of the instance and the value is
	// an object containing more information about the deployed instance.
	deployedInstances map[v1.UniqueInstanceName]deployedInstance

	// nodesToUpdateStatusFor is a map containing the set of nodes for which to
	// update the InstancesDeployed Status field. The key in this map is the name
	// of the node and the value is an object containing more information about
	// the node (including the list of instances to report deployed).
	nodesToUpdateStatusFor map[types.NodeName]nodeToUpdateStatusFor

	// cloudPluginMgr is the instance plugin manager used to create instance
	// plugin objects.
	cloudPluginMgr *instance.CloudPluginMgr

	sync.RWMutex
}

// The instance object represents a instance the the attach/detach controller
// believes to be successfully deployed to a node it is managing.
type deployedInstance struct {
	// instanceName contains the unique identifier for this instance.
	instanceName v1.UniqueInstanceName

	// spec is the instance spec containing the specification for this instance.
	// Used to generate the instance plugin object, and passed to attach/detach
	// methods.
	spec *instance.Spec

	// nodesDeployedTo is a map containing the set of nodes this instance has
	// successfully been deployed to. The key in this map is the name of the
	// node and the value is a node object containing more information about
	// the node.
	nodesDeployedTo map[types.NodeName]nodeDeployedTo

	// devicePath contains the path on the node where the instance is deployed
	devicePath string
}

// The nodeDeployedTo object represents a node that has instances deployed to it.
type nodeDeployedTo struct {
	// nodeName contains the name of this node.
	nodeName types.NodeName

	// mountedByNode indicates that this node/instance combo is mounted by the
	// node and is unsafe to detach
	mountedByNode bool

	// number of times SetInstanceMountedByNode has been called to set the value
	// of mountedByNode to true. This is used to prevent mountedByNode from
	// being reset during the period between attach and mount when instancesInUse
	// status for the node may not be set.
	mountedByNodeSetCount uint

	// destroyRequestedTime used to capture the desire to detach this instance
	destroyRequestedTime time.Time
}

// nodeToUpdateStatusFor is an object that reflects a node that has one or more
// instance deployed. It keeps track of the instances that should be reported as
// deployed in the Node's Status API object.
type nodeToUpdateStatusFor struct {
	// nodeName contains the name of this node.
	nodeName types.NodeName

	// statusUpdateNeeded indicates that the value of the InstancesDeployed field
	// in the Node's Status API object should be updated. This should be set to
	// true whenever a instance is added or deleted from
	// instancesToReportAsDeployed. It should be reset whenever the status is
	// updated.
	statusUpdateNeeded bool

	// instancesToReportAsDeployed is the list of instances that should be reported
	// as deployed in the Node's status (note that this may differ from the
	// actual list of deployed instances since instances should be removed from this
	// list as soon a detach operation is considered, before the detach
	// operation is triggered).
	instancesToReportAsDeployed map[v1.UniqueInstanceName]v1.UniqueInstanceName
}

func (asw *actualStateOfWorld) MarkInstanceAsDeployed(
	uniqueName v1.UniqueInstanceName, instanceSpec *instance.Spec, nodeName types.NodeName, devicePath string) error {
	_, err := asw.AddInstanceNode(uniqueName, instanceSpec, nodeName, devicePath)
	return err
}

func (asw *actualStateOfWorld) MarkInstanceAsDestroyed(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) {
	asw.DeleteInstanceNode(instanceName, nodeName)
}

func (asw *actualStateOfWorld) RemoveInstanceFromReportAsDeployed(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) error {
	asw.Lock()
	defer asw.Unlock()
	return asw.removeInstanceFromReportAsDeployed(instanceName, nodeName)
}

func (asw *actualStateOfWorld) AddInstanceToReportAsDeployed(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) {
	asw.Lock()
	defer asw.Unlock()
	asw.addInstanceToReportAsDeployed(instanceName, nodeName)
}

func (asw *actualStateOfWorld) RemoveNodeFromDeployUpdates(nodeName types.NodeName) error {
	asw.Lock()
	defer asw.Unlock()

	_, nodeToUpdateExists := asw.nodesToUpdateStatusFor[nodeName]
	if nodeToUpdateExists {
		delete(asw.nodesToUpdateStatusFor, nodeName)
		return nil
	}
	return fmt.Errorf("node %q does not exist in instancesToReportAsDeployed list",
		nodeName)
}

func (asw *actualStateOfWorld) AddInstanceNode(
	uniqueName v1.UniqueInstanceName, instanceSpec *instance.Spec, nodeName types.NodeName, devicePath string) (v1.UniqueInstanceName, error) {
	asw.Lock()
	defer asw.Unlock()

	var instanceName v1.UniqueInstanceName
	if instanceSpec != nil {
		deployableInstancePlugin, err := asw.cloudPluginMgr.FindDeployablePluginBySpec(instanceSpec)
		if err != nil || deployableInstancePlugin == nil {
			return "", fmt.Errorf(
				"failed to get DeployablePlugin from instanceSpec for instance %q err=%v",
				instanceSpec.Name(),
				err)
		}

		instanceName, err = cloudhelper.GetUniqueInstanceNameFromSpec(
			deployableInstancePlugin, instanceSpec)
		if err != nil {
			return "", fmt.Errorf(
				"failed to GetUniqueInstanceNameFromSpec for instanceSpec %q err=%v",
				instanceSpec.Name(),
				err)
		}
	} else {
		// instanceSpec is nil
		// This happens only on controller startup when reading the instances from node
		// status; if the pods using the instance have been removed and are unreachable
		// the instances should be detached immediately and the spec is not needed
		instanceName = uniqueName
	}

	instanceObj, instanceExists := asw.deployedInstances[instanceName]
	if !instanceExists {
		instanceObj = deployedInstance{
			instanceName:    instanceName,
			spec:            instanceSpec,
			nodesDeployedTo: make(map[types.NodeName]nodeDeployedTo),
			devicePath:      devicePath,
		}
	} else {
		// If instance object already exists, it indicates that the information would be out of date.
		// Update the fields for instance object except the nodes deployed to the instances.
		instanceObj.devicePath = devicePath
		instanceObj.spec = instanceSpec
		glog.V(2).Infof("Instance %q is already added to deployedInstance list to node %q, update device path %q",
			instanceName,
			nodeName,
			devicePath)
	}
	asw.deployedInstances[instanceName] = instanceObj

	_, nodeExists := instanceObj.nodesDeployedTo[nodeName]
	if !nodeExists {
		// Create object if it doesn't exist.
		instanceObj.nodesDeployedTo[nodeName] = nodeDeployedTo{
			nodeName:              nodeName,
			mountedByNode:         true, // Assume mounted, until proven otherwise
			mountedByNodeSetCount: 0,
			destroyRequestedTime:   time.Time{},
		}
	} else {
		glog.V(5).Infof("Instance %q is already added to deployedInstance list to the node %q",
			instanceName,
			nodeName)
	}

	asw.addInstanceToReportAsDeployed(instanceName, nodeName)
	return instanceName, nil
}

// func (asw *actualStateOfWorld) SetInstanceMountedByNode(
// 	instanceName v1.UniqueInstanceName, nodeName types.NodeName, mounted bool, forceUnmount bool) error {
// 	asw.Lock()
// 	defer asw.Unlock()
//
// 	instanceObj, nodeObj, err := asw.getNodeAndInstance(instanceName, nodeName)
// 	if err != nil {
// 		return fmt.Errorf("Failed to SetInstanceMountedByNode with error: %v", err)
// 	}
//
// 	if mounted {
// 		// Increment set count
// 		nodeObj.mountedByNodeSetCount = nodeObj.mountedByNodeSetCount + 1
// 	} else {
// 		// Do not allow value to be reset unless it has been set at least once
// 		if nodeObj.mountedByNodeSetCount == 0 && !forceUnmount {
// 			return nil
// 		}
// 	}
//
// 	nodeObj.mountedByNode = mounted
// 	instanceObj.nodesDeployedTo[nodeName] = nodeObj
// 	glog.V(4).Infof("SetInstanceMountedByNode instance %v to the node %q mounted %t",
// 		instanceName,
// 		nodeName,
// 		mounted)
// 	return nil
// }

func (asw *actualStateOfWorld) ResetDestroyRequestTime(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) {
	asw.Lock()
	defer asw.Unlock()

	instanceObj, nodeObj, err := asw.getNodeAndInstance(instanceName, nodeName)
	if err != nil {
		glog.Errorf("Failed to ResetDestroyRequestTime with error: %v", err)
		return
	}
	nodeObj.destroyRequestedTime = time.Time{}
	instanceObj.nodesDeployedTo[nodeName] = nodeObj
}

func (asw *actualStateOfWorld) SetDestroyRequestTime(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) (time.Duration, error) {
	asw.Lock()
	defer asw.Unlock()

	instanceObj, nodeObj, err := asw.getNodeAndInstance(instanceName, nodeName)
	if err != nil {
		return 0, fmt.Errorf("Failed to set detach request time with error: %v", err)
	}
	// If there is no previous detach request, set it to the current time
	if nodeObj.destroyRequestedTime.IsZero() {
		nodeObj.destroyRequestedTime = time.Now()
		instanceObj.nodesDeployedTo[nodeName] = nodeObj
		glog.V(4).Infof("Set destroy request time to current time for instance %v on node %q",
			instanceName,
			nodeName)
	}
	return time.Since(nodeObj.destroyRequestedTime), nil
}

// Get the instance and node object from actual state of world
// This is an internal function and caller should acquire and release the lock
//
// Note that this returns disconnected objects, so if you change the instance object you must set it back with
// `asw.deployedInstances[instanceName]=instanceObj`.
//
// If you change the node object you must use `instanceObj.nodesDeployedTo[nodeName] = nodeObj`
// This is correct, because if instanceObj is empty this function returns an error, and nodesDeployedTo
// map is a reference type, and thus mutating the copy changes the original map.
func (asw *actualStateOfWorld) getNodeAndInstance(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) (deployedInstance, nodeDeployedTo, error) {

	instanceObj, instanceExists := asw.deployedInstances[instanceName]
	if instanceExists {
		nodeObj, nodeExists := instanceObj.nodesDeployedTo[nodeName]
		if nodeExists {
			return instanceObj, nodeObj, nil
		}
	}

	return deployedInstance{}, nodeDeployedTo{}, fmt.Errorf("instance %v is no longer deployed to the node %q",
		instanceName,
		nodeName)
}

// Remove the instanceName from the node's instancesToReportAsDeployed list
// This is an internal function and caller should acquire and release the lock
func (asw *actualStateOfWorld) removeInstanceFromReportAsDeployed(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) error {

	nodeToUpdate, nodeToUpdateExists := asw.nodesToUpdateStatusFor[nodeName]
	if nodeToUpdateExists {
		_, nodeToUpdateInstanceExists :=
			nodeToUpdate.instancesToReportAsDeployed[instanceName]
		if nodeToUpdateInstanceExists {
			nodeToUpdate.statusUpdateNeeded = true
			delete(nodeToUpdate.instancesToReportAsDeployed, instanceName)
			asw.nodesToUpdateStatusFor[nodeName] = nodeToUpdate
			return nil
		}
	}
	return fmt.Errorf("instance %q does not exist in instancesToReportAsDeployed list or node %q does not exist in nodesToUpdateStatusFor list",
		instanceName,
		nodeName)

}

// Add the instanceName to the node's instancesToReportAsDeployed list
// This is an internal function and caller should acquire and release the lock
func (asw *actualStateOfWorld) addInstanceToReportAsDeployed(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) {
	// In case the instance/node entry is no longer in deployedInstance list, skip the rest
	if _, _, err := asw.getNodeAndInstance(instanceName, nodeName); err != nil {
		glog.V(4).Infof("Instance %q is no longer deployed to node %q", instanceName, nodeName)
		return
	}
	nodeToUpdate, nodeToUpdateExists := asw.nodesToUpdateStatusFor[nodeName]
	if !nodeToUpdateExists {
		// Create object if it doesn't exist
		nodeToUpdate = nodeToUpdateStatusFor{
			nodeName:                  nodeName,
			statusUpdateNeeded:        true,
			instancesToReportAsDeployed: make(map[v1.UniqueInstanceName]v1.UniqueInstanceName),
		}
		asw.nodesToUpdateStatusFor[nodeName] = nodeToUpdate
		glog.V(4).Infof("Add new node %q to nodesToUpdateStatusFor", nodeName)
	}
	_, nodeToUpdateInstanceExists :=
		nodeToUpdate.instancesToReportAsDeployed[instanceName]
	if !nodeToUpdateInstanceExists {
		nodeToUpdate.statusUpdateNeeded = true
		nodeToUpdate.instancesToReportAsDeployed[instanceName] = instanceName
		asw.nodesToUpdateStatusFor[nodeName] = nodeToUpdate
		glog.V(4).Infof("Report instance %q as deployed to node %q", instanceName, nodeName)
	}
}

// Update the flag statusUpdateNeeded to indicate whether node status is already updated or
// needs to be updated again by the node status updater.
// If the specifed node does not exist in the nodesToUpdateStatusFor list, log the error and return
// This is an internal function and caller should acquire and release the lock
func (asw *actualStateOfWorld) updateNodeStatusUpdateNeeded(nodeName types.NodeName, needed bool) error {
	nodeToUpdate, nodeToUpdateExists := asw.nodesToUpdateStatusFor[nodeName]
	if !nodeToUpdateExists {
		// should not happen
		errMsg := fmt.Sprintf("Failed to set statusUpdateNeeded to needed %t because nodeName=%q  does not exist",
			needed, nodeName)
		glog.Errorf(errMsg)
		return fmt.Errorf(errMsg)
	}

	nodeToUpdate.statusUpdateNeeded = needed
	asw.nodesToUpdateStatusFor[nodeName] = nodeToUpdate

	return nil
}

func (asw *actualStateOfWorld) SetNodeStatusUpdateNeeded(nodeName types.NodeName) {
	asw.Lock()
	defer asw.Unlock()
	if err := asw.updateNodeStatusUpdateNeeded(nodeName, true); err != nil {
		glog.Errorf("Failed to update statusUpdateNeeded field in actual state of world: %v", err)
	}
}

func (asw *actualStateOfWorld) DeleteInstanceNode(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) {
	asw.Lock()
	defer asw.Unlock()

	instanceObj, instanceExists := asw.deployedInstances[instanceName]
	if !instanceExists {
		return
	}

	_, nodeExists := instanceObj.nodesDeployedTo[nodeName]
	if nodeExists {
		delete(asw.deployedInstances[instanceName].nodesDeployedTo, nodeName)
	}

	if len(instanceObj.nodesDeployedTo) == 0 {
		delete(asw.deployedInstances, instanceName)
	}

	// Remove instance from instances to report as deployed
	asw.removeInstanceFromReportAsDeployed(instanceName, nodeName)
}

func (asw *actualStateOfWorld) InstanceNodeExists(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) bool {
	asw.RLock()
	defer asw.RUnlock()

	instanceObj, instanceExists := asw.deployedInstances[instanceName]
	if instanceExists {
		if _, nodeExists := instanceObj.nodesDeployedTo[nodeName]; nodeExists {
			return true
		}
	}

	return false
}

func (asw *actualStateOfWorld) GetDeployedInstances() []DeployedInstance {
	asw.RLock()
	defer asw.RUnlock()

	deployedInstances := make([]DeployedInstance, 0 /* len */, len(asw.deployedInstances) /* cap */)
	for _, instanceObj := range asw.deployedInstances {
		for _, nodeObj := range instanceObj.nodesDeployedTo {
			deployedInstances = append(
				deployedInstances,
				getDeployedInstance(&instanceObj, &nodeObj))
		}
	}

	return deployedInstances
}

func (asw *actualStateOfWorld) GetDeployedInstancesForNode(
	nodeName types.NodeName) []DeployedInstance {
	asw.RLock()
	defer asw.RUnlock()

	deployedInstances := make(
		[]DeployedInstance, 0 /* len */, len(asw.deployedInstances) /* cap */)
	for _, instanceObj := range asw.deployedInstances {
		for actualNodeName, nodeObj := range instanceObj.nodesDeployedTo {
			if actualNodeName == nodeName {
				deployedInstances = append(
					deployedInstances,
					getDeployedInstance(&instanceObj, &nodeObj))
			}
		}
	}

	return deployedInstances
}

func (asw *actualStateOfWorld) GetDeployedInstancesPerNode() map[types.NodeName][]operationexecutor.DeployedInstance {
	asw.RLock()
	defer asw.RUnlock()

	deployedInstancesPerNode := make(map[types.NodeName][]operationexecutor.DeployedInstance)
	for _, instanceObj := range asw.deployedInstances {
		for nodeName, nodeObj := range instanceObj.nodesDeployedTo {
			instances := deployedInstancesPerNode[nodeName]
			instances = append(instances, getDeployedInstance(&instanceObj, &nodeObj).DeployedInstance)
			deployedInstancesPerNode[nodeName] = instances
		}
	}

	return deployedInstancesPerNode
}

func (asw *actualStateOfWorld) GetNodesForInstance(instanceName v1.UniqueInstanceName) []types.NodeName {
	asw.RLock()
	defer asw.RUnlock()

	instanceObj, instanceExists := asw.deployedInstances[instanceName]
	if !instanceExists || len(instanceObj.nodesDeployedTo) == 0 {
		return []types.NodeName{}
	}

	nodes := []types.NodeName{}
	for k := range instanceObj.nodesDeployedTo {
		nodes = append(nodes, k)
	}
	return nodes
}

func (asw *actualStateOfWorld) GetInstancesToReportDeployed() map[types.NodeName][]v1.DeployedInstance {
	asw.RLock()
	defer asw.RUnlock()

	instancesToReportDeployed := make(map[types.NodeName][]v1.DeployedInstance)
	for nodeName, nodeToUpdateObj := range asw.nodesToUpdateStatusFor {
		if nodeToUpdateObj.statusUpdateNeeded {
			deployedInstances := make(
				[]v1.DeployedInstance,
				len(nodeToUpdateObj.instancesToReportAsDeployed) /* len */)
			i := 0
			for _, instance := range nodeToUpdateObj.instancesToReportAsDeployed {
				deployedInstances[i] = v1.DeployedInstance{
					Name:       instance,
					DevicePath: asw.deployedInstances[instance].devicePath,
				}
				i++
			}
			instancesToReportDeployed[nodeToUpdateObj.nodeName] = deployedInstances
		}
		// When GetInstancesToReportDeployed is called by node status updater, the current status
		// of this node will be updated, so set the flag statusUpdateNeeded to false indicating
		// the current status is already updated.
		if err := asw.updateNodeStatusUpdateNeeded(nodeName, false); err != nil {
			glog.Errorf("Failed to update statusUpdateNeeded field when getting instances: %v", err)
		}
	}

	return instancesToReportDeployed
}

func (asw *actualStateOfWorld) GetNodesToUpdateStatusFor() map[types.NodeName]nodeToUpdateStatusFor {
	return asw.nodesToUpdateStatusFor
}

func getDeployedInstance(
	deployedInstance *deployedInstance,
	nodeDeployedTo *nodeDeployedTo) DeployedInstance {
	return DeployedInstance{
		DeployedInstance: operationexecutor.DeployedInstance{
			InstanceName:         deployedInstance.instanceName,
			InstanceSpec:         deployedInstance.spec,
			NodeName:           nodeDeployedTo.nodeName,
			DevicePath:         deployedInstance.devicePath,
			PluginIsDeployable: true,
		},
		MountedByNode:       nodeDeployedTo.mountedByNode,
		DestroyRequestedTime: nodeDeployedTo.destroyRequestedTime}
}
