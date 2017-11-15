/*
Copyright 2016 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package docker

import (
	"encoding/json"
	"strconv"

	"github.com/golang/glog"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

const (
	// TODO: change those label names to follow rioos's format
	assemblyDeletionGracePeriodLabel    = "io.rioos.assembly.deletionGracePeriod"
	assemblyTerminationGracePeriodLabel = "io.rioos.assembly.terminationGracePeriod"

	containerHashLabel                     = "io.rioos.container.hash"
	containerRestartCountLabel             = "io.rioos.container.restartCount"
	containerTerminationMessagePathLabel   = "io.rioos.container.terminationMessagePath"
	containerTerminationMessagePolicyLabel = "io.rioos.container.terminationMessagePolicy"
	containerPreStopHandlerLabel           = "io.rioos.container.preStopHandler"
	containerPortsLabel                    = "io.rioos.container.ports"
)

type labeledAssemblySandboxInfo struct {
	// Labels from v1.Assembly
	Labels       map[string]string
	AssemblyName      string
	AssemblyNamespace string
	AssemblyUID       riotypes.UID
}

type annotatedAssemblySandboxInfo struct {
	// Annotations from v1.Assembly
	Annotations map[string]string
}

type labeledContainerInfo struct {
	ContainerName string
	AssemblyName       string
	AssemblyNamespace  string
	AssemblyUID        riotypes.UID
}

type annotatedContainerInfo struct {
	Hash                      uint64
	RestartCount              int
	AssemblyDeletionGracePeriod    *int64
	AssemblyTerminationGracePeriod *int64
	TerminationMessagePath    string
	TerminationMessagePolicy  v1.TerminationMessagePolicy
	PreStopHandler            *v1.Handler
	ContainerPorts            []v1.ContainerPort
}

// newAssemblyLabels creates assembly labels from v1.Assembly.
func newAssemblyLabels(assembly *v1.Assembly) map[string]string {
	labels := map[string]string{}

	// Get labels from v1.Assembly
	for k, v := range assembly.Labels {
		labels[k] = v
	}

	labels[types.RioosAssemblyNameLabel] = assembly.Name
	labels[types.RioosAssemblyNamespaceLabel] = assembly.Namespace
	labels[types.RioosAssemblyUIDLabel] = string(assembly.UID)

	return labels
}

// newAssemblyAnnotations creates assembly annotations from v1.Assembly.
func newAssemblyAnnotations(assembly *v1.Assembly) map[string]string {
	return assembly.Annotations
}

// newContainerLabels creates container labels from v1.Container and v1.Assembly.
func newContainerLabels(container *v1.Container, config *rioruntime.ContainerConfig) map[string]string {
	labels := map[string]string{}
	labels[types.RioosAssemblyNameLabel] = config.Name
	labels[types.RioosAssemblyNamespaceLabel] = config.Namespace
	labels[types.RioosAssemblyUIDLabel] = config.Id  // string(config.UID)
	labels[types.RioosContainerNameLabel] = config.Name

	return labels
}

// newContainerAnnotations creates container annotations from v1.Container and v1.Assembly.
func newContainerAnnotations(container *v1.Container, assemblyfactory *v1.AssemblyFactory, restartCount int) map[string]string {
	annotations := map[string]string{}
	annotations[containerHashLabel] = strconv.FormatUint(rioruntime.HashContainer(container), 16)
	annotations[containerRestartCountLabel] = strconv.Itoa(restartCount)
	annotations[containerTerminationMessagePathLabel] = container.TerminationMessagePath
	annotations[containerTerminationMessagePolicyLabel] = string(container.TerminationMessagePolicy)

	// if assembly.DeletionGracePeriodSeconds != nil {
	// 	annotations[assemblyDeletionGracePeriodLabel] = strconv.FormatInt(*assembly.DeletionGracePeriodSeconds, 10)
	// }
	// if assembly.Spec.TerminationGracePeriodSeconds != nil {
	// 	annotations[assemblyTerminationGracePeriodLabel] = strconv.FormatInt(*assembly.Spec.TerminationGracePeriodSeconds, 10)
	// }
	//
	// if container.Lifecycle != nil && container.Lifecycle.PreStop != nil {
	// 	// Using json enconding so that the PreStop handler object is readable after writing as a label
	// 	rawPreStop, err := json.Marshal(container.Lifecycle.PreStop)
	// 	if err != nil {
	// 		glog.Errorf("Unable to marshal lifecycle PreStop handler for container %q of assembly %q: %v", container.Name, format.Assembly(assembly), err)
	// 	} else {
	// 		annotations[containerPreStopHandlerLabel] = string(rawPreStop)
	// 	}
	// }

	if len(container.Ports) > 0 {
		rawContainerPorts, err := json.Marshal(container.Ports)
		if err != nil {
			glog.Errorf("Unable to marshal container ports for container %q for assembly %q: %v", container.Name, format.AssemblyFactory(assemblyfactory), err)
		} else {
			annotations[containerPortsLabel] = string(rawContainerPorts)
		}
	}

	return annotations
}

// getAssemblySandboxInfoFromLabels gets labeledAssemblySandboxInfo from labels.
func getAssemblySandboxInfoFromLabels(labels map[string]string) *labeledAssemblySandboxInfo {
	assemblySandboxInfo := &labeledAssemblySandboxInfo{
		Labels:       make(map[string]string),
		AssemblyName:      getStringValueFromLabel(labels, types.RioosAssemblyNameLabel),
		AssemblyNamespace: getStringValueFromLabel(labels, types.RioosAssemblyNamespaceLabel),
		AssemblyUID:       riotypes.UID(getStringValueFromLabel(labels, types.RioosAssemblyUIDLabel)),
	}

	// Remain only labels from v1.Assembly
	for k, v := range labels {
		if k != types.RioosAssemblyNameLabel && k != types.RioosAssemblyNamespaceLabel && k != types.RioosAssemblyUIDLabel {
			assemblySandboxInfo.Labels[k] = v
		}
	}

	return assemblySandboxInfo
}

// getAssemblySandboxInfoFromAnnotations gets annotatedAssemblySandboxInfo from annotations.
func getAssemblySandboxInfoFromAnnotations(annotations map[string]string) *annotatedAssemblySandboxInfo {
	return &annotatedAssemblySandboxInfo{
		Annotations: annotations,
	}
}

// getContainerInfoFromLabels gets labeledContainerInfo from labels.
func getContainerInfoFromLabels(labels map[string]string) *labeledContainerInfo {
	return &labeledContainerInfo{
		AssemblyName:       getStringValueFromLabel(labels, types.RioosAssemblyNameLabel),
		AssemblyNamespace:  getStringValueFromLabel(labels, types.RioosAssemblyNamespaceLabel),
		AssemblyUID:        riotypes.UID(getStringValueFromLabel(labels, types.RioosAssemblyUIDLabel)),
		ContainerName: getStringValueFromLabel(labels, types.RioosContainerNameLabel),
	}
}

// getContainerInfoFromAnnotations gets annotatedContainerInfo from annotations.
func getContainerInfoFromAnnotations(annotations map[string]string) *annotatedContainerInfo {
	var err error
	containerInfo := &annotatedContainerInfo{
		TerminationMessagePath:   getStringValueFromLabel(annotations, containerTerminationMessagePathLabel),
		TerminationMessagePolicy: v1.TerminationMessagePolicy(getStringValueFromLabel(annotations, containerTerminationMessagePolicyLabel)),
	}

	if containerInfo.Hash, err = getUint64ValueFromLabel(annotations, containerHashLabel); err != nil {
		glog.Errorf("Unable to get %q from annotations %q: %v", containerHashLabel, annotations, err)
	}
	if containerInfo.RestartCount, err = getIntValueFromLabel(annotations, containerRestartCountLabel); err != nil {
		glog.Errorf("Unable to get %q from annotations %q: %v", containerRestartCountLabel, annotations, err)
	}
	if containerInfo.AssemblyDeletionGracePeriod, err = getInt64PointerFromLabel(annotations, assemblyDeletionGracePeriodLabel); err != nil {
		glog.Errorf("Unable to get %q from annotations %q: %v", assemblyDeletionGracePeriodLabel, annotations, err)
	}
	if containerInfo.AssemblyTerminationGracePeriod, err = getInt64PointerFromLabel(annotations, assemblyTerminationGracePeriodLabel); err != nil {
		glog.Errorf("Unable to get %q from annotations %q: %v", assemblyTerminationGracePeriodLabel, annotations, err)
	}

	preStopHandler := &v1.Handler{}
	if found, err := getJSONObjectFromLabel(annotations, containerPreStopHandlerLabel, preStopHandler); err != nil {
		glog.Errorf("Unable to get %q from annotations %q: %v", containerPreStopHandlerLabel, annotations, err)
	} else if found {
		containerInfo.PreStopHandler = preStopHandler
	}

	containerPorts := []v1.ContainerPort{}
	if found, err := getJSONObjectFromLabel(annotations, containerPortsLabel, &containerPorts); err != nil {
		glog.Errorf("Unable to get %q from annotations %q: %v", containerPortsLabel, annotations, err)
	} else if found {
		containerInfo.ContainerPorts = containerPorts
	}

	return containerInfo
}

func getStringValueFromLabel(labels map[string]string, label string) string {
	if value, found := labels[label]; found {
		return value
	}
	// Do not report error, because there should be many old containers without label now.
	glog.V(3).Infof("Container doesn't have label %s, it may be an old or invalid container", label)
	// Return empty string "" for these containers, the caller will get value by other ways.
	return ""
}

func getIntValueFromLabel(labels map[string]string, label string) (int, error) {
	if strValue, found := labels[label]; found {
		intValue, err := strconv.Atoi(strValue)
		if err != nil {
			// This really should not happen. Just set value to 0 to handle this abnormal case
			return 0, err
		}
		return intValue, nil
	}
	// Do not report error, because there should be many old containers without label now.
	glog.V(3).Infof("Container doesn't have label %s, it may be an old or invalid container", label)
	// Just set the value to 0
	return 0, nil
}

func getUint64ValueFromLabel(labels map[string]string, label string) (uint64, error) {
	if strValue, found := labels[label]; found {
		intValue, err := strconv.ParseUint(strValue, 16, 64)
		if err != nil {
			// This really should not happen. Just set value to 0 to handle this abnormal case
			return 0, err
		}
		return intValue, nil
	}
	// Do not report error, because there should be many old containers without label now.
	glog.V(3).Infof("Container doesn't have label %s, it may be an old or invalid container", label)
	// Just set the value to 0
	return 0, nil
}

func getInt64PointerFromLabel(labels map[string]string, label string) (*int64, error) {
	if strValue, found := labels[label]; found {
		int64Value, err := strconv.ParseInt(strValue, 10, 64)
		if err != nil {
			return nil, err
		}
		return &int64Value, nil
	}
	// If the label is not found, return pointer nil.
	return nil, nil
}

// getJSONObjectFromLabel returns a bool value indicating whether an object is found.
func getJSONObjectFromLabel(labels map[string]string, label string, value interface{}) (bool, error) {
	if strValue, found := labels[label]; found {
		err := json.Unmarshal([]byte(strValue), value)
		return found, err
	}
	// If the label is not found, return not found.
	return false, nil
}
