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

package rioruntime

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang/glog"
	cadvisorapi "github.com/google/cadvisor/info/v1"

	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	riotypes "k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/flowcontrol"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/api/v1/ref"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	internalapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/cache"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	utilversion "gitlab.com/rioos/beedi/pkg/util/version"
)

const (
	// The api version of nodelet runtime api
	rioRuntimeAPIVersion = "0.1.0"
	// The root directory for pod logs
	podLogsRootDirectory = "/var/log/pods"
	// A minimal shutdown window for avoiding unnecessary SIGKILLs
	minimumGracePeriodInSeconds = 2

	// The expiration time of version cache.
	versionCacheTTL = 60 * time.Second
)

var (
	// ErrVersionNotSupported is returned when the api version of runtime interface is not supported
	ErrVersionNotSupported = errors.New("Runtime api version is not supported")
)

// A subset of the pod.Manager interface extracted for garbage collection purposes.
type podGetter interface {
	GetPodByUID(riotypes.UID) (*v1.Pod, bool)
}

type rioGenericRuntimeManager struct {
	runtimeName         string
	recorder            record.EventRecorder
	osInterface         riocontainer.OSInterface
	containerRefManager *riocontainer.RefManager

	// machineInfo contains the machine information.
	machineInfo *cadvisorapi.MachineInfo

	// Container GC manager
	containerGC *containerGC

	// Keyring for pulling images
	keyring credentialprovider.DockerKeyring

	// Runner of lifecycle events.
	runner riocontainer.HandlerRunner

	// RuntimeHelper that wraps nodelet to generate runtime container options.
	runtimeHelper riocontainer.RuntimeHelper

	// Health check results.
	livenessManager proberesults.Manager

	// If true, enforce container cpu limits with CFS quota support
	cpuCFSQuota bool

	// wrapped image puller.
	imagePuller images.ImageManager

	// gRPC service clients
	runtimeService internalapi.RuntimeService
	imageService   internalapi.ImageManagerService

	// The version cache of runtime daemon.
	versionCache *cache.ObjectCache
}

type RioGenericRuntime interface {
	riocontainer.Runtime
	riocontainer.IndirectStreamingRuntime
	riocontainer.ContainerCommandRunner
}

// NewRioGenericRuntimeManager creates a new rioGenericRuntimeManager
func NewRioGenericRuntimeManager(
	recorder record.EventRecorder,
	livenessManager proberesults.Manager,
	containerRefManager *riocontainer.RefManager,
	machineInfo *cadvisorapi.MachineInfo,
	podGetter podGetter,
	osInterface riocontainer.OSInterface,
	runtimeHelper riocontainer.RuntimeHelper,
	httpClient types.HttpGetter,
	imageBackOff *flowcontrol.Backoff,
	serializeImagePulls bool,
	imagePullQPS float32,
	imagePullBurst int,
	cpuCFSQuota bool,
	runtimeService internalapi.RuntimeService,
	imageService internalapi.ImageManagerService,
) (RioGenericRuntime, error) {
	rioRuntimeManager := &rioGenericRuntimeManager{
		recorder:            recorder,
		cpuCFSQuota:         cpuCFSQuota,
		livenessManager:     livenessManager,
		containerRefManager: containerRefManager,
		machineInfo:         machineInfo,
		osInterface:         osInterface,
		runtimeHelper:       runtimeHelper,
		runtimeService:      newInstrumentedRuntimeService(runtimeService),
		imageService:        newInstrumentedImageManagerService(imageService),
		keyring:             credentialprovider.NewDockerKeyring(),
	}

	typedVersion, err := rioRuntimeManager.runtimeService.Version(rioRuntimeAPIVersion)
	if err != nil {
		glog.Errorf("Get runtime version failed: %v", err)
		return nil, err
	}

	// Only matching rioRuntimeAPIVersion is supported now
	// TODO: Runtime API machinery is under discussion at https://github.com/rioos/rioos/issues/28642
	if typedVersion.Version != rioRuntimeAPIVersion {
		glog.Errorf("Runtime api version %s is not supported, only %s is supported now",
			typedVersion.Version,
			rioRuntimeAPIVersion)
		return nil, ErrVersionNotSupported
	}

	rioRuntimeManager.runtimeName = typedVersion.RuntimeName
	glog.Infof("Container runtime %s initialized, version: %s, api_version: %s",
		typedVersion.RuntimeName,
		typedVersion.RuntimeVersion,
		typedVersion.RuntimeApiVersion)

	// If the container logs directory does not exist, create it.
	// TODO: create podLogsRootDirectory at nodelet.go when nodelet is refactored to
	// new runtime interface
	if _, err := osInterface.Stat(podLogsRootDirectory); os.IsNotExist(err) {
		if err := osInterface.MkdirAll(podLogsRootDirectory, 0755); err != nil {
			glog.Errorf("Failed to create directory %q: %v", podLogsRootDirectory, err)
		}
	}

	rioRuntimeManager.imagePuller = images.NewImageManager(
		riocontainer.FilterEventRecorder(recorder),
		rioRuntimeManager,
		imageBackOff,
		serializeImagePulls,
		imagePullQPS,
		imagePullBurst)
	rioRuntimeManager.runner = lifecycle.NewHandlerRunner(httpClient, rioRuntimeManager, rioRuntimeManager)
	rioRuntimeManager.containerGC = NewContainerGC(runtimeService, podGetter, rioRuntimeManager)

	rioRuntimeManager.versionCache = cache.NewObjectCache(
		func() (interface{}, error) {
			return rioRuntimeManager.getTypedVersion()
		},
		versionCacheTTL,
	)

	return rioRuntimeManager, nil
}

// Type returns the type of the container runtime.
func (m *rioGenericRuntimeManager) Type() string {
	return m.runtimeName
}

func newRuntimeVersion(version string) (*utilversion.Version, error) {
	return utilversion.ParseSemantic(version)
}

func (m *rioGenericRuntimeManager) getTypedVersion() (*runtimeapi.VersionResponse, error) {
	typedVersion, err := m.runtimeService.Version(rioRuntimeAPIVersion)
	if err != nil {
		glog.Errorf("Get remote runtime typed version failed: %v", err)
		return nil, err
	}
	return typedVersion, nil
}

// Version returns the version information of the container runtime.
func (m *rioGenericRuntimeManager) Version() (riocontainer.Version, error) {
	typedVersion, err := m.runtimeService.Version(rioRuntimeAPIVersion)
	if err != nil {
		glog.Errorf("Get remote runtime version failed: %v", err)
		return nil, err
	}

	return newRuntimeVersion(typedVersion.RuntimeVersion)
}

// APIVersion returns the cached API version information of the container
// runtime. Implementation is expected to update this cache periodically.
// This may be different from the runtime engine's version.
func (m *rioGenericRuntimeManager) APIVersion() (riocontainer.Version, error) {
	versionObject, err := m.versionCache.Get(m.machineInfo.MachineID)
	if err != nil {
		return nil, err
	}
	typedVersion := versionObject.(*runtimeapi.VersionResponse)

	return newRuntimeVersion(typedVersion.RuntimeApiVersion)
}

// Status returns the status of the runtime. An error is returned if the Status
// function itself fails, nil otherwise.
func (m *rioGenericRuntimeManager) Status() (*riocontainer.RuntimeStatus, error) {
	status, err := m.runtimeService.Status()
	if err != nil {
		return nil, err
	}
	return toRioRuntimeStatus(status), nil
}

// GetPods returns a list of containers grouped by pods. The boolean parameter
// specifies whether the runtime returns all containers including those already
// exited and dead containers (used for garbage collection).
func (m *rioGenericRuntimeManager) GetPods(all bool) ([]*riocontainer.Pod, error) {
	pods := make(map[riotypes.UID]*riocontainer.Pod)
	sandboxes, err := m.getNodeletSandboxes(all)
	if err != nil {
		return nil, err
	}
	for i := range sandboxes {
		s := sandboxes[i]
		if s.Metadata == nil {
			glog.V(4).Infof("Sandbox does not have metadata: %+v", s)
			continue
		}
		podUID := riotypes.UID(s.Metadata.Uid)
		if _, ok := pods[podUID]; !ok {
			pods[podUID] = &riocontainer.Pod{
				ID:        podUID,
				Name:      s.Metadata.Name,
				Namespace: s.Metadata.Namespace,
			}
		}
		p := pods[podUID]
		converted, err := m.sandboxToRioContainer(s)
		if err != nil {
			glog.V(4).Infof("Convert %q sandbox %v of pod %q failed: %v", m.runtimeName, s, podUID, err)
			continue
		}
		p.Sandboxes = append(p.Sandboxes, converted)
	}

	containers, err := m.getNodeletContainers(all)
	if err != nil {
		return nil, err
	}
	for i := range containers {
		c := containers[i]
		if c.Metadata == nil {
			glog.V(4).Infof("Container does not have metadata: %+v", c)
			continue
		}

		labelledInfo := getContainerInfoFromLabels(c.Labels)
		pod, found := pods[labelledInfo.PodUID]
		if !found {
			pod = &riocontainer.Pod{
				ID:        labelledInfo.PodUID,
				Name:      labelledInfo.PodName,
				Namespace: labelledInfo.PodNamespace,
			}
			pods[labelledInfo.PodUID] = pod
		}

		converted, err := m.toRioContainer(c)
		if err != nil {
			glog.V(4).Infof("Convert %s container %v of pod %q failed: %v", m.runtimeName, c, labelledInfo.PodUID, err)
			continue
		}

		pod.Containers = append(pod.Containers, converted)
	}

	// Convert map to list.
	var result []*riocontainer.Pod
	for _, pod := range pods {
		result = append(result, pod)
	}

	return result, nil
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

// podContainerSpecChanges keeps information on changes that need to happen for a pod.
type podContainerSpecChanges struct {
	// Whether need to create a new sandbox.
	CreateSandbox bool
	// The id of existing sandbox. It is used for starting containers in ContainersToStart.
	SandboxID string
	// The attempt number of creating sandboxes for the pod.
	Attempt uint32

	// ContainersToStart keeps a map of containers that need to be started, note that
	// the key is index of the container inside pod.Spec.Containers, while
	// the value is a message indicates why the container needs to start.
	ContainersToStart map[int]string
	// ContainersToKeep keeps a map of containers that need to be kept as is, note that
	// the key is the container ID of the container, while
	// the value is index of the container inside pod.Spec.Containers.
	ContainersToKeep map[riocontainer.ContainerID]int
	// ContainersToKill keeps a map of containers that need to be killed, note that
	// the key is the container ID of the container, while
	// the value contains necessary information to kill a container.
	ContainersToKill map[riocontainer.ContainerID]containerToKillInfo

	// InitFailed indicates whether init containers are failed.
	InitFailed bool
	// InitContainersToKeep keeps a map of init containers that need to be kept as
	// is, note that the key is the container ID of the container, while
	// the value is index of the container inside pod.Spec.InitContainers.
	InitContainersToKeep map[riocontainer.ContainerID]int
}

// podSandboxChanged checks whether the spec of the pod is changed and returns
// (changed, new attempt, original sandboxID if exist).
func (m *rioGenericRuntimeManager) podSandboxChanged(pod *v1.Pod, podStatus *riocontainer.PodStatus) (bool, uint32, string) {
	if len(podStatus.SandboxStatuses) == 0 {
		glog.V(2).Infof("No sandbox for pod %q can be found. Need to start a new one", format.Pod(pod))
		return true, 0, ""
	}

	readySandboxCount := 0
	for _, s := range podStatus.SandboxStatuses {
		if s.State == runtimeapi.PodSandboxState_SANDBOX_READY {
			readySandboxCount++
		}
	}

	// Needs to create a new sandbox when readySandboxCount > 1 or the ready sandbox is not the latest one.
	sandboxStatus := podStatus.SandboxStatuses[0]
	if readySandboxCount > 1 {
		glog.V(2).Infof("More than 1 sandboxes for pod %q are ready. Need to reconcile them", format.Pod(pod))
		return true, sandboxStatus.Metadata.Attempt + 1, sandboxStatus.Id
	}
	if sandboxStatus.State != runtimeapi.PodSandboxState_SANDBOX_READY {
		glog.V(2).Infof("No ready sandbox for pod %q can be found. Need to start a new one", format.Pod(pod))
		return true, sandboxStatus.Metadata.Attempt + 1, sandboxStatus.Id
	}

	// Needs to create a new sandbox when network namespace changed.
	if sandboxStatus.Linux != nil && sandboxStatus.Linux.Namespaces != nil && sandboxStatus.Linux.Namespaces.Options != nil &&
		sandboxStatus.Linux.Namespaces.Options.HostNetwork != riocontainer.IsHostNetworkPod(pod) {
		glog.V(2).Infof("Sandbox for pod %q has changed. Need to start a new one", format.Pod(pod))
		return true, sandboxStatus.Metadata.Attempt + 1, ""
	}

	return false, sandboxStatus.Metadata.Attempt, sandboxStatus.Id
}

// checkAndKeepInitContainers keeps all successfully completed init containers. If there
// are failing containers, only keep the first failing one.
func checkAndKeepInitContainers(pod *v1.Pod, podStatus *riocontainer.PodStatus, initContainersToKeep map[riocontainer.ContainerID]int) bool {
	initFailed := false

	for i, container := range pod.Spec.InitContainers {
		containerStatus := podStatus.FindContainerStatusByName(container.Name)
		if containerStatus == nil {
			continue
		}

		if containerStatus.State == riocontainer.ContainerStateRunning {
			initContainersToKeep[containerStatus.ID] = i
			continue
		}

		if containerStatus.State == riocontainer.ContainerStateExited {
			initContainersToKeep[containerStatus.ID] = i
		}

		if isContainerFailed(containerStatus) {
			initFailed = true
			break
		}
	}

	return initFailed
}

// computePodContainerChanges checks whether the pod spec has changed and returns the changes if true.
func (m *rioGenericRuntimeManager) computePodContainerChanges(pod *v1.Pod, podStatus *riocontainer.PodStatus) podContainerSpecChanges {
	glog.V(5).Infof("Syncing Pod %q: %+v", format.Pod(pod), pod)

	sandboxChanged, attempt, sandboxID := m.podSandboxChanged(pod, podStatus)
	changes := podContainerSpecChanges{
		CreateSandbox:        sandboxChanged,
		SandboxID:            sandboxID,
		Attempt:              attempt,
		ContainersToStart:    make(map[int]string),
		ContainersToKeep:     make(map[riocontainer.ContainerID]int),
		InitContainersToKeep: make(map[riocontainer.ContainerID]int),
		ContainersToKill:     make(map[riocontainer.ContainerID]containerToKillInfo),
	}

	// check the status of init containers.
	initFailed := false
	// always reset the init containers if the sandbox is changed.
	if !sandboxChanged {
		// Keep all successfully completed containers. If there are failing containers,
		// only keep the first failing one.
		initFailed = checkAndKeepInitContainers(pod, podStatus, changes.InitContainersToKeep)
	}
	changes.InitFailed = initFailed

	// check the status of containers.
	for index, container := range pod.Spec.Containers {
		containerStatus := podStatus.FindContainerStatusByName(container.Name)
		if containerStatus == nil || containerStatus.State != riocontainer.ContainerStateRunning {
			if riocontainer.ShouldContainerBeRestarted(&container, pod, podStatus) {
				message := fmt.Sprintf("Container %+v is dead, but RestartPolicy says that we should restart it.", container)
				glog.Info(message)
				changes.ContainersToStart[index] = message
			}
			continue
		}
		if sandboxChanged {
			if pod.Spec.RestartPolicy != v1.RestartPolicyNever {
				message := fmt.Sprintf("Container %+v's pod sandbox is dead, the container will be recreated.", container)
				glog.Info(message)
				changes.ContainersToStart[index] = message
			}
			continue
		}

		if initFailed {
			// Initialization failed and Container exists.
			// If we have an initialization failure everything will be killed anyway.
			// If RestartPolicy is Always or OnFailure we restart containers that were running before.
			if pod.Spec.RestartPolicy != v1.RestartPolicyNever {
				message := fmt.Sprintf("Failed to initialize pod. %q will be restarted.", container.Name)
				glog.V(1).Info(message)
				changes.ContainersToStart[index] = message
			}
			continue
		}

		expectedHash := riocontainer.HashContainer(&container)
		containerChanged := containerStatus.Hash != expectedHash
		if containerChanged {
			message := fmt.Sprintf("Pod %q container %q hash changed (%d vs %d), it will be killed and re-created.",
				pod.Name, container.Name, containerStatus.Hash, expectedHash)
			glog.Info(message)
			changes.ContainersToStart[index] = message
			continue
		}

		liveness, found := m.livenessManager.Get(containerStatus.ID)
		if !found || liveness == proberesults.Success {
			changes.ContainersToKeep[containerStatus.ID] = index
			continue
		}
		if pod.Spec.RestartPolicy != v1.RestartPolicyNever {
			message := fmt.Sprintf("pod %q container %q is unhealthy, it will be killed and re-created.", format.Pod(pod), container.Name)
			glog.Info(message)
			changes.ContainersToStart[index] = message
		}
	}

	// Don't keep init containers if they are the only containers to keep.
	if !sandboxChanged && len(changes.ContainersToStart) == 0 && len(changes.ContainersToKeep) == 0 {
		changes.InitContainersToKeep = make(map[riocontainer.ContainerID]int)
	}

	// compute containers to be killed
	runningContainerStatuses := podStatus.GetRunningContainerStatuses()
	for _, containerStatus := range runningContainerStatuses {
		_, keep := changes.ContainersToKeep[containerStatus.ID]
		_, keepInit := changes.InitContainersToKeep[containerStatus.ID]
		if !keep && !keepInit {
			var podContainer *v1.Container
			var killMessage string
			for i, c := range pod.Spec.Containers {
				if c.Name == containerStatus.Name {
					podContainer = &pod.Spec.Containers[i]
					killMessage = changes.ContainersToStart[i]
					break
				}
			}

			changes.ContainersToKill[containerStatus.ID] = containerToKillInfo{
				name:      containerStatus.Name,
				container: podContainer,
				message:   killMessage,
			}
		}
	}

	return changes
}

// SyncAssembly syncs the running assembly into the desired assembly by executing following steps:
//
//  1. Compute sandbox and container changes.
//  2. Kill assembly sandbox if necessary.
//  3. Kill any containers that should not be running.
//  4. Create sandbox if necessary.
//  5. Create init containers.
//  6. Create normal containers.
func (m *rioGenericRuntimeManager) SyncAssembly(assembly *v1.Assembly, /*assemblyStatus *riocontainer.AssemblyStatus,*/ pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result riocontainer.AssemblySyncResult) {
	// // Step 1: Compute sandbox and container changes.(check api assembly status and current running instance assembly status)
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

	// // Step 2: Kill the assembly if the sandbox has changed.
	// if assemblyContainerChanges.CreateSandbox || (len(assemblyContainerChanges.ContainersToKeep) == 0 && len(assemblyContainerChanges.ContainersToStart) == 0) {
	// 	if len(assemblyContainerChanges.ContainersToKeep) == 0 && len(assemblyContainerChanges.ContainersToStart) == 0 {
	// 		glog.V(4).Infof("Stopping AssemblySandbox for %q because all other containers are dead.", format.Assembly(assembly))
	// 	} else {
	// 		glog.V(4).Infof("Stopping AssemblySandbox for %q, will start new one", format.Assembly(assembly))
	// 	}
	//
	// 	killResult := m.killAssemblyWithSyncResult(assembly, riocontainer.ConvertAssemblyStatusToRunningAssembly(m.runtimeName, assemblyStatus), nil)
	// 	result.AddAssemblySyncResult(killResult)
	// 	if killResult.Error() != nil {
	// 		glog.Errorf("killAssemblyWithSyncResult failed: %v", killResult.Error())
	// 		return
	// 	}
	// } else {
	// 	// Step 3: kill any running containers in this assembly which are not to keep.
	// 	for containerID, containerInfo := range assemblyContainerChanges.ContainersToKill {
	// 		glog.V(3).Infof("Killing unwanted container %q(id=%q) for assembly %q", containerInfo.name, containerID, format.Assembly(assembly))
	// 		killContainerResult := riocontainer.NewSyncResult(riocontainer.KillContainer, containerInfo.name)
	// 		result.AddSyncResult(killContainerResult)
	// 		if err := m.killContainer(assembly, containerID, containerInfo.name, containerInfo.message, nil); err != nil {
	// 			killContainerResult.Fail(riocontainer.ErrKillContainer, err.Error())
	// 			glog.Errorf("killContainer %q(id=%q) for assembly %q failed: %v", containerInfo.name, containerID, format.Assembly(assembly), err)
	// 			return
	// 		}
	// 	}
	// }

	// // Keep terminated init containers fairly aggressively controlled
	// m.pruneInitContainersBeforeStart(assembly, assemblyStatus, assemblyContainerChanges.InitContainersToKeep)

	// We pass the value of the assemblyIP down to generateAssemblySandboxConfig and
	// generateContainerConfig, which in turn passes it to various other
	// functions, in order to facilitate functionality that requires this
	// value (hosts file and downward API) and avoid races determining
	// the assembly IP in cases where a container requires restart but the
	// assemblyIP isn't in the status manager yet.
	//
	// // We default to the IP in the passed-in assembly status, and overwrite it if the
	// // sandbox needs to be (re)started.
	assemblyIP := "192.168.2.100"
	// if assemblyStatus != nil {
	// 	assemblyIP = assemblyStatus.IP
	// }

	// // Step 4: Create a sandbox for the assembly if necessary.
	assemblySandboxID := assembly.Id
	// if assemblyContainerChanges.CreateSandbox && len(assemblyContainerChanges.ContainersToStart) > 0 {
	// 	var msg string
	// 	var err error
	//
	// 	glog.V(4).Infof("Creating sandbox for assembly %q", format.Assembly(assembly))
	// 	createSandboxResult := riocontainer.NewSyncResult(riocontainer.CreateAssemblySandbox, format.Assembly(assembly))
	// 	result.AddSyncResult(createSandboxResult)
	// 	assemblySandboxID, msg, err = m.createAssemblySandbox(assembly, assemblyContainerChanges.Attempt)
	// 	if err != nil {
	// 		createSandboxResult.Fail(riocontainer.ErrCreateAssemblySandbox, msg)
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
		// If we ever allow updating a assembly from non-host-network to
		// host-network, we may use a stale IP.
	// 	if !riocontainer.IsHostNetworkAssembly(assembly) {
	// 		// Overwrite the assemblyIP passed in the assembly status, since we just started the assembly sandbox.
	// 		assemblyIP = m.determineAssemblySandboxIP(assembly.Namespace, assembly.Name, assemblySandboxStatus)
	// 		glog.V(4).Infof("Determined the ip %q for assembly %q after sandbox changed", assemblyIP, format.Assembly(assembly))
	// 	}
	// }

	// Get assemblySandboxConfig for containers to start.
	configAssemblySandboxResult := riocontainer.NewSyncResult(riocontainer.ConfigAssemblySandbox, assemblySandboxID)
	result.AddSyncResult(configAssemblySandboxResult)
	assemblySandboxConfig, err := m.generateAssemblySandboxConfig(assembly, 1)
	if err != nil {
		message := fmt.Sprintf("GenerateAssemblySandboxConfig for assembly %q failed: %v", format.Assembly(assembly), err)
		glog.Error(message)
		configAssemblySandboxResult.Fail(riocontainer.ErrConfigAssemblySandbox, message)
		return
	}

	// // Step 5: start init containers.
	// status, next, done := findNextInitContainerToRun(assembly, assemblyStatus)
	// if status != nil && status.ExitCode != 0 {
	// 	// container initialization has failed, flag the assembly as failed
	// 	initContainerResult := riocontainer.NewSyncResult(riocontainer.InitContainer, status.Name)
	// 	initContainerResult.Fail(riocontainer.ErrRunInitContainer, fmt.Sprintf("init container %q exited with %d", status.Name, status.ExitCode))
	// 	result.AddSyncResult(initContainerResult)
	// 	if assembly.Spec.RestartPolicy == v1.RestartPolicyNever {
	// 		utilruntime.HandleError(fmt.Errorf("error running assembly %q init container %q, restart=Never: %#v", format.Assembly(assembly), status.Name, status))
	// 		return
	// 	}
	// 	utilruntime.HandleError(fmt.Errorf("Error running assembly %q init container %q, restarting: %#v", format.Assembly(assembly), status.Name, status))
	// }
	//
	// if next != nil {
	// 	if len(assemblyContainerChanges.ContainersToStart) == 0 {
	// 		glog.V(4).Infof("No containers to start, stopping at init container %+v in assembly %v", next.Name, format.Assembly(assembly))
	// 		return
	// 	}
	//
	// 	// If we need to start the next container, do so now then exit
	// 	container := next
	// 	startContainerResult := riocontainer.NewSyncResult(riocontainer.StartContainer, container.Name)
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
	//
	// // Step 6: start containers in assemblyContainerChanges.ContainersToStart.
	// for idx := range assemblyContainerChanges.ContainersToStart {
	// 	container := &assembly.Spec.Containers[idx]
	// 	startContainerResult := riocontainer.NewSyncResult(riocontainer.StartContainer, container.Name)
	// 	result.AddSyncResult(startContainerResult)
	//
	// 	isInBackOff, msg, err := m.doBackOff(assembly, container, assemblyStatus, backOff)
	// 	if isInBackOff {
	// 		startContainerResult.Fail(err, msg)
	// 		glog.V(4).Infof("Backing Off restarting container %+v in assembly %v", container, format.Assembly(assembly))
	// 		continue
	// 	}
	container := &v1.Container{
		Name: assembly.Name,
		Image: "tutum/hello-world", // assembly.GetImageName(),
		Ports: []v1.ContainerPort{v1.ContainerPort{ContainerPort: int32(80), HostPort: int32(81), HostIP: assemblyIP}},
	}
	assemblyStatus := &riocontainer.AssemblyStatus{}
		glog.V(4).Infof("Creating container %+v in assembly %v", container, format.Assembly(assembly))
		if msg, err := m.startContainer(assemblySandboxID, assemblySandboxConfig, container, assembly, assemblyStatus, pullSecrets, assemblyIP); err != nil {
			// startContainerResult.Fail(err, msg)
			utilruntime.HandleError(fmt.Errorf("container start failed: %v: %s", err, msg))
			// continue
		}

	// }

	return
}



// SyncPod syncs the running pod into the desired pod by executing following steps:
//
//  1. Compute sandbox and container changes.
//  2. Kill pod sandbox if necessary.
//  3. Kill any containers that should not be running.
//  4. Create sandbox if necessary.
//  5. Create init containers.
//  6. Create normal containers.
func (m *rioGenericRuntimeManager) SyncPod(pod *v1.Pod, podStatus *riocontainer.PodStatus, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result riocontainer.PodSyncResult) {
	// Step 1: Compute sandbox and container changes.
	podContainerChanges := m.computePodContainerChanges(pod, podStatus)
	glog.V(3).Infof("computePodContainerChanges got %+v for pod %q", podContainerChanges, format.Pod(pod))
	if podContainerChanges.CreateSandbox {
		ref, err := ref.GetReference(api.Scheme, pod)
		if err != nil {
			glog.Errorf("Couldn't make a ref to pod %q: '%v'", format.Pod(pod), err)
		}
		if podContainerChanges.SandboxID != "" {
			m.recorder.Eventf(ref, v1.EventTypeNormal, "SandboxChanged", "Pod sandbox changed, it will be killed and re-created.")
		} else {
			glog.V(4).Infof("SyncPod received new pod %q, will create a new sandbox for it", format.Pod(pod))
		}
	}

	// Step 2: Kill the pod if the sandbox has changed.
	if podContainerChanges.CreateSandbox || (len(podContainerChanges.ContainersToKeep) == 0 && len(podContainerChanges.ContainersToStart) == 0) {
		if len(podContainerChanges.ContainersToKeep) == 0 && len(podContainerChanges.ContainersToStart) == 0 {
			glog.V(4).Infof("Stopping PodSandbox for %q because all other containers are dead.", format.Pod(pod))
		} else {
			glog.V(4).Infof("Stopping PodSandbox for %q, will start new one", format.Pod(pod))
		}

		killResult := m.killPodWithSyncResult(pod, riocontainer.ConvertPodStatusToRunningPod(m.runtimeName, podStatus), nil)
		result.AddPodSyncResult(killResult)
		if killResult.Error() != nil {
			glog.Errorf("killPodWithSyncResult failed: %v", killResult.Error())
			return
		}
	} else {
		// Step 3: kill any running containers in this pod which are not to keep.
		for containerID, containerInfo := range podContainerChanges.ContainersToKill {
			glog.V(3).Infof("Killing unwanted container %q(id=%q) for pod %q", containerInfo.name, containerID, format.Pod(pod))
			killContainerResult := riocontainer.NewSyncResult(riocontainer.KillContainer, containerInfo.name)
			result.AddSyncResult(killContainerResult)
			if err := m.killContainer(&v1.Assembly{}, containerID, containerInfo.name, containerInfo.message, nil); err != nil {
				killContainerResult.Fail(riocontainer.ErrKillContainer, err.Error())
				glog.Errorf("killContainer %q(id=%q) for pod %q failed: %v", containerInfo.name, containerID, format.Pod(pod), err)
				return
			}
		}
	}

	// Keep terminated init containers fairly aggressively controlled
	m.pruneInitContainersBeforeStart(pod, podStatus, podContainerChanges.InitContainersToKeep)

	// We pass the value of the podIP down to generatePodSandboxConfig and
	// generateContainerConfig, which in turn passes it to various other
	// functions, in order to facilitate functionality that requires this
	// value (hosts file and downward API) and avoid races determining
	// the pod IP in cases where a container requires restart but the
	// podIP isn't in the status manager yet.
	//
	// We default to the IP in the passed-in pod status, and overwrite it if the
	// sandbox needs to be (re)started.
	podIP := ""
	if podStatus != nil {
		podIP = podStatus.IP
	}

	// Step 4: Create a sandbox for the pod if necessary.
	podSandboxID := podContainerChanges.SandboxID
	if podContainerChanges.CreateSandbox && len(podContainerChanges.ContainersToStart) > 0 {
		var msg string
		var err error

		glog.V(4).Infof("Creating sandbox for pod %q", format.Pod(pod))
		createSandboxResult := riocontainer.NewSyncResult(riocontainer.CreatePodSandbox, format.Pod(pod))
		result.AddSyncResult(createSandboxResult)
		podSandboxID, msg, err = m.createPodSandbox(pod, podContainerChanges.Attempt)
		if err != nil {
			createSandboxResult.Fail(riocontainer.ErrCreatePodSandbox, msg)
			glog.Errorf("createPodSandbox for pod %q failed: %v", format.Pod(pod), err)
			return
		}
		glog.V(4).Infof("Created PodSandbox %q for pod %q", podSandboxID, format.Pod(pod))

		podSandboxStatus, err := m.runtimeService.PodSandboxStatus(podSandboxID)
		if err != nil {
			glog.Errorf("Failed to get pod sandbox status: %v; Skipping pod %q", err, format.Pod(pod))
			result.Fail(err)
			return
		}

		// If we ever allow updating a pod from non-host-network to
		// host-network, we may use a stale IP.
		if !riocontainer.IsHostNetworkPod(pod) {
			// Overwrite the podIP passed in the pod status, since we just started the pod sandbox.
			podIP = m.determinePodSandboxIP(pod.Namespace, pod.Name, podSandboxStatus)
			glog.V(4).Infof("Determined the ip %q for pod %q after sandbox changed", podIP, format.Pod(pod))
		}
	}

	// Get podSandboxConfig for containers to start.
	configPodSandboxResult := riocontainer.NewSyncResult(riocontainer.ConfigPodSandbox, podSandboxID)
	result.AddSyncResult(configPodSandboxResult)
	podSandboxConfig, err := m.generatePodSandboxConfig(pod, podContainerChanges.Attempt)
	if err != nil {
		message := fmt.Sprintf("GeneratePodSandboxConfig for pod %q failed: %v", format.Pod(pod), err)
		glog.Error(message)
		configPodSandboxResult.Fail(riocontainer.ErrConfigPodSandbox, message)
		return
	}

	// Step 5: start init containers.
	status, next, done := findNextInitContainerToRun(pod, podStatus)
	if status != nil && status.ExitCode != 0 {
		// container initialization has failed, flag the pod as failed
		initContainerResult := riocontainer.NewSyncResult(riocontainer.InitContainer, status.Name)
		initContainerResult.Fail(riocontainer.ErrRunInitContainer, fmt.Sprintf("init container %q exited with %d", status.Name, status.ExitCode))
		result.AddSyncResult(initContainerResult)
		if pod.Spec.RestartPolicy == v1.RestartPolicyNever {
			utilruntime.HandleError(fmt.Errorf("error running pod %q init container %q, restart=Never: %#v", format.Pod(pod), status.Name, status))
			return
		}
		utilruntime.HandleError(fmt.Errorf("Error running pod %q init container %q, restarting: %#v", format.Pod(pod), status.Name, status))
	}
	if next != nil {
		if len(podContainerChanges.ContainersToStart) == 0 {
			glog.V(4).Infof("No containers to start, stopping at init container %+v in pod %v", next.Name, format.Pod(pod))
			return
		}

		// If we need to start the next container, do so now then exit
		container := next
		startContainerResult := riocontainer.NewSyncResult(riocontainer.StartContainer, container.Name)
		result.AddSyncResult(startContainerResult)

		isInBackOff, msg, err := m.doBackOff(pod, container, podStatus, backOff)
		if isInBackOff {
			startContainerResult.Fail(err, msg)
			glog.V(4).Infof("Backing Off restarting init container %+v in pod %v", container, format.Pod(pod))
			return
		}

		glog.V(4).Infof("Creating init container %+v in pod %v", container, format.Pod(pod))
		if msg, err := m.startContainer(podSandboxID, podSandboxConfig, container, &v1.Assembly{}, &riocontainer.AssemblyStatus{}, pullSecrets, podIP); err != nil {
			startContainerResult.Fail(err, msg)
			utilruntime.HandleError(fmt.Errorf("init container start failed: %v: %s", err, msg))
			return
		}

		// Successfully started the container; clear the entry in the failure
		glog.V(4).Infof("Completed init container %q for pod %q", container.Name, format.Pod(pod))
		return
	}
	if !done {
		// init container still running
		glog.V(4).Infof("An init container is still running in pod %v", format.Pod(pod))
		return
	}
	if podContainerChanges.InitFailed {
		glog.V(4).Infof("Not all init containers have succeeded for pod %v", format.Pod(pod))
		return
	}

	// Step 6: start containers in podContainerChanges.ContainersToStart.
	for idx := range podContainerChanges.ContainersToStart {
		container := &pod.Spec.Containers[idx]
		startContainerResult := riocontainer.NewSyncResult(riocontainer.StartContainer, container.Name)
		result.AddSyncResult(startContainerResult)

		isInBackOff, msg, err := m.doBackOff(pod, container, podStatus, backOff)
		if isInBackOff {
			startContainerResult.Fail(err, msg)
			glog.V(4).Infof("Backing Off restarting container %+v in pod %v", container, format.Pod(pod))
			continue
		}

		glog.V(4).Infof("Creating container %+v in pod %v", container, format.Pod(pod))
		if msg, err := m.startContainer(podSandboxID, podSandboxConfig, container, &v1.Assembly{}, &riocontainer.AssemblyStatus{}, pullSecrets, podIP); err != nil {
			startContainerResult.Fail(err, msg)
			utilruntime.HandleError(fmt.Errorf("container start failed: %v: %s", err, msg))
			continue
		}
	}

	return
}


// If a container is still in backoff, the function will return a brief backoff error and
// a detailed error message.
func (m *rioGenericRuntimeManager) doBackOff(pod *v1.Pod, container *v1.Container, podStatus *riocontainer.PodStatus, backOff *flowcontrol.Backoff) (bool, string, error) {
	var cStatus *riocontainer.ContainerStatus
	for _, c := range podStatus.ContainerStatuses {
		if c.Name == container.Name && c.State == riocontainer.ContainerStateExited {
			cStatus = c
			break
		}
	}

	if cStatus == nil {
		return false, "", nil
	}

	glog.Infof("checking backoff for container %q in pod %q", container.Name, format.Pod(pod))
	// Use the finished time of the latest exited container as the start point to calculate whether to do back-off.
	ts := cStatus.FinishedAt
	// backOff requires a unique key to identify the container.
	key := getStableKey(pod, container)
	if backOff.IsInBackOffSince(key, ts) {
		if ref, err := riocontainer.GenerateContainerRef(&v1.Assembly{}, container); err == nil {
			m.recorder.Eventf(ref, v1.EventTypeWarning, events.BackOffStartContainer, "Back-off restarting failed container")
		}
		err := fmt.Errorf("Back-off %s restarting failed container=%s pod=%s", backOff.Get(key), container.Name, format.Pod(pod))
		glog.Infof("%s", err.Error())
		return true, err.Error(), riocontainer.ErrCrashLoopBackOff
	}

	backOff.Next(key, ts)
	return false, "", nil
}

// KillPod kills all the containers of a pod. Pod may be nil, running pod must not be.
// gracePeriodOverride if specified allows the caller to override the pod default grace period.
// only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
// it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
func (m *rioGenericRuntimeManager) KillPod(pod *v1.Pod, runningPod riocontainer.Pod, gracePeriodOverride *int64) error {
	err := m.killPodWithSyncResult(pod, runningPod, gracePeriodOverride)
	return err.Error()
}

// killPodWithSyncResult kills a runningPod and returns SyncResult.
// Note: The pod passed in could be *nil* when nodelet restarted.
func (m *rioGenericRuntimeManager) killPodWithSyncResult(pod *v1.Pod, runningPod riocontainer.Pod, gracePeriodOverride *int64) (result riocontainer.PodSyncResult) {
	killContainerResults := m.killContainersWithSyncResult(pod, runningPod, gracePeriodOverride)
	for _, containerResult := range killContainerResults {
		result.AddSyncResult(containerResult)
	}

	// stop sandbox, the sandbox will be removed in GarbageCollect
	killSandboxResult := riocontainer.NewSyncResult(riocontainer.KillPodSandbox, runningPod.ID)
	result.AddSyncResult(killSandboxResult)
	// Stop all sandboxes belongs to same pod
	for _, podSandbox := range runningPod.Sandboxes {
		if err := m.runtimeService.StopPodSandbox(podSandbox.ID.ID); err != nil {
			killSandboxResult.Fail(riocontainer.ErrKillPodSandbox, err.Error())
			glog.Errorf("Failed to stop sandbox %q", podSandbox.ID)
		}
	}

	return
}

// isHostNetwork checks whether the pod is running in host-network mode.
func (m *rioGenericRuntimeManager) isHostNetwork(podSandBoxID string, pod *v1.Pod) (bool, error) {
	if pod != nil {
		return riocontainer.IsHostNetworkPod(pod), nil
	}

	podStatus, err := m.runtimeService.PodSandboxStatus(podSandBoxID)
	if err != nil {
		return false, err
	}

	if nsOpts := podStatus.GetLinux().GetNamespaces().GetOptions(); nsOpts != nil {
		return nsOpts.HostNetwork, nil
	}

	return false, nil
}

// GetPodStatus retrieves the status of the pod, including the
// information of all containers in the pod that are visible in Runtime.
func (m *rioGenericRuntimeManager) GetPodStatus(uid riotypes.UID, name, namespace string) (*riocontainer.PodStatus, error) {
	// Now we retain restart count of container as a container label. Each time a container
	// restarts, pod will read the restart count from the registered dead container, increment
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
	// TODO: move this comment to SyncPod.
	podSandboxIDs, err := m.getSandboxIDByPodUID(uid, nil)
	if err != nil {
		return nil, err
	}

	podFullName := format.Pod(&v1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			UID:       uid,
		},
	})
	glog.V(4).Infof("getSandboxIDByPodUID got sandbox IDs %q for pod %q", podSandboxIDs, podFullName)

	sandboxStatuses := make([]*runtimeapi.PodSandboxStatus, len(podSandboxIDs))
	podIP := ""
	for idx, podSandboxID := range podSandboxIDs {
		podSandboxStatus, err := m.runtimeService.PodSandboxStatus(podSandboxID)
		if err != nil {
			glog.Errorf("PodSandboxStatus of sandbox %q for pod %q error: %v", podSandboxID, podFullName, err)
			return nil, err
		}
		sandboxStatuses[idx] = podSandboxStatus

		// Only get pod IP from latest sandbox
		if idx == 0 && podSandboxStatus.State == runtimeapi.PodSandboxState_SANDBOX_READY {
			podIP = m.determinePodSandboxIP(namespace, name, podSandboxStatus)
		}
	}

	// Get statuses of all containers visible in the pod.
	containerStatuses, err := m.getPodContainerStatuses(uid, name, namespace)
	if err != nil {
		glog.Errorf("getPodContainerStatuses for pod %q failed: %v", podFullName, err)
		return nil, err
	}

	return &riocontainer.PodStatus{
		ID:                uid,
		Name:              name,
		Namespace:         namespace,
		IP:                podIP,
		SandboxStatuses:   sandboxStatuses,
		ContainerStatuses: containerStatuses,
	}, nil
}

// Returns the filesystem path of the pod's network namespace.
//
// For CRI, container network is handled by the runtime completely and this
// function should never be called.
func (m *rioGenericRuntimeManager) GetNetNS(_ riocontainer.ContainerID) (string, error) {
	return "", fmt.Errorf("not supported")
}

// GarbageCollect removes dead containers using the specified container gc policy.
func (m *rioGenericRuntimeManager) GarbageCollect(gcPolicy riocontainer.ContainerGCPolicy, allSourcesReady bool, evictNonDeletedPods bool) error {
	return m.containerGC.GarbageCollect(gcPolicy, allSourcesReady, evictNonDeletedPods)
}

// GetPodContainerID gets pod sandbox ID
func (m *rioGenericRuntimeManager) GetPodContainerID(pod *riocontainer.Pod) (riocontainer.ContainerID, error) {
	formattedPod := riocontainer.FormatPod(pod)
	if len(pod.Sandboxes) == 0 {
		glog.Errorf("No sandboxes are found for pod %q", formattedPod)
		return riocontainer.ContainerID{}, fmt.Errorf("sandboxes for pod %q not found", formattedPod)
	}

	// return sandboxID of the first sandbox since it is the latest one
	return pod.Sandboxes[0].ID, nil
}

// UpdatePodCIDR is just a passthrough method to update the runtimeConfig of the shim
// with the podCIDR supplied by the nodelet.
func (m *rioGenericRuntimeManager) UpdatePodCIDR(podCIDR string) error {
	// TODO(#35531): do we really want to write a method on this manager for each
	// field of the config?
	glog.Infof("updating runtime config through cri with podcidr %v", podCIDR)
	return m.runtimeService.UpdateRuntimeConfig(
		&runtimeapi.RuntimeConfig{
			NetworkConfig: &runtimeapi.NetworkConfig{
				PodCidr: podCIDR,
			},
		})
}
