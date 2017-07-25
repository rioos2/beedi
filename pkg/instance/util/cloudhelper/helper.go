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

// Package instancehelper contains consts and helper methods used by various
// instance components (attach/detach controller, kubelet, etc.).
package cloudhelper

import (
	"fmt"
	"strings"

	"k8s.io/api/core/v1"
	// "gitlab.com/rioos/beedi/pkg/instance"
	instance "gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/types"
)

const (
	// ControllerManagedAttachAnnotation is the key of the annotation on Node
	// objects that indicates attach/detach operations for the node should be
	// managed by the attach/detach controller
	ControllerManagedAttachAnnotation string = "instances.kubernetes.io/controller-managed-attach-detach"

	// KeepTerminatedAssemblyInstancesAnnotation is the key of the annotation on Node
	// that decides if assembly instances are unmounted when assembly is terminated
	KeepTerminatedAssemblyInstancesAnnotation string = "instances.kubernetes.io/keep-terminated-assembly-instances"

	// InstanceGidAnnotationKey is the of the annotation on the PersistentInstance
	// object that specifies a supplemental GID.
	InstanceGidAnnotationKey = "pv.beta.kubernetes.io/gid"

	// InstanceDynamicallyCreatedByKey is the key of the annotation on PersistentInstance
	// object created dynamically
	InstanceDynamicallyCreatedByKey = "kubernetes.io/createdby"
)

// GetUniqueAssemblyName returns a unique identifier to reference a assembly by
func GetUniqueAssemblyName(asm *v1.Assembly) types.UniqueAssemblyName {
	return types.UniqueAssemblyName(asm.UID)
}

// GetUniqueAssemblyFactoryName returns a unique identifier to reference a assembly by
func GetUniqueAssemblyFactoryName(asmf *v1.AssemblyFactory) types.UniqueAssemblyFactoryName {
	return types.UniqueAssemblyFactoryName(asmf.UID)
}

// GetUniqueInstanceName returns a unique name representing the instance/plugin.
// Caller should ensure that instanceName is a name/ID uniquely identifying the
// actual backing device, directory, path, etc. for a particular instance.
// The returned name can be used to uniquely reference the instance, for example,
// to prevent operations (attach/detach or mount/unmount) from being triggered
// on the same instance.
func GetUniqueInstanceName(pluginName, instanceName string) v1.UniqueInstanceName {
	return v1.UniqueInstanceName(fmt.Sprintf("%s/%s", pluginName, instanceName))
}

// GetUniqueInstanceNameForNonAttachableInstance returns the unique instance name
// for a non-attachable instance.
func GetUniqueInstanceNameForNonDeployableInstance(
	asmName types.UniqueAssemblyFactoryName, cloudPlugin instance.CloudPlugin, instanceSpec *instance.Spec) v1.UniqueInstanceName {
	return v1.UniqueInstanceName(
		fmt.Sprintf("%s/%v-%s", cloudPlugin.GetPluginName(), asmName, instanceSpec.Name()))
}

// GetUniqueInstanceNameFromSpec uses the given CloudPlugin to generate a unique
// name representing the instance defined in the specified instance spec.
// This returned name can be used to uniquely reference the actual backing
// device, directory, path, etc. referenced by the given instanceSpec.
// If the given plugin does not support the instance spec, this returns an error.
func GetUniqueInstanceNameFromSpec(
	cloudPlugin instance.CloudPlugin,
	instanceSpec *instance.Spec) (v1.UniqueInstanceName, error) {
	if cloudPlugin == nil {
		return "", fmt.Errorf(
			"cloudPlugin should not be nil. instanceSpec.Name=%q",
			instanceSpec.Name())
	}

	instanceName, err := cloudPlugin.GetInstanceName(instanceSpec)
	if err != nil || instanceName == "" {
		return "", fmt.Errorf(
			"failed to GetInstanceName from cloudPlugin for instanceSpec %q err=%v",
			instanceSpec.Name(),
			err)
	}

	return GetUniqueInstanceName(
			cloudPlugin.GetPluginName(),
			instanceName),
		nil
}

// IsAssemblyTerminated checks if assembly is terminated
func IsAssemblyFacTerminated(assembly *v1.AssemblyFactory, status string) bool { //assemblyStatus v1.AssemblyStatus
	return true
	//assemblyStatus.Status == v1.AssemblyFailed || assemblyStatus.Status == v1.AssemblySucceeded || (assembly.DeletionTimestamp != nil && notRunning(assemblyStatus.ContainerStatuses))
}

// IsAssemblyTerminated checks if assembly is terminated
func IsAssemblyTerminated(assembly *v1.Assembly, status string) bool { //assemblyStatus v1.AssemblyStatus
	return true
	//assemblyStatus.Status == v1.AssemblyFailed || assemblyStatus.Status == v1.AssemblySucceeded || (assembly.DeletionTimestamp != nil && notRunning(assemblyStatus.ContainerStatuses))
}

// // notRunning returns true if every status is terminated or waiting, or the status list
// // is empty.
// func notRunning(statuses []v1.ContainerStatus) bool {
// 	for _, status := range statuses {
// 		if status.State.Terminated == nil && status.State.Waiting == nil {
// 			return false
// 		}
// 	}
// 	return true
// }

// SplitUniqueName splits the unique name to plugin name and instance name strings. It expects the uniqueName to follow
// the fromat plugin_name/instance_name and the plugin name must be namespaced as descibed by the plugin interface,
// i.e. namespace/plugin containing exactly one '/'. This means the unique name will always be in the form of
// plugin_namespace/plugin/instance_name, see k8s.io/kubernetes/pkg/instance/plugins.go CloudPlugin interface
// description and pkg/cloud/util/cloudhelper/instancehelper.go GetUniqueInstanceNameFromSpec that constructs
// the unique instance names.
func SplitUniqueName(uniqueName v1.UniqueInstanceName) (string, string, error) {
	components := strings.SplitN(string(uniqueName), "/", 3)
	if len(components) != 3 {
		return "", "", fmt.Errorf("cannot split instance unique name %s to plugin/instance components", uniqueName)
	}
	pluginName := fmt.Sprintf("%s/%s", components[0], components[1])
	return pluginName, components[2], nil
}
