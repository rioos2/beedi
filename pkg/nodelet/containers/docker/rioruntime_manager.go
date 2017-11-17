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
	"errors"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/golang/glog"
	cadvisorapi "github.com/google/cadvisor/info/v1"

	// "gitlab.com/rioos/beedi/pkg/api"
	// "gitlab.com/rioos/beedi/pkg/api/v1/ref"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	internalapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/cache"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	utilversion "gitlab.com/rioos/beedi/pkg/util/version"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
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
	GetAssemblyByUID(riotypes.UID) (*v1.Assembly, bool)
}

type rioGenericRuntimeManager struct {
	runtimeName         string
	recorder            record.EventRecorder
	osInterface         rioruntime.OSInterface
	containerRefManager *rioruntime.RefManager

	apiclient clientset.Interface

	// machineInfo contains the machine information.
	machineInfo *cadvisorapi.MachineInfo

	// Container GC manager
	containerGC *containerGC

	// Keyring for pulling images
	keyring credentialprovider.DockerKeyring

	// Runner of lifecycle events.
	runner rioruntime.HandlerRunner

	// RuntimeHelper that wraps nodelet to generate runtime container options.
	runtimeHelper rioruntime.RuntimeHelper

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
	rioruntime.ContainerRuntime
	rioruntime.IndirectStreamingRuntime
	rioruntime.ContainerCommandRunner
}

var _ RioGenericRuntime = &rioGenericRuntimeManager{}

// NewRioGenericRuntimeManager creates a new rioGenericRuntimeManager
func NewRioGenericRuntimeManager(
	apiclient clientset.Interface,
	recorder record.EventRecorder,
	livenessManager proberesults.Manager,
	containerRefManager *rioruntime.RefManager,
	machineInfo *cadvisorapi.MachineInfo,
	assemblyGetter assemblyGetter,
	osInterface rioruntime.OSInterface,
	runtimeHelper rioruntime.RuntimeHelper,
	httpClient types.HttpGetter,
	imageBackOff *flowcontrol.Backoff,
	serializeImagePulls bool,
	imagePullQPS float32,
	imagePullBurst int,
	cpuCFSQuota bool,
	runtimeService internalapi.RuntimeService,
	imageService internalapi.ImageManagerService,
) (rioruntime.ContainerRuntime, error) {
	rioRuntimeManager := &rioGenericRuntimeManager{
		apiclient:           apiclient,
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

	rioRuntimeManager.runtimeName = "docker:container" // typedVersion.RuntimeName
	glog.Infof("Container runtime %s initialized, version: %s, api_version: %s",
		typedVersion.RuntimeName,
		typedVersion.RuntimeVersion,
		typedVersion.RuntimeApiVersion)

	// If the container logs directory does not exist, create it.
	// TODO: create assemblyLogsRootDirectory at nodelet.go when nodelet is refactored to
	// new runtime interface
	if _, err := osInterface.Stat(assemblyLogsRootDirectory); os.IsNotExist(err) {
		if err := osInterface.MkdirAll(assemblyLogsRootDirectory, 0755); err != nil {
			glog.Errorf("Failed to create directory %q: %v", assemblyLogsRootDirectory, err)
		}
	}

	// rioRuntimeManager.imagePuller = images.NewImageManager(
	// 	rioruntime.FilterEventRecorder(recorder),
	// 	rioRuntimeManager,
	// 	imageBackOff,
	// 	serializeImagePulls,
	// 	imagePullQPS,
	// 	imagePullBurst)
	rioRuntimeManager.runner = lifecycle.NewHandlerRunner(httpClient, rioRuntimeManager, rioRuntimeManager)
	rioRuntimeManager.containerGC = NewContainerGC(runtimeService, assemblyGetter, rioRuntimeManager)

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
func (m *rioGenericRuntimeManager) Version() (rioruntime.Version, error) {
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
func (m *rioGenericRuntimeManager) APIVersion() (rioruntime.Version, error) {
	versionObject, err := m.versionCache.Get(m.machineInfo.MachineID)
	if err != nil {
		return nil, err
	}
	typedVersion := versionObject.(*runtimeapi.VersionResponse)

	return newRuntimeVersion(typedVersion.RuntimeApiVersion)
}

// Status returns the status of the runtime. An error is returned if the Status
// function itself fails, nil otherwise.
func (m *rioGenericRuntimeManager) Status() (*rioruntime.RuntimeStatus, error) {
	status, err := m.runtimeService.Status()
	if err != nil {
		return nil, err
	}
	return toRioRuntimeStatus(status), nil
}

// GetAssemblys returns a list of containers grouped by assemblys. The boolean parameter
// specifies whether the runtime returns all containers including those already
// exited and dead containers (used for garbage collection).
func (m *rioGenericRuntimeManager) GetAssemblys(all bool) ([]*rioruntime.Assembly, error) {
	assemblys := make(map[riotypes.UID]*rioruntime.Assembly)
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
		assemblyUID := riotypes.UID(s.Metadata.Uid)
		if _, ok := assemblys[assemblyUID]; !ok {
			assemblys[assemblyUID] = &rioruntime.Assembly{
				ID:        assemblyUID,
				Name:      s.Metadata.Name,
				Namespace: s.Metadata.Namespace,
			}
		}
		p := assemblys[assemblyUID]
		converted, err := m.sandboxToRioContainer(s)
		if err != nil {
			glog.V(4).Infof("Convert %q sandbox %v of assembly %q failed: %v", m.runtimeName, s, assemblyUID, err)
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
		assembly, found := assemblys[labelledInfo.AssemblyUID]
		if !found {
			assembly = &rioruntime.Assembly{
				ID:        labelledInfo.AssemblyUID,
				Name:      labelledInfo.AssemblyName,
				Namespace: labelledInfo.AssemblyNamespace,
			}
			assemblys[labelledInfo.AssemblyUID] = assembly
		}

		converted, err := m.toRioContainer(c)
		if err != nil {
			glog.V(4).Infof("Convert %s container %v of assembly %q failed: %v", m.runtimeName, c, labelledInfo.AssemblyUID, err)
			continue
		}

		assembly.Containers = append(assembly.Containers, converted)
	}

	// Convert map to list.
	var result []*rioruntime.Assembly
	for _, assembly := range assemblys {
		result = append(result, assembly)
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

// assemblyContainerSpecChanges keeps information on changes that need to happen for a assembly.
type assemblyContainerSpecChanges struct {
	// Whether need to create a new sandbox.
	CreateSandbox bool
	// The id of existing sandbox. It is used for starting containers in ContainersToStart.
	SandboxID string
	// The attempt number of creating sandboxes for the assembly.
	Attempt uint32

	// ContainersToStart keeps a map of containers that need to be started, note that
	// the key is index of the container inside assembly. Spec.Containers, while
	// the value is a message indicates why the container needs to start.
	ContainersToStart map[int]string
	// ContainersToKeep keeps a map of containers that need to be kept as is, note that
	// the key is the container ID of the container, while
	// the value is index of the container inside assembly. Spec.Containers.
	ContainersToKeep map[rioruntime.InstanceID]int
	// ContainersToKill keeps a map of containers that need to be killed, note that
	// the key is the container ID of the container, while
	// the value contains necessary information to kill a container.
	ContainersToKill map[rioruntime.InstanceID]containerToKillInfo

	// InitFailed indicates whether init containers are failed.
	InitFailed bool
	// InitContainersToKeep keeps a map of init containers that need to be kept as
	// is, note that the key is the container ID of the container, while
	// the value is index of the container inside assembly.Spec.InitContainers.
	InitContainersToKeep map[rioruntime.InstanceID]int
}

// assemblySandboxChanged checks whether the spec of the assembly is changed and returns
// (changed, new attempt, original sandboxID if exist).
func (m *rioGenericRuntimeManager) assemblySandboxChanged(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus) (bool, uint32, string) {
	if len(assemblyStatus.SandboxStatuses) == 0 {
		glog.V(2).Infof("No sandbox for assembly %q can be found. Need to start a new one", format.Assembly(assembly))
		return true, 0, ""
	}

	readySandboxCount := 0
	for _, s := range assemblyStatus.SandboxStatuses {
		if s.State == runtimeapi.PodSandboxState_SANDBOX_READY {
			readySandboxCount++
		}
	}

	// Needs to create a new sandbox when readySandboxCount > 1 or the ready sandbox is not the latest one.
	sandboxStatus := assemblyStatus.SandboxStatuses[0]
	if readySandboxCount > 1 {
		glog.V(2).Infof("More than 1 sandboxes for assembly %q are ready. Need to reconcile them", format.Assembly(assembly))
		return true, sandboxStatus.Metadata.Attempt + 1, sandboxStatus.Id
	}
	if sandboxStatus.State != runtimeapi.PodSandboxState_SANDBOX_READY {
		glog.V(2).Infof("No ready sandbox for assembly %q can be found. Need to start a new one", format.Assembly(assembly))
		return true, sandboxStatus.Metadata.Attempt + 1, sandboxStatus.Id
	}

	// Needs to create a new sandbox when network namespace changed.
	if sandboxStatus.Linux != nil && sandboxStatus.Linux.Namespaces != nil && sandboxStatus.Linux.Namespaces.Options != nil &&
		sandboxStatus.Linux.Namespaces.Options.HostNetwork != rioruntime.IsHostNetworkAssembly(assembly) {
		glog.V(2).Infof("Sandbox for assembly %q has changed. Need to start a new one", format.Assembly(assembly))
		return true, sandboxStatus.Metadata.Attempt + 1, ""
	}

	return false, sandboxStatus.Metadata.Attempt, sandboxStatus.Id
}

// checkAndKeepInitContainers keeps all successfully completed init containers. If there
// are failing containers, only keep the first failing one.
func checkAndKeepInitContainers(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus, initContainersToKeep map[rioruntime.InstanceID]int) bool {
	initFailed := false

	// for i, container := range assembly.Spec.InitContainers {
	// 	containerStatus := assemblyStatus.FindInstanceStatusByName(container.Name)
	// 	if containerStatus == nil {
	// 		continue
	// 	}
	//
	// 	if containerStatus.State == rioruntime.ContainerStateRunning {
	// 		initContainersToKeep[containerStatus.ID] = i
	// 		continue
	// 	}
	//
	// 	if containerStatus.State == rioruntime.ContainerStateExited {
	// 		initContainersToKeep[containerStatus.ID] = i
	// 	}
	//
	// 	if isContainerFailed(containerStatus) {
	// 		initFailed = true
	// 		break
	// 	}
	// }

	return initFailed
}

// computeAssemblyContainerChanges checks whether the assembly spec has changed and returns the changes if true.
func (m *rioGenericRuntimeManager) computeAssemblyContainerChanges(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus) assemblyContainerSpecChanges {
	glog.V(5).Infof("Syncing Assembly %q: %+v", format.Assembly(assembly), assembly)

	sandboxChanged, attempt, sandboxID := m.assemblySandboxChanged(assembly, assemblyStatus)
	changes := assemblyContainerSpecChanges{
		CreateSandbox:        sandboxChanged,
		SandboxID:            sandboxID,
		Attempt:              attempt,
		ContainersToStart:    make(map[int]string),
		ContainersToKeep:     make(map[rioruntime.InstanceID]int),
		InitContainersToKeep: make(map[rioruntime.InstanceID]int),
		ContainersToKill:     make(map[rioruntime.InstanceID]containerToKillInfo),
	}
	//
	// // check the status of init containers.
	// initFailed := false
	// // always reset the init containers if the sandbox is changed.
	// if !sandboxChanged {
	// 	// Keep all successfully completed containers. If there are failing containers,
	// 	// only keep the first failing one.
	// 	initFailed = checkAndKeepInitContainers(assembly, assemblyStatus, changes.InitContainersToKeep)
	// }
	// changes.InitFailed = initFailed
	//
	// // check the status of containers.
	// for index, container := range assembly. Spec.Containers {
	// 	containerStatus := assemblyStatus.FindInstanceStatusByName(container.Name)
	// 	if containerStatus == nil || containerStatus.State != rioruntime.ContainerStateRunning {
	// 		if rioruntime.ShouldContainerBeRestarted(&container, assembly, assemblyStatus) {
	// 			message := fmt.Sprintf("Container %+v is dead, but RestartPolicy says that we should restart it.", container)
	// 			glog.Info(message)
	// 			changes.ContainersToStart[index] = message
	// 		}
	// 		continue
	// 	}
	// 	if sandboxChanged {
	// 		if assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
	// 			message := fmt.Sprintf("Container %+v's assembly sandbox is dead, the container will be recreated.", container)
	// 			glog.Info(message)
	// 			changes.ContainersToStart[index] = message
	// 		}
	// 		continue
	// 	}
	//
	// 	if initFailed {
	// 		// Initialization failed and Container exists.
	// 		// If we have an initialization failure everything will be killed anyway.
	// 		// If RestartPolicy is Always or OnFailure we restart containers that were running before.
	// 		if assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
	// 			message := fmt.Sprintf("Failed to initialize assembly. %q will be restarted.", container.Name)
	// 			glog.V(1).Info(message)
	// 			changes.ContainersToStart[index] = message
	// 		}
	// 		continue
	// 	}
	//
	// 	expectedHash := rioruntime.HashContainer(&container)
	// 	containerChanged := containerStatus.Hash != expectedHash
	// 	if containerChanged {
	// 		message := fmt.Sprintf("Assembly %q container %q hash changed (%d vs %d), it will be killed and re-created.",
	// 			assembly.Name, container.Name, containerStatus.Hash, expectedHash)
	// 		glog.Info(message)
	// 		changes.ContainersToStart[index] = message
	// 		continue
	// 	}
	//
	// 	liveness, found := m.livenessManager.Get(containerStatus.ID)
	// 	if !found || liveness == proberesults.Success {
	// 		changes.ContainersToKeep[containerStatus.ID] = index
	// 		continue
	// 	}
	// 	if assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
	// 		message := fmt.Sprintf("assembly %q container %q is unhealthy, it will be killed and re-created.", format.Assembly(assembly), container.Name)
	// 		glog.Info(message)
	// 		changes.ContainersToStart[index] = message
	// 	}
	// }
	//
	// // Don't keep init containers if they are the only containers to keep.
	// if !sandboxChanged && len(changes.ContainersToStart) == 0 && len(changes.ContainersToKeep) == 0 {
	// 	changes.InitContainersToKeep = make(map[rioruntime.InstanceID]int)
	// }
	//
	// // compute containers to be killed
	// runningContainerStatuses := assemblyStatus.GetRunningContainerStatuses()
	// for _, containerStatus := range runningContainerStatuses {
	// 	_, keep := changes.ContainersToKeep[containerStatus.ID]
	// 	_, keepInit := changes.InitContainersToKeep[containerStatus.ID]
	// 	if !keep && !keepInit {
	// 		var assemblyContainer *v1.Container
	// 		var killMessage string
	// 		for i, c := range assembly. Spec.Containers {
	// 			if c.Name == containerStatus.Name {
	// 				assemblyContainer = &assembly. Spec.Containers[i]
	// 				killMessage = changes.ContainersToStart[i]
	// 				break
	// 			}
	// 		}
	//
	// 		changes.ContainersToKill[containerStatus.ID] = containerToKillInfo{
	// 			name:      containerStatus.Name,
	// 			container: assemblyContainer,
	// 			message:   killMessage,
	// 		}
	// 	}
	// }

	return changes
}

func (m *rioGenericRuntimeManager) CreateContainer(config *rioruntime.ContainerConfig, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (rioruntime.InstanceID, error) {
	glog.V(4).Infof("Assembly initiales create steps %v", config.Name)
	// // Step 4: Create a sandbox for the assembly if necessary.
	assemblySandboxID := config.Id
	instanceID := rioruntime.InstanceID{}
	// Get assemblySandboxConfig for containers to start.
	configAssemblySandboxResult := rioruntime.NewSyncResult(rioruntime.ConfigAssemblySandbox, assemblySandboxID)
	// result.AddSyncResult(configAssemblySandboxResult)
	assemblySandboxConfig, err := m.generateSandboxConfig(config, 1)
	if err != nil {
		message := fmt.Sprintf("GenerateAssemblySandboxConfig for assembly %q failed: %v", config.Name, err)
		glog.Error(message)
		configAssemblySandboxResult.Fail(rioruntime.ErrConfigAssemblySandbox, message)
		return instanceID, fmt.Errorf("%s", message)
	}

	assemblyIP := "127.0.0.1"
	// config.Name = assembly.Name + randStringBytes(5)
	container := &v1.Container{
		Name:  config.Name,
		Image: config.ImageSpec.Image,
		// Ports: []v1.ContainerPort{v1.ContainerPort{ContainerPort: int32(80), HostPort: int32(8080), HostIP: assemblyIP}},
	}

	glog.V(4).Infof("Creating container %+v in assembly %v", container, config.Name)
	instanceID, err = m.startContainer(assemblySandboxID, assemblySandboxConfig, container, config, pullSecrets, assemblyIP)
	if err != nil {
		// startContainerResult.Fail(err, msg)
		utilruntime.HandleError(fmt.Errorf("container start failed: %v", err))
		// continue
	}

	return instanceID, nil
}

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"

func randStringBytes(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

// If a container is still in backoff, the function will return a brief backoff error and
// a detailed error message.
func (m *rioGenericRuntimeManager) doBackOff(assembly *v1.Assembly, container *v1.Container, assemblyStatus *rioruntime.AssemblyStatus, backOff *flowcontrol.Backoff) (bool, string, error) {
	var cStatus *rioruntime.InstanceStatus
	for _, c := range assemblyStatus.InstanceStatuses {
		if c.Name == container.Name && c.State == rioruntime.ContainerStateExited {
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
		if ref, err := rioruntime.GenerateContainerRef(&v1.Assembly{}, container); err == nil {
			m.recorder.Eventf(ref, v1.EventTypeWarning, events.BackOffStartContainer, "Back-off restarting failed container")
		}
		err := fmt.Errorf("Back-off %s restarting failed container=%s assembly=%s", backOff.Get(key), container.Name, format.Assembly(assembly))
		glog.Infof("%s", err.Error())
		return true, err.Error(), rioruntime.ErrCrashLoopBackOff
	}

	backOff.Next(key, ts)
	return false, "", nil
}

// KillAssembly kills all the containers of a assembly. Assembly may be nil, running assembly must not be.
// gracePeriodOverride if specified allows the caller to override the assembly default grace period.
// only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
// it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
func (m *rioGenericRuntimeManager) KillAssembly(assembly *v1.Assembly, runningAssembly rioruntime.Assembly, gracePeriodOverride *int64) error {
	err := m.killAssemblyWithSyncResult(assembly, runningAssembly, gracePeriodOverride)
	return err.Error()
}

// killAssemblyWithSyncResult kills a runningAssembly and returns SyncResult.
// Note: The assembly passed in could be *nil* when nodelet restarted.
func (m *rioGenericRuntimeManager) killAssemblyWithSyncResult(assembly *v1.Assembly, runningAssembly rioruntime.Assembly, gracePeriodOverride *int64) (result rioruntime.AssemblySyncResult) {
	killContainerResults := m.killContainersWithSyncResult(assembly, runningAssembly, gracePeriodOverride)
	for _, containerResult := range killContainerResults {
		result.AddSyncResult(containerResult)
	}

	// stop sandbox, the sandbox will be removed in GarbageCollect
	killSandboxResult := rioruntime.NewSyncResult(rioruntime.KillAssemblySandbox, runningAssembly.ID)
	result.AddSyncResult(killSandboxResult)
	// Stop all sandboxes belongs to same assembly
	for _, assemblySandbox := range runningAssembly.Sandboxes {
		if err := m.runtimeService.StopPodSandbox(assemblySandbox.ID.ID); err != nil {
			killSandboxResult.Fail(rioruntime.ErrKillAssemblySandbox, err.Error())
			glog.Errorf("Failed to stop sandbox %q", assemblySandbox.ID)
		}
	}

	return
}

// isHostNetwork checks whether the assembly is running in host-network mode.
func (m *rioGenericRuntimeManager) isHostNetwork(assemblySandBoxID string, assembly *v1.Assembly) (bool, error) {
	// if assembly != nil {
	// 	return rioruntime.IsHostNetworkAssembly(assembly), nil
	// }
	//
	// assemblyStatus, err := m.runtimeService.PodSandboxStatus(assemblySandBoxID)
	// if err != nil {
	// 	return false, err
	// }
	//
	// if nsOpts := assemblyStatus.GetLinux().GetNamespaces().GetOptions(); nsOpts != nil {
	// 	return nsOpts.HostNetwork, nil
	// }

	return false, nil
}

// GetAssemblyStatus retrieves the status of the assembly, including the
// information of all containers in the assembly that are visible in Runtime.
func (m *rioGenericRuntimeManager) GetAssemblyStatus(uid riotypes.UID, name, namespace string) (*rioruntime.AssemblyStatus, error) {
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

	sandboxStatuses := make([]*runtimeapi.PodSandboxStatus, len(assemblySandboxIDs))
	assemblyIP := ""
	// for idx, assemblySandboxID := range assemblySandboxIDs {
	// 	assemblySandboxStatus, err := m.runtimeService.PodSandboxStatus(assemblySandboxID)
	// 	if err != nil {
	// 		glog.Errorf("AssemblySandboxStatus of sandbox %q for assembly %q error: %v", assemblySandboxID, assemblyFullName, err)
	// 		return nil, err
	// 	}
	// 	sandboxStatuses[idx] = assemblySandboxStatus
	//
	// 	// Only get assembly IP from latest sandbox
	// 	if idx == 0 && assemblySandboxStatus.State == runtimeapi.PodSandboxState_SANDBOX_READY {
	// 		assemblyIP = m.determineAssemblySandboxIP(namespace, name, assemblySandboxStatus)
	// 	}
	// }

	// Get statuses of all containers visible in the assembly.
	containerStatuses, err := m.getAssemblyContainerStatuses(uid, name, namespace)
	if err != nil {
		glog.Errorf("getAssemblyContainerStatuses for assembly %q failed: %v", assemblyFullName, err)
		return nil, err
	}

	return &rioruntime.AssemblyStatus{
		ID:               uid,
		Name:             name,
		Namespace:        namespace,
		IP:               assemblyIP,
		SandboxStatuses:  sandboxStatuses,
		InstanceStatuses: containerStatuses,
	}, nil
}

// Returns the filesystem path of the assembly's network namespace.
//
// For CRI, container network is handled by the runtime completely and this
// function should never be called.
func (m *rioGenericRuntimeManager) GetNetNS(_ rioruntime.InstanceID) (string, error) {
	return "", fmt.Errorf("not supported")
}

// GarbageCollect removes dead containers using the specified container gc policy.
func (m *rioGenericRuntimeManager) GarbageCollect(gcPolicy rioruntime.ContainerGCPolicy, allSourcesReady bool, evictNonDeletedAssemblys bool) error {
	return m.containerGC.GarbageCollect(gcPolicy, allSourcesReady, evictNonDeletedAssemblys)
}

// GetAssemblyInstanceID gets assembly sandbox ID
func (m *rioGenericRuntimeManager) GetAssemblyInstanceID(assembly *rioruntime.Assembly) (rioruntime.InstanceID, error) {
	formattedAssembly := rioruntime.FormatAssembly(assembly)
	if len(assembly.Sandboxes) == 0 {
		glog.Errorf("No sandboxes are found for assembly %q", formattedAssembly)
		return rioruntime.InstanceID{}, fmt.Errorf("sandboxes for assembly %q not found", formattedAssembly)
	}

	// return sandboxID of the first sandbox since it is the latest one
	return assembly.Sandboxes[0].ID, nil
}

// UpdateAssemblyCIDR is just a passthrough method to update the runtimeConfig of the shim
// with the assemblyCIDR supplied by the nodelet.
func (m *rioGenericRuntimeManager) UpdateAssemblyCIDR(assemblyCIDR string) error {
	// TODO(#35531): do we really want to write a method on this manager for each
	// field of the config?
	glog.Infof("updating runtime config through cri with assemblycidr %v", assemblyCIDR)
	return m.runtimeService.UpdateRuntimeConfig(
		&runtimeapi.RuntimeConfig{
			NetworkConfig: &runtimeapi.NetworkConfig{
			// AssemblyCidr: assemblyCIDR,
			},
		})
}

func (m *rioGenericRuntimeManager) DeployAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {
}

func (m *rioGenericRuntimeManager) DeployService(service *v1.Service, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {
}
