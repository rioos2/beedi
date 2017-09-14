/*
Copyright 2015 The Kubernetes Authors.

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

package assembly

import (
	"gitlab.com/rioos/beedi/pkg/api"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Visitor is called with each object name, and returns true if visiting should continue
type Visitor func(name string) (shouldContinue bool)

// VisitAssemblySecretNames invokes the visitor function with the name of every secret
// referenced by the assembly spec. If visitor returns false, visiting is short-circuited.
// Transitive references (e.g. assembly -> pvc -> pv -> secret) are not visited.
// Returns true if visiting completed, false if visiting was short-circuited.
func VisitAssemblySecretNames(assembly *api.Assembly, visitor Visitor) bool {
	// for _, reference := range assembly.Spec.ImagePullSecrets {
	// 	if !visitor(reference.Name) {
	// 		return false
	// 	}
	// }
	// for i := range assembly.Spec.InitContainers {
	// 	if !visitContainerSecretNames(&assembly.Spec.InitContainers[i], visitor) {
	// 		return false
	// 	}
	// }
	// for i := range assembly.Spec.Containers {
	// 	if !visitContainerSecretNames(&assembly.Spec.Containers[i], visitor) {
	// 		return false
	// 	}
	// }
	// var source *api.VolumeSource
	// for i := range assembly.Spec.Volumes {
	// 	source = &assembly.Spec.Volumes[i].VolumeSource
	// 	switch {
	// 	case source.AzureFile != nil:
	// 		if len(source.AzureFile.SecretName) > 0 && !visitor(source.AzureFile.SecretName) {
	// 			return false
	// 		}
	// 	case source.CephFS != nil:
	// 		if source.CephFS.SecretRef != nil && !visitor(source.CephFS.SecretRef.Name) {
	// 			return false
	// 		}
	// 	case source.FlexVolume != nil:
	// 		if source.FlexVolume.SecretRef != nil && !visitor(source.FlexVolume.SecretRef.Name) {
	// 			return false
	// 		}
	// 	case source.Projected != nil:
	// 		for j := range source.Projected.Sources {
	// 			if source.Projected.Sources[j].Secret != nil {
	// 				if !visitor(source.Projected.Sources[j].Secret.Name) {
	// 					return false
	// 				}
	// 			}
	// 		}
	// 	case source.RBD != nil:
	// 		if source.RBD.SecretRef != nil && !visitor(source.RBD.SecretRef.Name) {
	// 			return false
	// 		}
	// 	case source.Secret != nil:
	// 		if !visitor(source.Secret.SecretName) {
	// 			return false
	// 		}
	// 	case source.ScaleIO != nil:
	// 		if source.ScaleIO.SecretRef != nil && !visitor(source.ScaleIO.SecretRef.Name) {
	// 			return false
	// 		}
	// 	case source.ISCSI != nil:
	// 		if source.ISCSI.SecretRef != nil && !visitor(source.ISCSI.SecretRef.Name) {
	// 			return false
	// 		}
	// 	case source.StorageOS != nil:
	// 		if source.StorageOS.SecretRef != nil && !visitor(source.StorageOS.SecretRef.Name) {
	// 			return false
	// 		}
	// 	}
	// }
	return true
}

func visitContainerSecretNames(container *api.Container, visitor Visitor) bool {
	for _, env := range container.EnvFrom {
		if env.SecretRef != nil {
			if !visitor(env.SecretRef.Name) {
				return false
			}
		}
	}
	for _, envVar := range container.Env {
		if envVar.ValueFrom != nil && envVar.ValueFrom.SecretKeyRef != nil {
			if !visitor(envVar.ValueFrom.SecretKeyRef.Name) {
				return false
			}
		}
	}
	return true
}

// VisitAssemblyConfigmapNames invokes the visitor function with the name of every configmap
// referenced by the assembly spec. If visitor returns false, visiting is short-circuited.
// Transitive references (e.g. assembly -> pvc -> pv -> secret) are not visited.
// Returns true if visiting completed, false if visiting was short-circuited.
func VisitAssemblyConfigmapNames(assembly *api.Assembly, visitor Visitor) bool {
// 	for i := range assembly.Spec.InitContainers {
// 		if !visitContainerConfigmapNames(&assembly.Spec.InitContainers[i], visitor) {
// 			return false
// 		}
// 	}
// 	for i := range assembly.Spec.Containers {
// 		if !visitContainerConfigmapNames(&assembly.Spec.Containers[i], visitor) {
// 			return false
// 		}
// 	}
// 	var source *api.VolumeSource
// 	for i := range assembly.Spec.Volumes {
// 		source = &assembly.Spec.Volumes[i].VolumeSource
// 		switch {
// 		case source.Projected != nil:
// 			for j := range source.Projected.Sources {
// 				if source.Projected.Sources[j].ConfigMap != nil {
// 					if !visitor(source.Projected.Sources[j].ConfigMap.Name) {
// 						return false
// 					}
// 				}
// 			}
// 		case source.ConfigMap != nil:
// 			if !visitor(source.ConfigMap.Name) {
// 				return false
// 			}
// 		}
// 	}
// 	return true
// }
//
// func visitContainerConfigmapNames(container *api.Container, visitor Visitor) bool {
// 	for _, env := range container.EnvFrom {
// 		if env.ConfigMapRef != nil {
// 			if !visitor(env.ConfigMapRef.Name) {
// 				return false
// 			}
// 		}
// 	}
// 	for _, envVar := range container.Env {
// 		if envVar.ValueFrom != nil && envVar.ValueFrom.ConfigMapKeyRef != nil {
// 			if !visitor(envVar.ValueFrom.ConfigMapKeyRef.Name) {
// 				return false
// 			}
// 		}
// 	}
 	return true
}

// IsAssemblyReady returns true if a assembly is ready; false otherwise.
func IsAssemblyReady(assembly *api.Assembly) bool {
	return IsAssemblyReadyConditionTrue(assembly.Status)
}

// IsAssemblyReadyConditionTrue retruns true if a assembly is ready; false otherwise.
func IsAssemblyReadyConditionTrue(status *api.AssemblyStatus) bool {
	condition := GetAssemblyReadyCondition(status)
	return condition != nil && condition.Status == api.ConditionTrue
}

// GetAssemblyReadyCondition extracts the assembly ready condition from the given status and returns that.
// Returns nil if the condition is not present.
func GetAssemblyReadyCondition(status *api.AssemblyStatus) *api.AssemblyCondition {
	_, condition := GetAssemblyCondition(status, api.AssemblyReady)
	return condition
}

// GetAssemblyCondition extracts the provided condition from the given status and returns that.
// Returns nil and -1 if the condition is not present, and the index of the located condition.
func GetAssemblyCondition(status *api.AssemblyStatus, conditionType api.AssemblyConditionType) (int, *api.AssemblyCondition) {
	if status == nil {
		return -1, nil
	}
	for i := range status.Conditions {
		if status.Conditions[i].ConditionType == conditionType {
			return i, &status.Conditions[i]
		}
	}
	return -1, nil
}

// UpdateAssemblyCondition updates existing assembly condition or creates a new one. Sets LastTransitionTime to now if the
// status has changed.
// Returns true if assembly condition has changed or has been added.
func UpdateAssemblyCondition(status *api.AssemblyStatus, condition *api.AssemblyCondition) bool {
	condition.LastTransitionTime = metav1.Now().String()
	// Try to find this assembly condition.
	conditionIndex, oldCondition := GetAssemblyCondition(status, condition.ConditionType)

	if oldCondition == nil {
		// We are adding new assembly condition.
		status.Conditions = append(status.Conditions, *condition)
		return true
	}
	// We are updating an existing condition, so we need to check if it has changed.
	if condition.Status == oldCondition.Status {
		condition.LastTransitionTime = oldCondition.LastTransitionTime
	}

	isEqual := condition.Status == oldCondition.Status &&
		condition.Reason == oldCondition.Reason &&
		condition.Message == oldCondition.Message &&
		condition.LastProbeTime == oldCondition.LastProbeTime &&
		condition.LastTransitionTime == oldCondition.LastTransitionTime
		//condition.LastProbeTime.Equal(oldCondition.LastProbeTime) &&
		//condition.LastTransitionTime.Equal(oldCondition.LastTransitionTime)

	status.Conditions[conditionIndex] = *condition
	// Return true if one of the fields have changed.
	return !isEqual
}
