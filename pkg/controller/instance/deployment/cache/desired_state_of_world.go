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
Package cache implements data structures used by the attach/destroy controller
to keep track of volumes, the nodes they are attached to, and the assemblys that
reference them.
*/
package cache

import (
	"fmt"
	"sync"

	"gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
	"gitlab.com/rioos/beedi/pkg/instance/util/operationexecutor"
	"gitlab.com/rioos/beedi/pkg/instance/util/types"
	"k8s.io/api/core/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
)

// DesiredStateOfWorld defines a set of thread-safe operations supported on
// the attach/destroy controller's desired state of the world cache.
// This cache contains nodes->volumes->assemblys where nodes are all the nodes
// managed by the attach/destroy controller, volumes are all the volumes that
// should be attached to the specified node, and assemblys are the assemblys that
// reference the volume and are scheduled to that node.
// Note: This is distinct from the DesiredStateOfWorld implemented by the
// kubelet volume manager. The both keep track of different objects. This
// contains attach/destroy controller specific state.
type DesiredStateOfWorld interface {
	// 	// AddNode adds the given node to the list of nodes managed by the attach/
	// 	// detach controller.
	// 	// If the node already exists this is a no-op.
	// 	// keepTerminatedPodVolumes is a property of the node that determines
	// 	// if for terminated pods volumes should be mounted and attached.
	// 	AddNode(nodeName k8stypes.NodeName, keepTerminatedPodVolumes bool)
	//
	// // DeleteNode removes the given node from the list of nodes managed by the
	// // attach/detach controller.
	// // If the node does not exist this is a no-op.
	// // If the node exists but has 1 or more child volumes, an error is returned.
	// DeleteNode(nodeName k8stypes.NodeName) error
	//
	//
	// // NodeExists returns true if the node with the specified name exists in
	// // the list of nodes managed by the attach/detach controller.
	// NodeExists(nodeName k8stypes.NodeName) bool

	// VolumeExists returns true if the volume with the specified name exists
	// in the list of volumes that should be attached to the specified node by
	// the attach detach controller.
	InstanceExists(instanceName v1.UniqueInstanceName, nodeName k8stypes.NodeName) bool

	// DeletePod removes the given pod from the list of pods that reference the
	// specified volume and are scheduled to the specified node.
	// If no pod exists in the list of pods that reference the specified volume
	// and are scheduled to the specified node, this is a no-op.
	// If a node with the name nodeName does not exist in the list of nodes
	// managed by the attach/detach attached controller, this is a no-op.
	// If no volume with the name volumeName exists in the list of managed
	// volumes under the specified node, this is a no-op.
	// If after deleting the pod, the specified volume contains no other child
	// pods, the volume is also deleted.
	DeleteAssemblyFac(assemblyFacName types.UniqueAssemblyFactoryName, instanceName v1.UniqueInstanceName, nodeName k8stypes.NodeName)

	// AddAssembly adds the given pod to the list of assemblys that reference the
	// specified volume and is scheduled to the specified node.
	// A unique volumeName is generated from the volumeSpec and returned on
	// success.
	// If the pod already exists under the specified volume, this is a no-op.
	// If volumeSpec is not an attachable volume plugin, an error is returned.
	// If no volume with the name volumeName exists in the list of volumes that
	// should be attached to the specified node, the volume is implicitly added.
	// If no node with the name nodeName exists in list of nodes managed by the
	// attach/detach attached controller, an error is returned.
	AddAssemblyFac(assemblyName types.UniqueAssemblyFactoryName, asm *v1.AssemblyFactory, instanceSpec *instance.Spec, nodeName k8stypes.NodeName) (v1.UniqueInstanceName, error)

	// GetVolumesToAttach generates and returns a list of volumes to attach
	// and the nodes they should be attached to based on the current desired
	// state of the world.
	GetInstancesToDeploy() []InstanceToDeploy
	// GetAssemblyToAdd generates and returns a map of pods based on the current desired
	// state of world
	GetAssemblyFacToAdd() map[types.UniqueAssemblyFactoryName]AssemblyFacToAdd
}

// InstanceToDeploy represents a volume that should be attached to a node.
type InstanceToDeploy struct {
	operationexecutor.InstanceToDeploy
}

// AssemblyToAdd represents a assembly that references the underlying volume and is
// scheduled to the underlying node.
type AssemblyFacToAdd struct {
	// assembly contains the api object of assemblyfactory
	AssemblyFac *v1.AssemblyFactory

	// instanceName contains the unique identifier for this volume.
	InstanceName v1.UniqueInstanceName

	// nodeName contains the name of this node.
	NodeName k8stypes.NodeName
}

// NewDesiredStateOfWorld returns a new instance of DesiredStateOfWorld.
func NewDesiredStateOfWorld(cloudPluginMgr *instance.CloudPluginMgr) DesiredStateOfWorld {
	return &desiredStateOfWorld{
		nodesManaged:   make(map[k8stypes.NodeName]nodeManaged),
		cloudPluginMgr: cloudPluginMgr,
	}
}

type desiredStateOfWorld struct {
	// nodesManaged is a map containing the set of nodes managed by the attach/
	// destroy controller. The key in this map is the name of the node and the
	// value is a node object containing more information about the node.
	nodesManaged map[k8stypes.NodeName]nodeManaged
	// volumePluginMgr is the volume plugin manager used to create volume
	// plugin objects.
	cloudPluginMgr *instance.CloudPluginMgr
	sync.RWMutex
}

// nodeManaged represents a node that is being managed by the attach/destroy
// controller.
type nodeManaged struct {
	// nodeName contains the name of this node.
	nodeName k8stypes.NodeName

	// instancesToDeploy is a map containing the set of volumes that should be
	// attached to this node. The key in the map is the name of the volume and
	// the value is a assembly object containing more information about the volume.
	instancesToDeploy map[v1.UniqueInstanceName]instanceToDeploy

	// keepTerminatedAssemblyInstances determines if for terminated assemblys(on this node) - volumes
	// should be kept mounted and attached.
	keepTerminatedAssemblyInstances bool
}

// The volume object represents a volume that should be attached to a node.
type instanceToDeploy struct {
	// multiDeployErrorReported indicates whether the multi-attach error has been reported for the given volume.
	// It is used to to prevent reporting the error from being reported more than once for a given volume.
	multiDeployErrorReported bool

	// instanceName contains the unique identifier for this volume.
	instanceName v1.UniqueInstanceName

	// spec is the volume spec containing the specification for this volume.
	// Used to generate the volume plugin object, and passed to attach/destroy
	// methods.
	spec *instance.Spec

	// scheduledAssemblyFactorys is a map containing the set of assemblys that reference this
	// volume and are scheduled to the underlying node. The key in the map is
	// the name of the assembly and the value is a assembly object containing more
	// information about the assembly.
	scheduledAssemblyFactorys map[types.UniqueAssemblyFactoryName]assemblyfactory
}

// The assembly represents a assembly that references the underlying volume and is
// scheduled to the underlying node.
type assemblyfactory struct {
	// asmFacName contains the unique identifier for this assembly
	asmFacName types.UniqueAssemblyFactoryName

	// assembly object contains the api object of assembly
	asmFacObj *v1.AssemblyFactory
}

// func (dsw *desiredStateOfWorld) AddNode(nodeName k8stypes.NodeName, keepTerminatedAssemblyInstances bool) {
// 	dsw.Lock()
// 	defer dsw.Unlock()
//
// 	if _, nodeExists := dsw.nodesManaged[nodeName]; !nodeExists {
// 		dsw.nodesManaged[nodeName] = nodeManaged{
// 			nodeName:                 nodeName,
// 			instancesToDeploy:          make(map[v1.UniqueInstanceName]instanceToDeploy),
// 			keepTerminatedAssemblyInstances: keepTerminatedAssemblyInstances,
// 		}
// 	}
// }
//
func (dsw *desiredStateOfWorld) AddAssemblyFac(
	asmFacName types.UniqueAssemblyFactoryName,
	asmFactoryToAdd *v1.AssemblyFactory,
	instanceSpec *instance.Spec,
	nodeName k8stypes.NodeName) (v1.UniqueInstanceName, error) {
	dsw.Lock()
	defer dsw.Unlock()

	nodeObj, nodeExists := dsw.nodesManaged[nodeName]
	if !nodeExists {
		return "", fmt.Errorf(
			"no node with the name %q exists in the list of managed nodes",
			nodeName)
	}

	deployableInstancePlugin, err := dsw.cloudPluginMgr.FindDeployablePluginBySpec(instanceSpec)
	if err != nil || deployableInstancePlugin == nil {
		return "", fmt.Errorf(
			"failed to get DeployablePlugin from instanceSpec for volume %q err=%v",
			instanceSpec.Name(),
			err)
	}

	instanceName, err := cloudhelper.GetUniqueInstanceNameFromSpec(
		deployableInstancePlugin, instanceSpec)
	if err != nil {
		return "", fmt.Errorf(
			"failed to GetUniqueInstanceNameFromSpec for instanceSpec %q err=%v",
			instanceSpec.Name(),
			err)
	}

	instancesObj, instanceExists := nodeObj.instancesToDeploy[instanceName]
	if !instanceExists {
		instancesObj = instanceToDeploy{
			multiDeployErrorReported: false,
			instanceName:             instanceName,
			spec:                     instanceSpec,
			scheduledAssemblyFactorys:       make(map[types.UniqueAssemblyFactoryName]assemblyfactory),
		}
		dsw.nodesManaged[nodeName].instancesToDeploy[instanceName] = instancesObj
	}
	if _, asmExists := instancesObj.scheduledAssemblyFactorys[asmFacName]; !asmExists {
		dsw.nodesManaged[nodeName].instancesToDeploy[instanceName].scheduledAssemblyFactorys[asmFacName] =
			assemblyfactory{
				asmFacName: asmFacName,
				asmFacObj:  asmFactoryToAdd,
			}
	}

	return instanceName, nil
}

//
// func (dsw *desiredStateOfWorld) DeleteNode(nodeName k8stypes.NodeName) error {
// 	dsw.Lock()
// 	defer dsw.Unlock()
//
// 	nodeObj, nodeExists := dsw.nodesManaged[nodeName]
// 	if !nodeExists {
// 		return nil
// 	}
//
// 	if len(nodeObj.instancesToDeploy) > 0 {
// 		return fmt.Errorf(
// 			"failed to delete node %q from list of nodes managed by attach/destroy controller--the node still contains %v volumes in its list of volumes to attach",
// 			nodeName,
// 			len(nodeObj.instancesToDeploy))
// 	}
//
// 	delete(
// 		dsw.nodesManaged,
// 		nodeName)
// 	return nil
// }

func (dsw *desiredStateOfWorld) DeleteAssemblyFac(
	asmFacName types.UniqueAssemblyFactoryName,
	instanceName v1.UniqueInstanceName,
	nodeName k8stypes.NodeName) {
	dsw.Lock()
	defer dsw.Unlock()

	nodeObj, nodeExists := dsw.nodesManaged[nodeName]
	if !nodeExists {
		return
	}

	instancesObj, instanceExists := nodeObj.instancesToDeploy[instanceName]
	if !instanceExists {
		return
	}
	if _, assemblyExists := instancesObj.scheduledAssemblyFactorys[asmFacName]; !assemblyExists {
		return
	}

	delete(
		dsw.nodesManaged[nodeName].instancesToDeploy[instanceName].scheduledAssemblyFactorys,
		asmFacName)

	if len(instancesObj.scheduledAssemblyFactorys) == 0 {
		delete(
			dsw.nodesManaged[nodeName].instancesToDeploy,
			instanceName)
	}
}

//
// func (dsw *desiredStateOfWorld) NodeExists(nodeName k8stypes.NodeName) bool {
// 	dsw.RLock()
// 	defer dsw.RUnlock()
//
// 	_, nodeExists := dsw.nodesManaged[nodeName]
// 	return nodeExists
// }
//
func (dsw *desiredStateOfWorld) InstanceExists(
	instanceName v1.UniqueInstanceName, nodeName k8stypes.NodeName) bool {
	dsw.RLock()
	defer dsw.RUnlock()

	nodeObj, nodeExists := dsw.nodesManaged[nodeName]
	if nodeExists {
		if _, instanceExists := nodeObj.instancesToDeploy[instanceName]; instanceExists {
			return true
		}
	}

	return false
}

// // GetKeepTerminatedAssemblyInstancesForNode determines if node wants volumes to be
// // mounted and attached for terminated assemblys
// func (dsw *desiredStateOfWorld) GetKeepTerminatedAssemblyFacInstancesForNode(nodeName k8stypes.NodeName) bool {
// 	dsw.RLock()
// 	defer dsw.RUnlock()
//
// 	if nodeName == "" {
// 		return false
// 	}
// 	if node, ok := dsw.nodesManaged[nodeName]; ok {
// 		return node.keepTerminatedAssemblyFacInstances
// 	}
// 	return false
// }
//

func (dsw *desiredStateOfWorld) GetInstancesToDeploy() []InstanceToDeploy {
	dsw.RLock()
	defer dsw.RUnlock()

	instancesToDeploy := make([]InstanceToDeploy, 0 /* len */, len(dsw.nodesManaged) /* cap */)
	for nodeName, nodeObj := range dsw.nodesManaged {
		for instanceName, instancesObj := range nodeObj.instancesToDeploy {
			instancesToDeploy = append(instancesToDeploy,
				InstanceToDeploy{
					InstanceToDeploy: operationexecutor.InstanceToDeploy{
						MultiDeployErrorReported: instancesObj.multiDeployErrorReported,
						InstanceName:             instanceName,
						InstanceSpec:             instancesObj.spec,
						NodeName:                 nodeName,
						ScheduledAssemblyFacs:    getAssemblysFromMap(instancesObj.scheduledAssemblyFactorys),
					}})
		}
	}

	return instancesToDeploy
}

// Construct a list of v1.Assembly objects from the given assembly map
func getAssemblysFromMap(asmfMap map[types.UniqueAssemblyFactoryName]assemblyfactory) []*v1.AssemblyFactory {
	assemblyFacs := make([]*v1.AssemblyFactory, 0, len(asmfMap))
	for _, asmf := range asmfMap {
		assemblyFacs = append(assemblyFacs, asmf.asmFacObj)
	}
	return assemblyFacs
}

func (dsw *desiredStateOfWorld) GetAssemblyFacToAdd() map[types.UniqueAssemblyFactoryName]AssemblyFacToAdd {
	dsw.RLock()
	defer dsw.RUnlock()

	assemblyFacs := make(map[types.UniqueAssemblyFactoryName]AssemblyFacToAdd)
	for nodeName, nodeObj := range dsw.nodesManaged {
		for instanceName, instancesObj := range nodeObj.instancesToDeploy {
			for assemblyFacUID, assemblyfac := range instancesObj.scheduledAssemblyFactorys {
				assemblyFacs[assemblyFacUID] = AssemblyFacToAdd{
					AssemblyFac:     assemblyfac.asmFacObj,
					InstanceName: instanceName,
					NodeName:     nodeName,
				}
			}
		}
	}
	return assemblyFacs
}
