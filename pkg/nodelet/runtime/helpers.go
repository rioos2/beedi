/*
Copyright 2015 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package runtime

import (
	"bytes"
	"fmt"
	"hash/adler32"
	"hash/fnv"
	"strings"
	"time"

	"github.com/golang/glog"

	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/ioutils"
	hashutil "gitlab.com/rioos/beedi/pkg/util/hash"
	"gitlab.com/rioos/beedi/third_party/forked/golang/expansion"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

// HandlerRunner runs a lifecycle handler for a container.
type HandlerRunner interface {
	Run(containerID InstanceID, assembly *v1.Assembly, container *v1.Container, handler *v1.Handler) (string, error)
}

// RuntimeHelper wraps nodelet to make container runtime
// able to get necessary informations like the RunContainerOptions, DNS settings, Host IP.
type RuntimeHelper interface {
	GenerateRunContainerOptions(assemblyfactory *v1.AssemblyFactory, container *v1.Container, assemblyIP string) (contOpts *RunContainerOptions, useClusterFirstPolicy bool, err error)

	GetClusterDNS(assemblyfactory *v1.AssemblyFactory) (dnsServers []string, dnsSearches []string, useClusterFirstPolicy bool, err error)
	// // GetAssemblyCgroupParent returns the the CgroupName identifer, and its literal cgroupfs form on the host
	// // of a assembly.
	// GetAssemblyCgroupParent(assembly *v1.Assembly) string
	// GetAssemblyDir(assemblyUID types.UID) string
	GenerateAssemblyHostNameAndDomain(name string, doamin string) (hostname string, hostDomain string, err error)
	// // GetExtraSupplementalGroupsForAssembly returns a list of the extra
	// // supplemental groups for the Assembly. These extra supplemental groups come
	// // from annotations on persistent volumes that the assembly depends on.
	// GetExtraSupplementalGroupsForAssembly(assembly *v1.Assembly) []int64
}

// ShouldContainerBeRestarted checks whether a container needs to be restarted.
// TODO(yifan): Think about how to refactor this.
func ShouldContainerBeRestarted(container *v1.Container, assembly *v1.Assembly, assemblyStatus *AssemblyStatus) bool {
	// Get latest container status.
	status := assemblyStatus.FindInstanceStatusByName(container.Name)
	// If the container was never started before, we should start it.
	// NOTE(random-liu): If all historical containers were GC'd, we'll also return true here.
	if status == nil {
		return true
	}
	// Check whether container is running
	if status.State == InstanceStateRunning {
		return false
	}
	// Always restart container in the unknown, or in the created state.
	if status.State == InstanceStateUnknown || status.State == InstanceStateCreated {
		return true
	}
	// // Check RestartPolicy for dead container
	// if assembly.Spec.RestartPolicy == v1.RestartPolicyNever {
	// 	glog.V(4).Infof("Already ran container %q of assembly %q, do nothing", container.Name, format.Assembly(assembly))
	// 	return false
	// }
	// if assembly.Spec.RestartPolicy == v1.RestartPolicyOnFailure {
	// 	// Check the exit code.
	// 	if status.ExitCode == 0 {
	// 		glog.V(4).Infof("Already successfully ran container %q of assembly %q, do nothing", container.Name, format.Assembly(assembly))
	// 		return false
	// 	}
	// }
	return true
}

// HashContainer returns the hash of the container. It is used to compare
// the running container with its desired spec.
func HashContainer(container *v1.Container) uint64 {
	hash := fnv.New32a()
	hashutil.DeepHashObject(hash, *container)
	return uint64(hash.Sum32())
}

// HashContainerLegacy returns the hash of the container. It is used to compare
// the running container with its desired spec.
// This is used by rktnetes and dockershim (for handling <=1.5 containers).
// TODO: Remove this function when rioos version is >=1.8 AND rktnetes
// update its hash function.
func HashContainerLegacy(container *v1.Container) uint64 {
	hash := adler32.New()
	hashutil.DeepHashObject(hash, *container)
	return uint64(hash.Sum32())
}

// EnvVarsToMap constructs a map of environment name to value from a slice
// of env vars.
func EnvVarsToMap(envs []EnvVar) map[string]string {
	result := map[string]string{}
	for _, env := range envs {
		result[env.Name] = env.Value
	}
	return result
}

// V1EnvVarsToMap constructs a map of environment name to value from a slice
// of env vars.
func V1EnvVarsToMap(envs []v1.EnvVar) map[string]string {
	result := map[string]string{}
	for _, env := range envs {
		result[env.Name] = env.Value
	}

	return result
}

// ExpandContainerCommandOnlyStatic substitutes only static environment variable values from the
// container environment definitions. This does *not* include valueFrom substitutions.
// TODO: callers should use ExpandContainerCommandAndArgs with a fully resolved list of environment.
func ExpandContainerCommandOnlyStatic(containerCommand []string, envs []v1.EnvVar) (command []string) {
	mapping := expansion.MappingFuncFor(V1EnvVarsToMap(envs))
	if len(containerCommand) != 0 {
		for _, cmd := range containerCommand {
			command = append(command, expansion.Expand(cmd, mapping))
		}
	}
	return command
}

func ExpandContainerCommandAndArgs(container *v1.Container, envs []EnvVar) (command []string, args []string) {
	mapping := expansion.MappingFuncFor(EnvVarsToMap(envs))

	if len(container.Command) != 0 {
		for _, cmd := range container.Command {
			command = append(command, expansion.Expand(cmd, mapping))
		}
	}

	if len(container.Args) != 0 {
		for _, arg := range container.Args {
			args = append(args, expansion.Expand(arg, mapping))
		}
	}

	return command, args
}

// Create an event recorder to record object's event except implicitly required container's, like infra container.
func FilterEventRecorder(recorder record.EventRecorder) record.EventRecorder {
	return &innerEventRecorder{
		recorder: recorder,
	}
}

type innerEventRecorder struct {
	recorder record.EventRecorder
}

func (irecorder *innerEventRecorder) shouldRecordEvent(object runtime.Object) (*clientv1.ObjectReference, bool) {
	if object == nil {
		return nil, false
	}
	if ref, ok := object.(*clientv1.ObjectReference); ok {
		if !strings.HasPrefix(ref.FieldPath, ImplicitContainerPrefix) {
			return ref, true
		}
	}
	// just in case we miss a spot, be sure that we still log something
	if ref, ok := object.(*v1.ObjectReference); ok {
		if !strings.HasPrefix(ref.FieldPath, ImplicitContainerPrefix) {
			return events.ToObjectReference(ref), true
		}
	}
	return nil, false
}

func (irecorder *innerEventRecorder) Event(object runtime.Object, eventtype, reason, message string) {
	if ref, ok := irecorder.shouldRecordEvent(object); ok {
		irecorder.recorder.Event(ref, eventtype, reason, message)
	}
}

func (irecorder *innerEventRecorder) Eventf(object runtime.Object, eventtype, reason, messageFmt string, args ...interface{}) {
	if ref, ok := irecorder.shouldRecordEvent(object); ok {
		irecorder.recorder.Eventf(ref, eventtype, reason, messageFmt, args...)
	}

}

func (irecorder *innerEventRecorder) PastEventf(object runtime.Object, timestamp metav1.Time, eventtype, reason, messageFmt string, args ...interface{}) {
	if ref, ok := irecorder.shouldRecordEvent(object); ok {
		irecorder.recorder.PastEventf(ref, timestamp, eventtype, reason, messageFmt, args...)
	}
}

// Assembly must not be nil.
func IsHostNetworkAssembly(assembly *v1.Assembly) bool {
	return false
}

// TODO(random-liu): Convert AssemblyStatus to running Assembly, should be deprecated soon
func ConvertAssemblyStatusToRunningAssembly(runtimeName string, assemblyStatus *AssemblyStatus) Assembly {
	runningAssembly := Assembly{
		ID:        assemblyStatus.ID,
		Name:      assemblyStatus.Name,
		Namespace: assemblyStatus.Namespace,
	}
	for _, containerStatus := range assemblyStatus.InstanceStatuses {
		if containerStatus.State != InstanceStateRunning {
			continue
		}
		container := &Container{
			ID:      containerStatus.ID,
			Name:    containerStatus.Name,
			Image:   containerStatus.Image,
			ImageID: containerStatus.ImageID,
			Hash:    containerStatus.Hash,
			State:   containerStatus.State,
		}
		runningAssembly.Containers = append(runningAssembly.Containers, container)
	}

	// Populate sandboxes in riocontainer.Assembly
	for _, sandbox := range assemblyStatus.SandboxStatuses {
		runningAssembly.Sandboxes = append(runningAssembly.Sandboxes, &Container{
			ID:    InstanceID{Type: runtimeName, ID: sandbox.Id},
			State: SandboxToInstanceState(sandbox.State),
		})
	}
	return runningAssembly
}

// SandboxToInstanceState converts runtimeapi.PodSandboxState to
// riocontainer.InstanceState.
// This is only needed because we need to return sandboxes as if they were
// riocontainer.Containers to avoid substantial changes to PLEG.
// TODO: Remove this once it becomes obsolete.
func SandboxToInstanceState(state runtimeapi.PodSandboxState) InstanceState {
	switch state {
	case runtimeapi.PodSandboxState_SANDBOX_READY:
		return InstanceStateRunning
	case runtimeapi.PodSandboxState_SANDBOX_NOTREADY:
		return InstanceStateExited
	}
	return InstanceStateUnknown
}

// FormatAssembly returns a string representing a assembly in a human readable format,
// with assembly UID as part of the string.
func FormatAssembly(assembly *Assembly) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the container name format.
	return fmt.Sprintf("%s_%s(%s)", assembly.Name, assembly.Namespace, assembly.ID)
}

type containerCommandRunnerWrapper struct {
	DirectStreamingRuntime
}

var _ ContainerCommandRunner = &containerCommandRunnerWrapper{}

func DirectStreamingRunner(runtime DirectStreamingRuntime) ContainerCommandRunner {
	return &containerCommandRunnerWrapper{runtime}
}

func (r *containerCommandRunnerWrapper) RunInContainer(id InstanceID, cmd []string, timeout time.Duration) ([]byte, error) {
	var buffer bytes.Buffer
	output := ioutils.WriteCloserWrapper(&buffer)
	err := r.ExecInContainer(id, cmd, nil, output, output, false, nil, timeout)
	// Even if err is non-nil, there still may be output (e.g. the exec wrote to stdout or stderr but
	// the command returned a nonzero exit code). Therefore, always return the output along with the
	// error.
	return buffer.Bytes(), err
}

// GetContainerSpec gets the container spec by containerName.
func GetContainerSpec(assembly *v1.Assembly, containerName string) *v1.Container {
	// for i, c := range assembly.Spec.Containers {
	// 	if containerName == c.Name {
	// 		return &assembly.Spec.Containers[i]
	// 	}
	// }
	// for i, c := range assembly.Spec.InitContainers {
	// 	if containerName == c.Name {
	// 		return &assembly.Spec.InitContainers[i]
	// 	}
	// }
	return &v1.Container{Name: containerName, Image: assembly.GetImageName()}
}

// HasPrivilegedContainer returns true if any of the containers in the assembly are privileged.
func HasPrivilegedContainer(assemblyfactory *v1.AssemblyFactory) bool {
	// for _, c := range assembly.Spec.Containers {
	// 	if c.SecurityContext != nil &&
	// 		c.SecurityContext.Privileged != nil &&
	// 		*c.SecurityContext.Privileged {
	// 		return true
	// 	}
	// }
	return false
}

// MakeCapabilities creates string slices from Capability slices
func MakeCapabilities(capAdd []v1.Capability, capDrop []v1.Capability) ([]string, []string) {
	var (
		addCaps  []string
		dropCaps []string
	)
	for _, cap := range capAdd {
		addCaps = append(addCaps, string(cap))
	}
	for _, cap := range capDrop {
		dropCaps = append(dropCaps, string(cap))
	}
	return addCaps, dropCaps
}

// MakePortMappings creates internal port mapping from api port mapping.
func MakePortMappings(container *v1.Container) (ports []PortMapping) {
	names := make(map[string]struct{})
	for _, p := range container.Ports {
		pm := PortMapping{
			HostPort:      int(p.HostPort),
			ContainerPort: int(p.ContainerPort),
			Protocol:      p.Protocol,
			HostIP:        p.HostIP,
		}

		// We need to create some default port name if it's not specified, since
		// this is necessary for rkt.
		// http://issue.k8s.io/7710
		if p.Name == "" {
			pm.Name = fmt.Sprintf("%s-%s:%d", container.Name, p.Protocol, p.ContainerPort)
		} else {
			pm.Name = fmt.Sprintf("%s-%s", container.Name, p.Name)
		}

		// Protect against exposing the same protocol-port more than once in a container.
		if _, ok := names[pm.Name]; ok {
			glog.Warningf("Port name conflicted, %q is defined more than once", pm.Name)
			continue
		}
		ports = append(ports, pm)
		names[pm.Name] = struct{}{}
	}
	return
}
