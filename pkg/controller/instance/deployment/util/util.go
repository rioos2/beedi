/*
Copyright 2017 The Kubernetes Authors.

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

package util

import (
	"fmt"

	//"github.com/golang/glog"
	"k8s.io/api/core/v1"
	//"k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/api"
	//corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/cache"
	"gitlab.com/rioos/beedi/pkg/instance"
	//"gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
)

// CreateInstanceSpec creates and returns a mutatable instance.Spec object for the
// specified instance. It dereference any PVC to get PV objects, if needed.
func CreateInstanceSpec(assembly v1.Assembly, assemblyFacNamespace string) (*instance.Spec, error) {
	// Do not return the original instance object, since it's from the shared
	// informer it may be mutated by another consumer.
	clonedAssemblyFacInstanceObj, err := api.Scheme.DeepCopy(&assembly)
	if err != nil || clonedAssemblyFacInstanceObj == nil {
		return nil, fmt.Errorf(
			"failed to deep copy %q instance object. err=%v", assembly.Name, err)
	}

	// // **RIO** have to convert Assembly to Instance
	// oneInstance := &v1.Instance{
	// 	Name: assembly.Name,
	// 	InstanceSource: v1.InstanceSource{
	// 		One: &v1.OneInstanceSource{
	// 			InstanceID: string(assembly.UID),
	// 		},
	// 	},
	// }
	clonedAssembly, ok := clonedAssemblyFacInstanceObj.(*v1.Assembly)
	if !ok {
		return nil, fmt.Errorf("failed to cast clonedAssemblyInstance %#v to v1.Instance", clonedAssemblyFacInstanceObj)
	}

	return instance.NewSpecFromInstance(&v1.Instance{Name: clonedAssembly.Name}), nil
}

// DetermineInstanceAction returns true if instance and assembly needs to be added to dswp
// and it returns false if instance and assembly needs to be removed from dswp
func DetermineInstanceAction(assemblyfac *v1.AssemblyFactory, desiredStateOfWorld cache.DesiredStateOfWorld, defaultAction bool) bool {
	// if assemblyfac == nil || len(assemblyfac.Spec.Instances) <= 0 {
	// 	return defaultAction
	// }
	// nodeName := types.NodeName(assembly.Spec.NodeName)
	// keepTerminatedAssemblyInstance := desiredStateOfWorld.GetKeepTerminatedAssemblyInstancesForNode(nodeName)
	//
	// if cloudhelper.IsAssemblyTerminated(assemblyfac, assembly.Status) {
	// 	// if assembly is terminate we let kubelet policy dictate if instance
	// 	// should be detached or not
	// 	return keepTerminatedAssemblyInstance
	// }
	return defaultAction
}

// // ProcessAssemblyInstances processes the instances in the given assembly and adds them to the
// // desired state of the world if addInstances is true, otherwise it removes them.
func ProcessAssemblyFactoryInstances(assemblyfac *v1.AssemblyFactory, addInstances bool, desiredStateOfWorld cache.DesiredStateOfWorld, instancePluginMgr *instance.CloudPluginMgr) {
	// 	if assembly == nil {
	// 		return
	// 	}
	//
	// 	if len(assembly.Spec.Instances) <= 0 {
	// 		glog.V(10).Infof("Skipping processing of assembly %q/%q: it has no instances.",
	// 			assembly.Namespace,
	// 			assembly.Name)
	// 		return
	// 	}
	//
	// 	 nodeName := types.NodeName(assembly.Spec.NodeName)
	// 	if nodeName == "" {
	// 		glog.V(10).Infof(
	// 			"Skipping processing of assembly %q/%q: it is not scheduled to a node.",
	// 			assembly.Namespace,
	// 			assembly.Name)
	// 		return
	// 	} else if !desiredStateOfWorld.NodeExists(nodeName) {
	// 		// If the node the assembly is scheduled to does not exist in the desired
	// 		// state of the world data structure, that indicates the node is not
	// 		// yet managed by the controller. Therefore, ignore the assembly.
	// 		glog.V(10).Infof(
	// 			"Skipping processing of assembly %q/%q: it is scheduled to node %q which is not managed by the controller.",
	// 			assembly.Namespace,
	// 			assembly.Name,
	// 			nodeName)
	// 		return
	// 	}
	//
	// 	// Process instance spec for each instance defined in assembly
	// 	for _, assemblyInstance := range assembly.Spec.Instances {
	// 		instanceSpec, err := CreateInstanceSpec(assemblyInstance, assembly.Namespace)
	// 		if err != nil {
	// 			glog.V(10).Infof(
	// 				"Error processing instance %q for assembly %q/%q: %v",
	// 				assemblyInstance.Name,
	// 				assembly.Namespace,
	// 				assembly.Name,
	// 				err)
	// 			continue
	// 		}
	//
	// 		attachableInstancePlugin, err :=
	// 			instancePluginMgr.FindDeployablePluginBySpec(instanceSpec)
	// 		if err != nil || attachableInstancePlugin == nil {
	// 			glog.V(10).Infof(
	// 				"Skipping instance %q for assembly %q/%q: it does not implement attacher interface. err=%v",
	// 				assemblyInstance.Name,
	// 				assembly.Namespace,
	// 				assembly.Name,
	// 				err)
	// 			continue
	// 		}
	//
	// 		uniqueAssemblyName := instancehelper.GetUniqueAssemblyName(assembly)
	// 		if addInstances {
	// 			// Add instance to desired state of world
	// 			_, err := desiredStateOfWorld.AddAssemblyFac(
	// 				uniqueAssemblyName, assembly, instanceSpec, nodeName)
	// 			if err != nil {
	// 				glog.V(10).Infof(
	// 					"Failed to add instance %q for assembly %q/%q to desiredStateOfWorld. %v",
	// 					assemblyInstance.Name,
	// 					assembly.Namespace,
	// 					assembly.Name,
	// 					err)
	// 			}
	//
	// 		} else {
	// 			// Remove instance from desired state of world
	// 			uniqueInstanceName, err := instancehelper.GetUniqueInstanceNameFromSpec(
	// 				attachableInstancePlugin, instanceSpec)
	// 			if err != nil {
	// 				glog.V(10).Infof(
	// 					"Failed to delete instance %q for assembly %q/%q from desiredStateOfWorld. GetUniqueInstanceNameFromSpec failed with %v",
	// 					assemblyInstance.Name,
	// 					assembly.Namespace,
	// 					assembly.Name,
	// 					err)
	// 				continue
	// 			}
	// 			desiredStateOfWorld.DeleteAssembly(
	// 				uniqueAssemblyName, uniqueInstanceName, nodeName)
	// 		}
	// 	}
	return
}
