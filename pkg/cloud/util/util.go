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

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/api"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/cache"
	"gitlab.com/rioos/beedi/pkg/cloud"
	"gitlab.com/rioos/beedi/pkg/cloud/util/cloudhelper"
)

// CreateVolumeSpec creates and returns a mutatable volume.Spec object for the
// specified volume. It dereference any PVC to get PV objects, if needed.
func CreateInstanceSpec(asmInstance v1.Instance, assemblyNamespace string) (*cloud.Instance, error) {
	// if pvcSource := podVolume.VolumeSource.PersistentVolumeClaim; pvcSource != nil {
	// 	glog.V(10).Infof(
	// 		"Found PVC, ClaimName: %q/%q",
	// 		assemblyNamespace,
	// 		"")
  //
	// 	// If podVolume is a PVC, fetch the real PV behind the claim
	// 	pvName, pvcUID, err := getPVCFromCacheExtractPV(
	// 		podNamespace, pvcSource.ClaimName, pvcLister)
	// 	if err != nil {
	// 		return nil, fmt.Errorf(
	// 			"error processing PVC %q/%q: %v",
	// 			podNamespace,
	// 			pvcSource.ClaimName,
	// 			err)
	// 	}
  //
	// 	glog.V(10).Infof(
	// 		"Found bound PV for PVC (ClaimName %q/%q pvcUID %v): pvName=%q",
	// 		podNamespace,
	// 		pvcSource.ClaimName,
	// 		pvcUID,
	// 		pvName)
  //
	// 	// Fetch actual PV object
	// 	volumeSpec, err := getPVSpecFromCache(
	// 		pvName, pvcSource.ReadOnly, pvcUID, pvLister)
	// 	if err != nil {
	// 		return nil, fmt.Errorf(
	// 			"error processing PVC %q/%q: %v",
	// 			podNamespace,
	// 			pvcSource.ClaimName,
	// 			err)
	// 	}
  //
	// 	glog.V(10).Infof(
	// 		"Extracted volumeSpec (%v) from bound PV (pvName %q) and PVC (ClaimName %q/%q pvcUID %v)",
	// 		volumeSpec.Name,
	// 		pvName,
	// 		podNamespace,
	// 		pvcSource.ClaimName,
	// 		pvcUID)
  //
	// 	return volumeSpec, nil
	// }

	// Do not return the original volume object, since it's from the shared
	// informer it may be mutated by another consumer.
	clonedAssemblyInstanceObj, err := api.Scheme.DeepCopy(&asmInstance)
	if err != nil || clonedAssemblyInstanceObj == nil {
		return nil, fmt.Errorf(
			"failed to deep copy %q instance object. err=%v", podVolume.Name, err)
	}

	clonedAssemblyInstance, ok := clonedAssemblyInstanceObj.(*v1.Instance)
	if !ok {
		return nil, fmt.Errorf("failed to cast clonedAssemblyInstance %#v to v1.Volume", clonedAssemblyInstance)
	}

	return cloud.NewSpecFromInstance(clonedAssemblyInstance), nil
}

// DetermineVolumeAction returns true if volume and pod needs to be added to dswp
// and it returns false if volume and pod needs to be removed from dswp
func DetermineInstanceAction(asm *v1.Assembly, desiredStateOfWorld cache.DesiredStateOfWorld, defaultAction bool) bool {
	// if asm == nil || len(asm.Spec.Volumes) <= 0 {
	// 	return defaultAction
	// }
	// nodeName := types.NodeName(pod.Spec.NodeName)
	// keepTerminatedPodVolume := desiredStateOfWorld.GetKeepTerminatedPodVolumesForNode(nodeName)
  //
	// if volumehelper.IsPodTerminated(pod, pod.Status) {
	// 	// if pod is terminate we let kubelet policy dictate if volume
	// 	// should be detached or not
	// 	return keepTerminatedPodVolume
	// }
	return defaultAction
}

// ProcessPodVolumes processes the volumes in the given pod and adds them to the
// desired state of the world if addVolumes is true, otherwise it removes them.
func ProcessAssemblyInstance(asm *v1.Assembly, addVolumes bool, desiredStateOfWorld cache.DesiredStateOfWorld, volumePluginMgr *volume.VolumePluginMgr, pvcLister corelisters.PersistentVolumeClaimLister, pvLister corelisters.PersistentVolumeLister) {
	if asm == nil {
		return
	}

	if len(asm.Spec.Volumes) <= 0 {
		glog.V(10).Infof("Skipping processing of pod %q/%q: it has no volumes.",
			asm.Namespace,
			asm.Name)
		return
	}

	nodeName := types.NodeName(asm.Spec.NodeName)
	if nodeName == "" {
		glog.V(10).Infof(
			"Skipping processing of pod %q/%q: it is not scheduled to a node.",
			pod.Namespace,
			pod.Name)
		return
	} else if !desiredStateOfWorld.NodeExists(nodeName) {
		// If the node the pod is scheduled to does not exist in the desired
		// state of the world data structure, that indicates the node is not
		// yet managed by the controller. Therefore, ignore the pod.
		glog.V(10).Infof(
			"Skipping processing of pod %q/%q: it is scheduled to node %q which is not managed by the controller.",
			pod.Namespace,
			pod.Name,
			nodeName)
		return
	}

	// Process volume spec for each volume defined in pod
	for _, podVolume := range pod.Spec.Volumes {
		volumeSpec, err := CreateInstanceSpec(asmInstance, asm.Namespace)
		if err != nil {
			glog.V(10).Infof(
				"Error processing volume %q for pod %q/%q: %v",
				asmInstance.Name,
				asm.Namespace,
				asm.Name,
				err)
			continue
		}

		deployableCloudPlugin, err :=
			cloudPluginMgr.FindAttachablePluginBySpec(instanceSpec)
		if err != nil || deployableCloudPlugin == nil {
			glog.V(10).Infof(
				"Skipping volume %q for pod %q/%q: it does not implement attacher interface. err=%v",
        asmInstance.Name,
				asm.Namespace,
				asm.Name,
				err)
			continue
		}

		uniqueAsmName := cloudhelper.GetUniqueAssemblyName(asm)
		if addVolumes {
			// Add volume to desired state of world
			_, err := desiredStateOfWorld.AddAssembly(
				uniqueAsmName, asm, instanceSpec, nodeName)
			if err != nil {
				glog.V(10).Infof(
					"Failed to add volume %q for pod %q/%q to desiredStateOfWorld. %v",
          asmInstance.Name,
  				asm.Namespace,
  				asm.Name,
					err)
			}

		} else {
			// Remove volume from desired state of world
			uniqueInstanceName, err := cloudhelper.GetUniqueVolumeNameFromSpec(
				deployableCloudPlugin, instanceSpec)
			if err != nil {
				glog.V(10).Infof(
					"Failed to delete volume %q for pod %q/%q from desiredStateOfWorld. GetUniqueVolumeNameFromSpec failed with %v",
          asmInstance.Name,
  				asm.Namespace,
  				asm.Name,
					err)
				continue
			}
			desiredStateOfWorld.DeleteAssembly(
				uniqueAsmName, uniqueInstanceName, nodeName)
		}
	}
	return
}
