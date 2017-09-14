/*
Copyright 2016 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package virtualmachine

import (
	"errors"
  "fmt"
	// "os"
	"time"

  "github.com/golang/glog"
	cadvisorapi "github.com/google/cadvisor/info/v1"

	"k8s.io/api/core/v1"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	nodetypes "k8s.io/apimachinery/pkg/types"

	// utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/flowcontrol"
	// "gitlab.com/rioos/beedi/pkg/api"
	// "gitlab.com/rioos/beedi/pkg/api/v1/ref"
	// "gitlab.com/rioos/beedi/pkg/credentialprovider"
	// internalapi "gitlab.com/rioos/beedi/pkg/nodelet/container/apis/cri"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/container/apis/cri/v1alpha1/runtime"
	// virtruntime "gitlab.com/rioos/beedi/pkg/nodelet/container/container"
	// "gitlab.com/rioos/beedi/pkg/nodelet/events"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	 proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/cache"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	// utilversion "gitlab.com/rioos/beedi/pkg/util/version"
  "gitlab.com/rioos/beedi/pkg/nodelet/virtruntime"
	riolib "gitlab.com/rioos/beedi/pkg/nodelet/virtualmachine/libvirt"
	"math/rand"
)

const (
	// The api version of nodelet runtime api
	rioRuntimeAPIVersion = "0.1.0"
	// The root directory for assembly logs
	assemblyLogsRootDirectory = "/var/log/assemblys"
	// A minimal shutdown window for avoiding unnecessary SIGKILLs
	minimumGracePeriodInSeconds = 2

	// The expiration time of version cache.
	versionCacheTTL = 60 * time.Second
)

var (
	// ErrVersionNotSupported is returned when the api version of runtime interface is not supported
	ErrVersionNotSupported = errors.New("Runtime api version is not supported")
)

// A subset of the assembly.Manager interface extracted for garbage collection purposes.
type assemblyGetter interface {
	GetAssemblyByUID(nodetypes.UID) (*v1.Assembly, bool)
}

type rioVirtRuntimeManager struct {
	runtimeName         string
	recorder            record.EventRecorder
	// osInterface         virtruntime.OSInterface
	// containerRefManager *virtruntime.RefManager

	// machineInfo contains the machine information.
	machineInfo *cadvisorapi.MachineInfo

	// VirtualMachine GC manager
	// machineGC *machineGC


	// Runner of lifecycle events.
	// runner virtruntime.HandlerRunner

	// RuntimeHelper that wraps nodelet to generate runtime container options.
	// runtimeHelper virtruntime.RuntimeHelper

	// Health check results.
	livenessManager proberesults.Manager

	// // If true, enforce container cpu limits with CFS quota support
	// cpuCFSQuota bool
  //
	// // wrapped image puller.
	// imagePuller images.ImageManager
  //
	// gRPC service clients
	// runtimeService internalapi.RuntimeService
	 runtimeService riolib.LibvirtRuntimeService
	// imageService   internalapi.ImageManagerService

	// The version cache of runtime daemon.
	versionCache *cache.ObjectCache
}

type RioVirtRuntime interface {
	virtruntime.LibvirtRuntime
	// virtruntime.IndirectStreamingRuntime
}

// NewRioVirtRuntimeManager creates a new rioVirtRuntimeManager
func NewRioVirtRuntimeManager(
	recorder record.EventRecorder,
  assemblyGetter assemblyGetter,
	livenessManager proberesults.Manager,
	machineInfo *cadvisorapi.MachineInfo,

	// runtimeHelper virtruntime.RuntimeHelper,
	httpClient types.HttpGetter,
	// imageBackOff *flowcontrol.Backoff,
	// serializeImagePulls bool,
	// imagePullQPS float32,
	// imagePullBurst int,
	// cpuCFSQuota bool,
	 libvirtService riolib.LibvirtRuntimeService,
	// runtimeService internalapi.RuntimeService,
	// imageService internalapi.ImageManagerService,
) (RioVirtRuntime, error) {
	rioRuntimeManager := &rioVirtRuntimeManager{
		recorder:            recorder,
		// cpuCFSQuota:         cpuCFSQuota,
		livenessManager:     livenessManager,
		// containerRefManager: containerRefManager,
		machineInfo:         machineInfo,
		// osInterface:         osInterface,
		// runtimeHelper:       runtimeHelper,
	  runtimeService:      libvirtService,
		// imageService:        newInstrumentedImageManagerService(imageService),
		// keyring:             credentialprovider.NewDockerKeyring(),
	}

	// typedVersion, err := rioRuntimeManager.runtimeService.Version(kubeRuntimeAPIVersion)
	// if err != nil {
	// 	glog.Errorf("Get runtime version failed: %v", err)
	// 	return nil, err
	// }

	// // Only matching kubeRuntimeAPIVersion is supported now
	// // TODO: Runtime API machinery is under discussion at https://github.com/kubernetes/kubernetes/issues/28642
	// if typedVersion.Version != kubeRuntimeAPIVersion {
	// 	glog.Errorf("Runtime api version %s is not supported, only %s is supported now",
	// 		typedVersion.Version,
	// 		kubeRuntimeAPIVersion)
	// 	return nil, ErrVersionNotSupported
	// }
  //
	rioRuntimeManager.runtimeName = "virtRuntime"
	// glog.Infof("Container runtime %s initialized, version: %s, apiVersion: %s",
	// 	typedVersion.RuntimeName,
	// 	typedVersion.RuntimeVersion,
	// 	typedVersion.RuntimeApiVersion)
  //
	// // If the container logs directory does not exist, create it.
	// // TODO: create assemblyLogsRootDirectory at nodelet.go when nodelet is refactored to
	// // new runtime interface
	// if _, err := osInterface.Stat(assemblyLogsRootDirectory); os.IsNotExist(err) {
	// 	if err := osInterface.MkdirAll(assemblyLogsRootDirectory, 0755); err != nil {
	// 		glog.Errorf("Failed to create directory %q: %v", assemblyLogsRootDirectory, err)
	// 	}
	// }

	// rioRuntimeManager.imagePuller = images.NewImageManager(
	// 	virtruntime.FilterEventRecorder(recorder),
	// 	rioRuntimeManager,
	// 	imageBackOff,
	// 	serializeImagePulls,
	// 	imagePullQPS,
	// 	imagePullBurst)
	// rioRuntimeManager.runner = lifecycle.NewHandlerRunner(httpClient, rioRuntimeManager, rioRuntimeManager)
	// rioRuntimeManager.containerGC = NewContainerGC(runtimeService, assemblyGetter, rioRuntimeManager)

	// rioRuntimeManager.versionCache = cache.NewObjectCache(
	// 	func() (interface{}, error) {
	// 		return rioRuntimeManager.getTypedVersion()
	// 	},
	// 	versionCacheTTL,
	// )

	return rioRuntimeManager, nil
}

// Type returns the type of the container runtime.
func (m *rioVirtRuntimeManager) Type() string {
	return m.runtimeName
}

// func newRuntimeVersion(version string) (*utilversion.Version, error) {
// 	return utilversion.ParseSemantic(version)
// }
/*
func (m *rioVirtRuntimeManager) getTypedVersion() (*runtimeapi.VersionResponse, error) {
	typedVersion, err := m.runtimeService.Version(kubeRuntimeAPIVersion)
	if err != nil {
		glog.Errorf("Get remote runtime typed version failed: %v", err)
		return nil, err
	}
	return typedVersion, nil
}

// Version returns the version information of the container runtime.
func (m *rioVirtRuntimeManager) Version() (virtruntime.Version, error) {
	typedVersion, err := m.runtimeService.Version(kubeRuntimeAPIVersion)
	if err != nil {
		glog.Errorf("Get remote runtime version failed: %v", err)
		return nil, err
	}

	return newRuntimeVersion(typedVersion.RuntimeVersion)
}

// APIVersion returns the cached API version information of the container
// runtime. Implementation is expected to update this cache periodically.
// This may be different from the runtime engine's version.
func (m *rioVirtRuntimeManager) APIVersion() (virtruntime.Version, error) {
	versionObject, err := m.versionCache.Get(m.machineInfo.MachineID)
	if err != nil {
		return nil, err
	}
	typedVersion := versionObject.(*runtimeapi.VersionResponse)

	return newRuntimeVersion(typedVersion.RuntimeApiVersion)
}

// Status returns the status of the runtime. An error is returned if the Status
// function itself fails, nil otherwise.
func (m *rioVirtRuntimeManager) Status() (*virtruntime.RuntimeStatus, error) {
	status, err := m.runtimeService.Status()
	if err != nil {
		return nil, err
	}
	return toKubeRuntimeStatus(status), nil
}

// containerToKillInfo contains necessary information to kill a container.
type containerToKillInfo struct {
	// The spec of the container.
	container *v1.Container
	// The name of the container.
	name string
	// The message indicates why the container will be killed.
	message string
}

// assemblyContainerSpecChanges keeps information on changes that need to happen for a assembly.
type assemblyContainerSpecChanges struct {
	// Whether need to create a new sandbox.
	CreateSandbox bool
	// The id of existing sandbox. It is used for starting containers in ContainersToStart.
	SandboxID string
	// The attempt number of creating sandboxes for the assembly.
	Attempt uint32

	// ContainersToStart keeps a map of containers that need to be started, note that
	// the key is index of the container inside assembly.Spec.Containers, while
	// the value is a message indicates why the container needs to start.
	ContainersToStart map[int]string
	// ContainersToKeep keeps a map of containers that need to be kept as is, note that
	// the key is the container ID of the container, while
	// the value is index of the container inside assembly.Spec.Containers.
	ContainersToKeep map[virtruntime.ContainerID]int
	// ContainersToKill keeps a map of containers that need to be killed, note that
	// the key is the container ID of the container, while
	// the value contains necessary information to kill a container.
	ContainersToKill map[virtruntime.ContainerID]containerToKillInfo

	// InitFailed indicates whether init containers are failed.
	InitFailed bool
	// InitContainersToKeep keeps a map of init containers that need to be kept as
	// is, note that the key is the container ID of the container, while
	// the value is index of the container inside assembly.Spec.InitContainers.
	InitContainersToKeep map[virtruntime.ContainerID]int
}

// assemblySandboxChanged checks whether the spec of the assembly is changed and returns
// (changed, new attempt, original sandboxID if exist).
func (m *rioVirtRuntimeManager) assemblySandboxChanged(assembly *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus) (bool, uint32, string) {
	if len(assemblyStatus.SandboxStatuses) == 0 {
		glog.V(2).Infof("No sandbox for assembly %q can be found. Need to start a new one", format.Assembly(assembly))
		return true, 0, ""
	}

	readySandboxCount := 0
	for _, s := range assemblyStatus.SandboxStatuses {
		if s.State == runtimeapi.AssemblySandboxState_SANDBOX_READY {
			readySandboxCount++
		}
	}

	// Needs to create a new sandbox when readySandboxCount > 1 or the ready sandbox is not the latest one.
	sandboxStatus := assemblyStatus.SandboxStatuses[0]
	if readySandboxCount > 1 {
		glog.V(2).Infof("More than 1 sandboxes for assembly %q are ready. Need to reconcile them", format.Assembly(assembly))
		return true, sandboxStatus.Metadata.Attempt + 1, sandboxStatus.Id
	}
	if sandboxStatus.State != runtimeapi.AssemblySandboxState_SANDBOX_READY {
		glog.V(2).Infof("No ready sandbox for assembly %q can be found. Need to start a new one", format.Assembly(assembly))
		return true, sandboxStatus.Metadata.Attempt + 1, sandboxStatus.Id
	}

	// Needs to create a new sandbox when network namespace changed.
	if sandboxStatus.Linux != nil && sandboxStatus.Linux.Namespaces != nil && sandboxStatus.Linux.Namespaces.Options != nil &&
		sandboxStatus.Linux.Namespaces.Options.HostNetwork != virtruntime.IsHostNetworkAssembly(assembly) {
		glog.V(2).Infof("Sandbox for assembly %q has changed. Need to start a new one", format.Assembly(assembly))
		return true, sandboxStatus.Metadata.Attempt + 1, ""
	}

	return false, sandboxStatus.Metadata.Attempt, sandboxStatus.Id
}

// checkAndKeepInitContainers keeps all successfully completed init containers. If there
// are failing containers, only keep the first failing one.
func checkAndKeepInitContainers(assembly *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus, initContainersToKeep map[virtruntime.ContainerID]int) bool {
	initFailed := false

	for i, container := range assembly.Spec.InitContainers {
		containerStatus := assemblyStatus.FindContainerStatusByName(container.Name)
		if containerStatus == nil {
			continue
		}

		if containerStatus.State == virtruntime.ContainerStateRunning {
			initContainersToKeep[containerStatus.ID] = i
			continue
		}

		if containerStatus.State == virtruntime.ContainerStateExited {
			initContainersToKeep[containerStatus.ID] = i
		}

		if isContainerFailed(containerStatus) {
			initFailed = true
			break
		}
	}

	return initFailed
}

// computeAssemblyContainerChanges checks whether the assembly spec has changed and returns the changes if true.
func (m *rioVirtRuntimeManager) computeAssemblyContainerChanges(assembly *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus) assemblyContainerSpecChanges {
	glog.V(5).Infof("Syncing Assembly %q: %+v", format.Assembly(assembly), assembly)

	sandboxChanged, attempt, sandboxID := m.assemblySandboxChanged(assembly, assemblyStatus)
	changes := assemblyContainerSpecChanges{
		CreateSandbox:        sandboxChanged,
		SandboxID:            sandboxID,
		Attempt:              attempt,
		ContainersToStart:    make(map[int]string),
		ContainersToKeep:     make(map[virtruntime.ContainerID]int),
		InitContainersToKeep: make(map[virtruntime.ContainerID]int),
		ContainersToKill:     make(map[virtruntime.ContainerID]containerToKillInfo),
	}

	// check the status of init containers.
	initFailed := false
	// always reset the init containers if the sandbox is changed.
	if !sandboxChanged {
		// Keep all successfully completed containers. If there are failing containers,
		// only keep the first failing one.
		initFailed = checkAndKeepInitContainers(assembly, assemblyStatus, changes.InitContainersToKeep)
	}
	changes.InitFailed = initFailed

	// check the status of containers.
	for index, container := range assembly.Spec.Containers {
		containerStatus := assemblyStatus.FindContainerStatusByName(container.Name)
		if containerStatus == nil || containerStatus.State != virtruntime.ContainerStateRunning {
			if virtruntime.ShouldContainerBeRestarted(&container, assembly, assemblyStatus) {
				message := fmt.Sprintf("Container %+v is dead, but RestartPolicy says that we should restart it.", container)
				glog.Info(message)
				changes.ContainersToStart[index] = message
			}
			continue
		}
		if sandboxChanged {
			if assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
				message := fmt.Sprintf("Container %+v's assembly sandbox is dead, the container will be recreated.", container)
				glog.Info(message)
				changes.ContainersToStart[index] = message
			}
			continue
		}

		if initFailed {
			// Initialization failed and Container exists.
			// If we have an initialization failure everything will be killed anyway.
			// If RestartPolicy is Always or OnFailure we restart containers that were running before.
			if assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
				message := fmt.Sprintf("Failed to initialize assembly. %q will be restarted.", container.Name)
				glog.V(1).Info(message)
				changes.ContainersToStart[index] = message
			}
			continue
		}

		expectedHash := virtruntime.HashContainer(&container)
		containerChanged := containerStatus.Hash != expectedHash
		if containerChanged {
			message := fmt.Sprintf("Assembly %q container %q hash changed (%d vs %d), it will be killed and re-created.",
				assembly.Name, container.Name, containerStatus.Hash, expectedHash)
			glog.Info(message)
			changes.ContainersToStart[index] = message
			continue
		}

		liveness, found := m.livenessManager.Get(containerStatus.ID)
		if !found || liveness == proberesults.Success {
			changes.ContainersToKeep[containerStatus.ID] = index
			continue
		}
		if assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
			message := fmt.Sprintf("assembly %q container %q is unhealthy, it will be killed and re-created.", format.Assembly(assembly), container.Name)
			glog.Info(message)
			changes.ContainersToStart[index] = message
		}
	}

	// Don't keep init containers if they are the only containers to keep.
	if !sandboxChanged && len(changes.ContainersToStart) == 0 && len(changes.ContainersToKeep) == 0 {
		changes.InitContainersToKeep = make(map[virtruntime.ContainerID]int)
	}

	// compute containers to be killed
	runningContainerStatuses := assemblyStatus.GetRunningContainerStatuses()
	for _, containerStatus := range runningContainerStatuses {
		_, keep := changes.ContainersToKeep[containerStatus.ID]
		_, keepInit := changes.InitContainersToKeep[containerStatus.ID]
		if !keep && !keepInit {
			var assemblyContainer *v1.Container
			var killMessage string
			for i, c := range assembly.Spec.Containers {
				if c.Name == containerStatus.Name {
					assemblyContainer = &assembly.Spec.Containers[i]
					killMessage = changes.ContainersToStart[i]
					break
				}
			}

			changes.ContainersToKill[containerStatus.ID] = containerToKillInfo{
				name:      containerStatus.Name,
				container: assemblyContainer,
				message:   killMessage,
			}
		}
	}

	return changes
}

// If a container is still in backoff, the function will return a brief backoff error and
// a detailed error message.
func (m *rioVirtRuntimeManager) doBackOff(assembly *v1.Assembly, container *v1.Container, assemblyStatus *virtruntime.AssemblyStatus, backOff *flowcontrol.Backoff) (bool, string, error) {
	var cStatus *virtruntime.ContainerStatus
	for _, c := range assemblyStatus.ContainerStatuses {
		if c.Name == container.Name && c.State == virtruntime.ContainerStateExited {
			cStatus = c
			break
		}
	}

	if cStatus == nil {
		return false, "", nil
	}

	glog.Infof("checking backoff for container %q in assembly %q", container.Name, format.Assembly(assembly))
	// Use the finished time of the latest exited container as the start point to calculate whether to do back-off.
	ts := cStatus.FinishedAt
	// backOff requires a unique key to identify the container.
	key := getStableKey(assembly, container)
	if backOff.IsInBackOffSince(key, ts) {
		if ref, err := virtruntime.GenerateContainerRef(assembly, container); err == nil {
			m.recorder.Eventf(ref, v1.EventTypeWarning, events.BackOffStartContainer, "Back-off restarting failed container")
		}
		err := fmt.Errorf("Back-off %s restarting failed container=%s assembly=%s", backOff.Get(key), container.Name, format.Assembly(assembly))
		glog.Infof("%s", err.Error())
		return true, err.Error(), virtruntime.ErrCrashLoopBackOff
	}

	backOff.Next(key, ts)
	return false, "", nil
}


// isHostNetwork checks whether the assembly is running in host-network mode.
func (m *rioVirtRuntimeManager) isHostNetwork(assemblySandBoxID string, assembly *v1.Assembly) (bool, error) {
	if assembly != nil {
		return virtruntime.IsHostNetworkAssembly(assembly), nil
	}

	assemblyStatus, err := m.runtimeService.AssemblySandboxStatus(assemblySandBoxID)
	if err != nil {
		return false, err
	}

	if nsOpts := assemblyStatus.GetLinux().GetNamespaces().GetOptions(); nsOpts != nil {
		return nsOpts.HostNetwork, nil
	}

	return false, nil
}

// GetAssemblyStatus retrieves the status of the assembly, including the
// information of all containers in the assembly that are visible in Runtime.
func (m *rioVirtRuntimeManager) GetAssemblyStatus(uid nodetypes.UID, name, namespace string) (*virtruntime.AssemblyStatus, error) {
	// Now we retain restart count of container as a container label. Each time a container
	// restarts, assembly will read the restart count from the registered dead container, increment
	// it to get the new restart count, and then add a label with the new restart count on
	// the newly started container.
	// However, there are some limitations of this method:
	//	1. When all dead containers were garbage collected, the container status could
	//	not get the historical value and would be *inaccurate*. Fortunately, the chance
	//	is really slim.
	//	2. When working with old version containers which have no restart count label,
	//	we can only assume their restart count is 0.
	// Anyhow, we only promised "best-effort" restart count reporting, we can just ignore
	// these limitations now.
	// TODO: move this comment to SyncAssembly.
	assemblySandboxIDs, err := m.getSandboxIDByAssemblyUID(uid, nil)
	if err != nil {
		return nil, err
	}

	assemblyFullName := format.Assembly(&v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			UID:       uid,
		},
	})
	glog.V(4).Infof("getSandboxIDByAssemblyUID got sandbox IDs %q for assembly %q", assemblySandboxIDs, assemblyFullName)

	sandboxStatuses := make([]*runtimeapi.AssemblySandboxStatus, len(assemblySandboxIDs))
	assemblyIP := ""
	for idx, assemblySandboxID := range assemblySandboxIDs {
		assemblySandboxStatus, err := m.runtimeService.AssemblySandboxStatus(assemblySandboxID)
		if err != nil {
			glog.Errorf("AssemblySandboxStatus of sandbox %q for assembly %q error: %v", assemblySandboxID, assemblyFullName, err)
			return nil, err
		}
		sandboxStatuses[idx] = assemblySandboxStatus

		// Only get assembly IP from latest sandbox
		if idx == 0 && assemblySandboxStatus.State == runtimeapi.AssemblySandboxState_SANDBOX_READY {
			assemblyIP = m.determineAssemblySandboxIP(namespace, name, assemblySandboxStatus)
		}
	}

	// Get statuses of all containers visible in the assembly.
	containerStatuses, err := m.getAssemblyContainerStatuses(uid, name, namespace)
	if err != nil {
		glog.Errorf("getAssemblyContainerStatuses for assembly %q failed: %v", assemblyFullName, err)
		return nil, err
	}

	return &virtruntime.AssemblyStatus{
		ID:                uid,
		Name:              name,
		Namespace:         namespace,
		IP:                assemblyIP,
		SandboxStatuses:   sandboxStatuses,
		ContainerStatuses: containerStatuses,
	}, nil
}

// // Returns the filesystem path of the assembly's network namespace.
// //
// // For CRI, container network is handled by the runtime completely and this
// // function should never be called.
// func (m *rioVirtRuntimeManager) GetNetNS(_ virtruntime.ContainerID) (string, error) {
// 	return "", fmt.Errorf("not supported")
// }

// // GarbageCollect removes dead containers using the specified container gc policy.
// func (m *rioVirtRuntimeManager) GarbageCollect(gcPolicy virtruntime.ContainerGCPolicy, allSourcesReady bool, evictNonDeletedAssemblys bool) error {
// 	return m.containerGC.GarbageCollect(gcPolicy, allSourcesReady, evictNonDeletedAssemblys)
// }



// UpdateAssemblyCIDR is just a passthrough method to update the runtimeConfig of the shim
// with the assemblyCIDR supplied by the nodelet.
func (m *rioVirtRuntimeManager) UpdateAssemblyCIDR(assemblyCIDR string) error {
	// TODO(#35531): do we really want to write a method on this manager for each
	// field of the config?
	glog.Infof("updating runtime config through cri with assemblycidr %v", assemblyCIDR)
	return m.runtimeService.UpdateRuntimeConfig(
		&runtimeapi.RuntimeConfig{
			NetworkConfig: &runtimeapi.NetworkConfig{
				AssemblyCidr: assemblyCIDR,
			},
		})
}
// */

// GetAssemblys returns a list of containers grouped by assemblys. The boolean parameter
// specifies whether the runtime returns all containers including those already
// exited and dead containers (used for garbage collection).
func (m *rioVirtRuntimeManager) GetAssemblys(all bool) ([]*virtruntime.Assembly, error) {
	assemblys := make(map[nodetypes.UID]*virtruntime.Assembly)
	// sandboxes, err := m.getNodeletSandboxes(all)
	// if err != nil {
	// 	return nil, err
	// }
	// for i := range sandboxes {
	// 	s := sandboxes[i]
	// 	if s.Metadata == nil {
	// 		glog.V(4).Infof("Sandbox does not have metadata: %+v", s)
	// 		continue
	// 	}
	// 	assemblyUID := nodetypes.UID(s.Metadata.Uid)
	// 	if _, ok := assemblys[assemblyUID]; !ok {
	// 		assemblys[assemblyUID] = &virtruntime.Assembly{
	// 			ID:        assemblyUID,
	// 			Name:      s.Metadata.Name,
	// 			Namespace: s.Metadata.Namespace,
	// 		}
	// 	}
	// 	p := assemblys[assemblyUID]
	// 	converted, err := m.sandboxToKubeContainer(s)
	// 	if err != nil {
	// 		glog.V(4).Infof("Convert %q sandbox %v of assembly %q failed: %v", m.runtimeName, s, assemblyUID, err)
	// 		continue
	// 	}
	// 	p.Sandboxes = append(p.Sandboxes, converted)
	// }
  //
	// containers, err := m.getNodeletContainers(all)
	// if err != nil {
	// 	return nil, err
	// }
	// for i := range containers {
	// 	c := containers[i]
	// 	if c.Metadata == nil {
	// 		glog.V(4).Infof("Container does not have metadata: %+v", c)
	// 		continue
	// 	}
  //
	// 	labelledInfo := getContainerInfoFromLabels(c.Labels)
	// 	assembly, found := assemblys[labelledInfo.AssemblyUID]
	// 	if !found {
	// 		assembly = &virtruntime.Assembly{
	// 			ID:        labelledInfo.AssemblyUID,
	// 			Name:      labelledInfo.AssemblyName,
	// 			Namespace: labelledInfo.AssemblyNamespace,
	// 		}
	// 		assemblys[labelledInfo.AssemblyUID] = assembly
	// 	}
  //
	// 	converted, err := m.toKubeContainer(c)
	// 	if err != nil {
	// 		glog.V(4).Infof("Convert %s container %v of assembly %q failed: %v", m.runtimeName, c, labelledInfo.AssemblyUID, err)
	// 		continue
	// 	}
  //
	// 	assembly.Containers = append(assembly.Containers, converted)
	// }

	// Convert map to list.
	var result []*virtruntime.Assembly
	for _, assembly := range assemblys {
		result = append(result, assembly)
	}

	return result, nil
}


// SyncAssembly syncs the running assembly into the desired assembly by executing following steps:
//
//  1. Compute sandbox and container changes.
//  2. Kill assembly sandbox if necessary.
//  3. Kill any containers that should not be running.
//  4. Create sandbox if necessary.
//  5. Create init containers.
//  6. Create normal containers.
func (m *rioVirtRuntimeManager) SyncAssembly(assembly *v1.Assembly, _ v1.AssemblyStatus, assemblyStatus *virtruntime.AssemblyStatus, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result virtruntime.AssemblySyncResult) {
	randCount := rand.Intn(100)
	fmt.Println("i am going to create asssembly virtualmachine:",assembly.Name)
	// // Step 1: Compute sandbox and container changes.
	// assemblyContainerChanges := m.computeAssemblyContainerChanges(assembly, assemblyStatus)
	// glog.V(3).Infof("computeAssemblyContainerChanges got %+v for assembly %q", assemblyContainerChanges, format.Assembly(assembly))
	// if assemblyContainerChanges.CreateSandbox {
	// 	ref, err := ref.GetReference(api.Scheme, assembly)
	// 	if err != nil {
	// 		glog.Errorf("Couldn't make a ref to assembly %q: '%v'", format.Assembly(assembly), err)
	// 	}
	// 	if assemblyContainerChanges.SandboxID != "" {
	// 		m.recorder.Eventf(ref, v1.EventTypeNormal, "SandboxChanged", "Assembly sandbox changed, it will be killed and re-created.")
	// 	} else {
	// 		glog.V(4).Infof("SyncAssembly received new assembly %q, will create a new sandbox for it", format.Assembly(assembly))
	// 	}
	// }
  //
	// // Step 2: Kill the assembly if the sandbox has changed.
	// if assemblyContainerChanges.CreateSandbox || (len(assemblyContainerChanges.ContainersToKeep) == 0 && len(assemblyContainerChanges.ContainersToStart) == 0) {
	// 	if len(assemblyContainerChanges.ContainersToKeep) == 0 && len(assemblyContainerChanges.ContainersToStart) == 0 {
	// 		glog.V(4).Infof("Stopping AssemblySandbox for %q because all other containers are dead.", format.Assembly(assembly))
	// 	} else {
	// 		glog.V(4).Infof("Stopping AssemblySandbox for %q, will start new one", format.Assembly(assembly))
	// 	}
  //
	// 	killResult := m.killAssemblyWithSyncResult(assembly, virtruntime.ConvertAssemblyStatusToRunningAssembly(m.runtimeName, assemblyStatus), nil)
	// 	result.AddAssemblySyncResult(killResult)
	// 	if killResult.Error() != nil {
	// 		glog.Errorf("killAssemblyWithSyncResult failed: %v", killResult.Error())
	// 		return
	// 	}
	// } else {
	// 	// Step 3: kill any running containers in this assembly which are not to keep.
	// 	for containerID, containerInfo := range assemblyContainerChanges.ContainersToKill {
	// 		glog.V(3).Infof("Killing unwanted container %q(id=%q) for assembly %q", containerInfo.name, containerID, format.Assembly(assembly))
	// 		killContainerResult := virtruntime.NewSyncResult(virtruntime.KillContainer, containerInfo.name)
	// 		result.AddSyncResult(killContainerResult)
	// 		if err := m.killContainer(assembly, containerID, containerInfo.name, containerInfo.message, nil); err != nil {
	// 			killContainerResult.Fail(virtruntime.ErrKillContainer, err.Error())
	// 			glog.Errorf("killContainer %q(id=%q) for assembly %q failed: %v", containerInfo.name, containerID, format.Assembly(assembly), err)
	// 			return
	// 		}
	// 	}
	// }
  //
	// // Keep terminated init containers fairly aggressively controlled
	// m.pruneInitContainersBeforeStart(assembly, assemblyStatus, assemblyContainerChanges.InitContainersToKeep)
  //
	// // We pass the value of the assemblyIP down to generateAssemblySandboxConfig and
	// // generateContainerConfig, which in turn passes it to various other
	// // functions, in order to facilitate functionality that requires this
	// // value (hosts file and downward API) and avoid races determining
	// // the assembly IP in cases where a container requires restart but the
	// // assemblyIP isn't in the status manager yet.
	// //
	// // We default to the IP in the passed-in assembly status, and overwrite it if the
	// // sandbox needs to be (re)started.
	// assemblyIP := ""
	// if assemblyStatus != nil {
	// 	assemblyIP = assemblyStatus.IP
	// }
  //
	// // Step 4: Create a sandbox for the assembly if necessary.
	// assemblySandboxID := assemblyContainerChanges.SandboxID
	// if assemblyContainerChanges.CreateSandbox && len(assemblyContainerChanges.ContainersToStart) > 0 {
	// 	var msg string
	// 	var err error
	//
	// 	glog.V(4).Infof("Creating sandbox for assembly %q", format.Assembly(assembly))
	// 	createSandboxResult := virtruntime.NewSyncResult(virtruntime.CreateAssemblySandbox, format.Assembly(assembly))
	// 	result.AddSyncResult(createSandboxResult)
	// 	assemblySandboxID, msg, err = m.createAssemblySandbox(assembly, assemblyContainerChanges.Attempt)
	// 	if err != nil {
	// 		createSandboxResult.Fail(virtruntime.ErrCreateAssemblySandbox, msg)
	// 		glog.Errorf("createAssemblySandbox for assembly %q failed: %v", format.Assembly(assembly), err)
	// 		return
	// 	}
	// 	glog.V(4).Infof("Created AssemblySandbox %q for assembly %q", assemblySandboxID, format.Assembly(assembly))
	//
	// 	assemblySandboxStatus, err := m.runtimeService.AssemblySandboxStatus(assemblySandboxID)
	// 	if err != nil {
	// 		glog.Errorf("Failed to get assembly sandbox status: %v; Skipping assembly %q", err, format.Assembly(assembly))
	// 		result.Fail(err)
	// 		return
	// 	}
	//
	// 	// If we ever allow updating a assembly from non-host-network to
	// 	// host-network, we may use a stale IP.
	// 	if !virtruntime.IsHostNetworkAssembly(assembly) {
	// 		// Overwrite the assemblyIP passed in the assembly status, since we just started the assembly sandbox.
	// 		assemblyIP = m.determineAssemblySandboxIP(assembly.Namespace, assembly.Name, assemblySandboxStatus)
	// 		glog.V(4).Infof("Determined the ip %q for assembly %q after sandbox changed", assemblyIP, format.Assembly(assembly))
	// 	}
	// }
	//
	// // Get assemblySandboxConfig for containers to start.
	// configAssemblySandboxResult := virtruntime.NewSyncResult(virtruntime.ConfigAssemblySandbox, assemblySandboxID)
	// result.AddSyncResult(configAssemblySandboxResult)
	// assemblySandboxConfig, err := m.generateAssemblySandboxConfig(assembly, assemblyContainerChanges.Attempt)
	// if err != nil {
	// 	message := fmt.Sprintf("GenerateAssemblySandboxConfig for assembly %q failed: %v", format.Assembly(assembly), err)
	// 	glog.Error(message)
	// 	configAssemblySandboxResult.Fail(virtruntime.ErrConfigAssemblySandbox, message)
	// 	return
	// }
	//
	// // // Step 5: start init containers.
	// status, next, done := findNextInitContainerToRun(assembly, assemblyStatus)
	// if status != nil && status.ExitCode != 0 {
	// 	// container initialization has failed, flag the assembly as failed
	// 	initContainerResult := virtruntime.NewSyncResult(virtruntime.InitContainer, status.Name)
	// 	initContainerResult.Fail(virtruntime.ErrRunInitContainer, fmt.Sprintf("init container %q exited with %d", status.Name, status.ExitCode))
	// 	result.AddSyncResult(initContainerResult)
	// 	if assembly.Spec.RestartPolicy == v1.RestartPolicyNever {
	// 		utilruntime.HandleError(fmt.Errorf("error running assembly %q init container %q, restart=Never: %#v", format.Assembly(assembly), status.Name, status))
	// 		return
	// 	}
	// 	utilruntime.HandleError(fmt.Errorf("Error running assembly %q init container %q, restarting: %#v", format.Assembly(assembly), status.Name, status))
	// }
	// if next != nil {
	// 	if len(assemblyContainerChanges.ContainersToStart) == 0 {
	// 		glog.V(4).Infof("No containers to start, stopping at init container %+v in assembly %v", next.Name, format.Assembly(assembly))
	// 		return
	// 	}
	//
	// 	// If we need to start the next container, do so now then exit
	// 	container := next
	// 	startContainerResult := virtruntime.NewSyncResult(virtruntime.StartContainer, container.Name)
	// 	result.AddSyncResult(startContainerResult)
	//
	// 	isInBackOff, msg, err := m.doBackOff(assembly, container, assemblyStatus, backOff)
	// 	if isInBackOff {
	// 		startContainerResult.Fail(err, msg)
	// 		glog.V(4).Infof("Backing Off restarting init container %+v in assembly %v", container, format.Assembly(assembly))
	// 		return
	// 	}
	//
	// 	glog.V(4).Infof("Creating init container %+v in assembly %v", container, format.Assembly(assembly))
	// 	if msg, err := m.startContainer(assemblySandboxID, assemblySandboxConfig, container, assembly, assemblyStatus, pullSecrets, assemblyIP); err != nil {
	// 		startContainerResult.Fail(err, msg)
	// 		utilruntime.HandleError(fmt.Errorf("init container start failed: %v: %s", err, msg))
	// 		return
	// 	}
	//
	// 	// Successfully started the container; clear the entry in the failure
	// 	glog.V(4).Infof("Completed init container %q for assembly %q", container.Name, format.Assembly(assembly))
	// 	return
	// }
	// if !done {
	// 	// init container still running
	// 	glog.V(4).Infof("An init container is still running in assembly %v", format.Assembly(assembly))
	// 	return
	// }
	// if assemblyContainerChanges.InitFailed {
	// 	glog.V(4).Infof("Not all init containers have succeeded for assembly %v", format.Assembly(assembly))
	// 	return
	// }

	// // Step 6: start containers in assemblyContainerChanges.ContainersToStart.
	// for idx := range assemblyContainerChanges.ContainersToStart {
	// 	container := &assembly.Spec.Containers[idx]
	// 	startContainerResult := virtruntime.NewSyncResult(virtruntime.StartContainer, container.Name)
	// 	result.AddSyncResult(startContainerResult)
  //
	// 	isInBackOff, msg, err := m.doBackOff(assembly, container, assemblyStatus, backOff)
	// 	if isInBackOff {
	// 		startContainerResult.Fail(err, msg)
	// 		glog.V(4).Infof("Backing Off restarting container %+v in assembly %v", container, format.Assembly(assembly))
	// 		continue
	// 	}
  //
	// 	glog.V(4).Infof("Creating container %+v in assembly %v", container, format.Assembly(assembly))
	// 	if msg, err := m.startContainer(assemblySandboxID, assemblySandboxConfig, container, assembly, assemblyStatus, pullSecrets, assemblyIP); err != nil {
	// 		startContainerResult.Fail(err, msg)
	// 		utilruntime.HandleError(fmt.Errorf("container start failed: %v: %s", err, msg))
	// 		continue
	// 	}
	// }

 glog.V(4).Infof("Creating machine in assembly %v", assembly.Name)
	if assembly.Status.Phase == v1.AssemblySucceeded {
		domainName, err := m.runtimeService.CreateMachine(assembly, randCount)
		if err != nil {
			glog.V(4).Infof("Creating machine %v in assembly failed (%v) ",  domainName, err)
			return
		}
	}
	return
}



// KillAssembly kills all the containers of a assembly. Assembly may be nil, running assembly must not be.
// gracePeriodOverride if specified allows the caller to override the assembly default grace period.
// only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
// it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
func (m *rioVirtRuntimeManager) KillAssembly(assembly *v1.Assembly, runningAssembly virtruntime.Assembly, gracePeriodOverride *int64) error {
	err := m.killAssemblyWithSyncResult(assembly, runningAssembly, gracePeriodOverride)
	return err.Error()
}

// killAssemblyWithSyncResult kills a runningAssembly and returns SyncResult.
// Note: The assembly passed in could be *nil* when nodelet restarted.
func (m *rioVirtRuntimeManager) killAssemblyWithSyncResult(assembly *v1.Assembly, runningAssembly virtruntime.Assembly, gracePeriodOverride *int64) (result virtruntime.AssemblySyncResult) {
	// killContainerResults := m.killContainersWithSyncResult(assembly, runningAssembly, gracePeriodOverride)
	// for _, containerResult := range killContainerResults {
	// 	result.AddSyncResult(containerResult)
	// }
  //
	// // stop sandbox, the sandbox will be removed in GarbageCollect
	// killSandboxResult := virtruntime.NewSyncResult(virtruntime.KillAssemblySandbox, runningAssembly.ID)
	// result.AddSyncResult(killSandboxResult)
	// // Stop all sandboxes belongs to same assembly
	// for _, assemblySandbox := range runningAssembly.Sandboxes {
	// 	if err := m.runtimeService.StopAssemblySandbox(assemblySandbox.ID.ID); err != nil {
	// 		killSandboxResult.Fail(virtruntime.ErrKillAssemblySandbox, err.Error())
	// 		glog.Errorf("Failed to stop sandbox %q", assemblySandbox.ID)
	// 	}
	// }

	return
}


func (m *rioVirtRuntimeManager) GetAssemblyStatus(uid nodetypes.UID, name, namespace string) (*virtruntime.AssemblyStatus, error) {
	// // Now we retain restart count of container as a container label. Each time a container
	// // restarts, assembly will read the restart count from the registered dead container, increment
	// // it to get the new restart count, and then add a label with the new restart count on
	// // the newly started container.
	// // However, there are some limitations of this method:
	// //	1. When all dead containers were garbage collected, the container status could
	// //	not get the historical value and would be *inaccurate*. Fortunately, the chance
	// //	is really slim.
	// //	2. When working with old version containers which have no restart count label,
	// //	we can only assume their restart count is 0.
	// // Anyhow, we only promised "best-effort" restart count reporting, we can just ignore
	// // these limitations now.
	// // TODO: move this comment to SyncAssembly.
	// assemblySandboxIDs, err := m.getSandboxIDByAssemblyUID(uid, nil)
	// if err != nil {
	// 	return nil, err
	// }
  //
	// assemblyFullName := format.Assembly(&v1.Assembly{
	// 	ObjectMeta: metav1.ObjectMeta{
	// 		Name:      name,
	// 		Namespace: namespace,
	// 		UID:       uid,
	// 	},
	// })
	// glog.V(4).Infof("getSandboxIDByAssemblyUID got sandbox IDs %q for assembly %q", assemblySandboxIDs, assemblyFullName)
  //
	// sandboxStatuses := make([]*runtimeapi.AssemblySandboxStatus, len(assemblySandboxIDs))
	// assemblyIP := ""
	// for idx, assemblySandboxID := range assemblySandboxIDs {
	// 	assemblySandboxStatus, err := m.runtimeService.AssemblySandboxStatus(assemblySandboxID)
	// 	if err != nil {
	// 		glog.Errorf("AssemblySandboxStatus of sandbox %q for assembly %q error: %v", assemblySandboxID, assemblyFullName, err)
	// 		return nil, err
	// 	}
	// 	sandboxStatuses[idx] = assemblySandboxStatus
  //
	// 	// Only get assembly IP from latest sandbox
	// 	if idx == 0 && assemblySandboxStatus.State == runtimeapi.AssemblySandboxState_SANDBOX_READY {
	// 		assemblyIP = m.determineAssemblySandboxIP(namespace, name, assemblySandboxStatus)
	// 	}
	// }
  //
	// // Get statuses of all containers visible in the assembly.
	// containerStatuses, err := m.getAssemblyContainerStatuses(uid, name, namespace)
	// if err != nil {
	// 	glog.Errorf("getAssemblyContainerStatuses for assembly %q failed: %v", assemblyFullName, err)
	// 	return nil, err
	// }

	return &virtruntime.AssemblyStatus{
		// ID:                uid,
		// Name:              name,
		// Namespace:         namespace,
		// IP:                assemblyIP,
	}, nil
}



// GetAssemblyContainerID gets assembly sandbox ID
func (m *rioVirtRuntimeManager) GetAssemblyInstanceID(assembly *virtruntime.Assembly) (virtruntime.InstanceID, error) {
  ins := virtruntime.InstanceID{}
	// formattedAssembly := virtruntime.FormatAssembly(assembly)
	// if len(assembly.Sandboxes) == 0 {
	// 	glog.Errorf("No sandboxes are found for assembly %q", formattedAssembly)
	// 	return virtruntime.ContainerID{}, fmt.Errorf("sandboxes for assembly %q not found", formattedAssembly)
	// }

	// return sandboxID of the first sandbox since it is the latest one
	return ins, nil
}
