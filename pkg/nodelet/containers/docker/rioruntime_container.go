/*Copyright (c) 2018 Rio Advancement Inc.*/

package docker

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"

	"github.com/armon/circbuf"
	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/qos"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/util/selinux"
	"gitlab.com/rioos/beedi/pkg/util/tail"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

var (
	ErrCreateContainerConfig = errors.New("CreateContainerConfigError")
	ErrCreateContainer       = errors.New("CreateContainerError")
	ErrPostStartHook         = errors.New("PostStartHookError")
)

// recordContainerEvent should be used by the runtime manager for all container related events.
// it has sanity checks to ensure that we do not write events that can abuse our masters.
// in particular, it ensures that a containerID never appears in an event message as that
// is prone to causing a lot of distinct events that do not count well.
// it replaces any reference to a containerID with the containerName which is stable, and is what users know.
func (m *rioGenericRuntimeManager) recordContainerEvent(assembly *v1.Assembly, container *v1.Container, containerID, eventType, reason, message string, args ...interface{}) {
	ref, err := rioruntime.GenerateContainerRef(assembly, container)
	if err != nil {
		glog.Errorf("Can't make a ref to assembly %q, container %v: %v", format.Assembly(assembly), container.Name, err)
		return
	}
	eventMessage := message
	if len(args) > 0 {
		eventMessage = fmt.Sprintf(message, args...)
	}
	// this is a hack, but often the error from the runtime includes the containerID
	// which kills our ability to deduplicate events.  this protection makes a huge
	// difference in the number of unique events
	if containerID != "" {
		eventMessage = strings.Replace(eventMessage, containerID, container.Name, -1)
	}
	m.recorder.Event(events.ToObjectReference(ref), eventType, reason, eventMessage)
}

// startContainer starts a container and returns a message indicates why it is failed on error.
// It starts the container through the following steps:
// * pull the image
// * create the container
// * start the container
// * run the post start lifecycle hooks (if applicable)
func (m *rioGenericRuntimeManager) startContainer(assemblySandboxID string, assemblySandboxConfig *runtimeapi.PodSandboxConfig, config *rioruntime.ContainerConfig, assemblyIP string) (rioruntime.InstanceID, error) {
	rioInstanceID := rioruntime.InstanceID{
		Type: m.runtimeName,
	}

	assembly := config.Assembly()

	container := assembly.ContainerV1()
	// Step 1: pull the image.
	imageRef, msg, err := m.imagePuller.EnsureImageExists(assembly, container, config.Secrets)
	if err != nil {
		return rioInstanceID, fmt.Errorf("%s   :  %v", msg, err)
	}

	// Step 2: create the container.
	ref, err := rioruntime.GenerateContainerRef(assembly, container)
	if err != nil {
		glog.Errorf("Can't make a ref to assembly %q, container %v: %v", format.Assembly(assembly), container.Name, err)
	}
	glog.V(4).Infof("Generating ref for container %s: %#v", container.Name, ref)
	// For a new container, the RestartCount should be 0
	restartCount := 0
	// containerStatus := assemblyStatus.FindInstanceStatusByName(container.Name)
	// if containerStatus != nil {
	// 	restartCount = containerStatus.RestartCount + 1
	// }

	containerConfig, err := m.generateContainerConfig(container, config, restartCount, assemblyIP, imageRef)
	if err != nil {
		m.recordContainerEvent(assembly, container, "", v1.EventTypeWarning, events.FailedToCreateContainer, "Error: %v", grpc.ErrorDesc(err))
		return rioInstanceID, fmt.Errorf("%s   :  %v", grpc.ErrorDesc(err), ErrCreateContainerConfig)
	}

	if containerConfig.Labels == nil {
		containerConfig.Labels = make(map[string]string, 0)
	}
	if len(config.NetworkMap) > 0 {
		containerConfig.Labels[runtimeapi.RioosContainerNetwork] = config.NetworkMap[0].Bridge
		containerConfig.Labels[runtimeapi.RioosCotainerGateway] = config.NetworkMap[0].Gateway
		containerConfig.Labels[runtimeapi.RioosContainerIPAddress] = config.NetworkMap[0].IP
		containerConfig.Labels[runtimeapi.RioosContainerIPPrefixLen] = strconv.Itoa(0)
	}

	containerID, err := m.runtimeService.CreateContainer(assemblySandboxID, containerConfig, assemblySandboxConfig)

	rioInstanceID.ID = containerID

	if err != nil {
		m.recordContainerEvent(assembly, container, containerID, v1.EventTypeWarning, events.FailedToCreateContainer, "Error: %v", grpc.ErrorDesc(err))
		return rioInstanceID, fmt.Errorf("%s   :  %v", grpc.ErrorDesc(err), ErrCreateContainer)
	}
	m.recordContainerEvent(assembly, container, containerID, v1.EventTypeNormal, events.CreatedContainer, "Created container")

	if ref != nil {
		m.containerRefManager.SetRef(rioInstanceID, ref)
	}
	// Step 3: start the container.
	err = m.runtimeService.StartContainer(containerID)
	if err != nil {
		m.recordContainerEvent(assembly, container, containerID, v1.EventTypeWarning, events.FailedToStartContainer, "Error: %v", grpc.ErrorDesc(err))
		return rioInstanceID, fmt.Errorf("%s   :  %v", grpc.ErrorDesc(err), rioruntime.ErrRunContainer)
	}
	m.recordContainerEvent(assembly, container, containerID, v1.EventTypeNormal, events.StartedContainer, "Started container")

	// Symlink container logs to the legacy container log location for cluster logging
	// support.
	// TODO(random-liu): Remove this after cluster logging supports CRI container log path.
	containerMeta := containerConfig.GetMetadata()
	sandboxMeta := assemblySandboxConfig.GetMetadata()
	legacySymlink := legacyLogSymlink(containerID, containerMeta.Name, sandboxMeta.Name,
		sandboxMeta.Namespace)
	containerLog := filepath.Join(assemblySandboxConfig.LogDirectory, containerConfig.LogPath)
	if err := m.osInterface.Symlink(containerLog, legacySymlink); err != nil {
		glog.Errorf("Failed to create legacy symbolic link %q to container %q log %q: %v",
			legacySymlink, containerID, containerLog, err)
	}

	// Step 4: execute the post start hook.
	if container.Lifecycle != nil && container.Lifecycle.PostStart != nil {

		msg, handlerErr := m.runner.Run(rioInstanceID, assembly, container, container.Lifecycle.PostStart)
		if handlerErr != nil {
			m.recordContainerEvent(assembly, container, rioInstanceID.ID, v1.EventTypeWarning, events.FailedPostStartHook, msg)
			if err := m.killContainer(assembly, rioInstanceID, container.Name, "FailedPostStartHook", nil); err != nil {
				glog.Errorf("Failed to kill container %q(id=%q) in assembly %q: %v, %v",
					container.Name, rioInstanceID.String(), format.Assembly(assembly), ErrPostStartHook, err)
			}
			return rioInstanceID, fmt.Errorf("%s   :  %v", msg, ErrPostStartHook)
		}
	}

	return rioInstanceID, nil
}

func (m *rioGenericRuntimeManager) Start(in rioruntime.InstanceID) error {
	// Step 3: start the container.
	if err := m.runtimeService.StartContainer(in.ID); err != nil {
		return fmt.Errorf("%s   :  %v", grpc.ErrorDesc(err), rioruntime.ErrRunContainer)
	}
	return nil
}

func (m *rioGenericRuntimeManager) Reboot(in rioruntime.InstanceID) error {

	return nil
}

func (m *rioGenericRuntimeManager) ForceStop(in rioruntime.InstanceID) error {

	return nil
}

func (m *rioGenericRuntimeManager) Stop(containerID rioruntime.InstanceID) error {
	gracePeriod := minimumGracePeriodInSeconds
	if err := m.runtimeService.StopContainer(containerID.ID, gracePeriod); err != nil {
		glog.Errorf("Container %q termination failed with gracePeriod %d: %v", containerID.String(), gracePeriod, err)
		return err
	} else {
		glog.V(3).Infof("Container %q exited normally", containerID.String())
	}
	return nil
}

func (m *rioGenericRuntimeManager) ResizeContainer(config *rioruntime.ContainerConfig) error {
	containerID := config.InstanceID
	resources := &runtimeapi.LinuxContainerResources{
		CpuPeriod:          config.CpuPeriod,
		CpuQuota:           config.CpuQuota,
		CpuShares:          config.CpuShares,
		MemoryLimitInBytes: (config.MemoryLimitInKBytes * 1024),
	}

	// gracePeriod := int64(minimumGracePeriodInSeconds)
	if err := m.runtimeService.UpdateContainerResources(containerID.ID, resources); err != nil {
		glog.Errorf("Container %q termination failed : %v", containerID.String(), err)
		return err
	} else {
		glog.V(3).Infof("Container %q exited normally", containerID.String())
	}
	return nil
}

// generateContainerConfig generates container config for nodelet runtime v1.
func (m *rioGenericRuntimeManager) generateContainerConfig(container *v1.Container, config *rioruntime.ContainerConfig, restartCount int, assemblyIP, imageRef string) (*runtimeapi.ContainerConfig, error) {
	glog.V(4).Info("*****generateContainerConfig******")
	opts, _, err := m.runtimeHelper.GenerateRunContainerOptions(config.AssemblyFactory, container, assemblyIP)
	if err != nil {
		return nil, err
	}
	assemblyfactory := config.AssemblyFactory
	uid, username, err := m.getImageUser(container.Image)
	if err != nil {
		return nil, err
	}
	if uid != nil {
		// Verify RunAsNonRoot. Non-root verification only supports numeric user.
		if err := verifyRunAsNonRoot(assemblyfactory, container, *uid); err != nil {
			return nil, err
		}
	} else if username != "" {
		glog.Warningf("Non-root verification doesn't support non-numeric user (%s)", username)
	}

	command, args := rioruntime.ExpandContainerCommandAndArgs(container, opts.Envs)
	containerLogsPath := buildContainerLogsPath(container.Name, restartCount)
	restartCountUint32 := uint32(restartCount)
	apiconfig := &runtimeapi.ContainerConfig{
		Metadata: &runtimeapi.ContainerMetadata{
			Name:    container.Name,
			Attempt: restartCountUint32,
		},
		Image:       &runtimeapi.ImageSpec{Image: imageRef},
		Command:     command,
		Args:        args,
		WorkingDir:  container.WorkingDir,
		Labels:      newContainerLabels(container, config),
		Annotations: newContainerAnnotations(container, assemblyfactory, restartCount),
		Devices:     makeDevices(opts),
		Mounts:      m.makeMounts(opts, container),
		LogPath:     containerLogsPath,
		Stdin:       container.Stdin,
		StdinOnce:   container.StdinOnce,
		Tty:         container.TTY,
		Linux:       m.generateLinuxContainerConfig(container, assemblyfactory, uid, username),
	}

	if len(container.Ports) > 0 {
		apiconfig.Labels[v1.CONTAINER_PORT] = strconv.Itoa(int(container.Ports[0].ContainerPort))
		apiconfig.Labels[v1.CONTAINER_HOST_PORT] = strconv.Itoa(int(container.Ports[0].HostPort))
	}

	// set environment variables
	envs := make([]*runtimeapi.KeyValue, len(opts.Envs))
	for idx := range opts.Envs {
		e := opts.Envs[idx]
		envs[idx] = &runtimeapi.KeyValue{
			Key:   e.Name,
			Value: e.Value,
		}
	}
	apiconfig.Envs = envs

	return apiconfig, nil
}

// generateLinuxContainerConfig generates linux container config for nodelet runtime v1.
func (m *rioGenericRuntimeManager) generateLinuxContainerConfig(container *v1.Container, assemblyfactory *v1.AssemblyFactory, uid *int64, username string) *runtimeapi.LinuxContainerConfig {
	lc := &runtimeapi.LinuxContainerConfig{
		Resources:       &runtimeapi.LinuxContainerResources{},
		SecurityContext: m.determineEffectiveSecurityContext(assemblyfactory, container, uid, username),
	}

	// set linux container resources
	var cpuShares int64
	cpuRequest := container.Resources.Requests.Cpu()
	cpuLimit := container.Resources.Limits.Cpu()
	memoryLimit := container.Resources.Limits.Memory().Value()

	// If request is not specified, but limit is, we want request to default to limit.
	// API server does this for new containers, but we repeat this logic in Nodelet
	// for containers running on existing Rioos clusters.
	if cpuRequest.IsZero() && !cpuLimit.IsZero() {
		cpuShares = milliCPUToShares(cpuLimit.MilliValue())
	} else {
		// if cpuRequest.Amount is nil, then milliCPUToShares will return the minimal number
		// of CPU shares.
		cpuShares = milliCPUToShares(cpuRequest.MilliValue())
	}
	lc.Resources.CpuShares = cpuShares
	if memoryLimit != 0 {
		lc.Resources.MemoryLimitInBytes = memoryLimit
	}

	machineLimit := int64(m.machineInfo.MemoryCapacity)
	if memoryLimit != 0 {
		oomScoreAdj := int64(qos.GetContainerOOMScoreAdjust(assemblyfactory, container,
			machineLimit))
		// Set OOM score of the container based on qos policy. Processes in lower-priority assemblys should
		// be killed first if the system runs out of memory.
		lc.Resources.OomScoreAdj = oomScoreAdj
	}

	if m.cpuCFSQuota {
		// if cpuLimit.Amount is nil, then the appropriate default value is returned
		// to allow full usage of cpu resource.
		cpuQuota, cpuPeriod := milliCPUToQuota(cpuLimit.MilliValue())
		lc.Resources.CpuQuota = cpuQuota
		lc.Resources.CpuPeriod = cpuPeriod
	}

	return lc
}

// makeDevices generates container devices for nodelet runtime v1.
func makeDevices(opts *rioruntime.RunContainerOptions) []*runtimeapi.Device {
	devices := make([]*runtimeapi.Device, len(opts.Devices))

	for idx := range opts.Devices {
		device := opts.Devices[idx]
		devices[idx] = &runtimeapi.Device{
			HostPath:      device.PathOnHost,
			ContainerPath: device.PathInContainer,
			Permissions:   device.Permissions,
		}
	}

	return devices
}

// makeMounts generates container volume mounts for nodelet runtime v1.
func (m *rioGenericRuntimeManager) makeMounts(opts *rioruntime.RunContainerOptions, container *v1.Container) []*runtimeapi.Mount {
	volumeMounts := []*runtimeapi.Mount{}

	for idx := range opts.Mounts {
		v := opts.Mounts[idx]
		selinuxRelabel := v.SELinuxRelabel && selinux.SELinuxEnabled()
		mount := &runtimeapi.Mount{
			HostPath:       v.HostPath,
			ContainerPath:  v.ContainerPath,
			Readonly:       v.ReadOnly,
			SelinuxRelabel: selinuxRelabel,
		}

		volumeMounts = append(volumeMounts, mount)
	}

	// The reason we create and mount the log file in here (not in nodelet) is because
	// the file's location depends on the ID of the container, and we need to create and
	// mount the file before actually starting the container.
	if opts.AssemblyContainerDir != "" && len(container.TerminationMessagePath) != 0 {
		// Because the AssemblyContainerDir contains assembly uid and container name which is unique enough,
		// here we just add a random id to make the path unique for different instances
		// of the same container.
		cid := makeUID()
		containerLogPath := filepath.Join(opts.AssemblyContainerDir, cid)
		fs, err := m.osInterface.Create(containerLogPath)
		if err != nil {
			utilruntime.HandleError(fmt.Errorf("error on creating termination-log file %q: %v", containerLogPath, err))
		} else {
			fs.Close()

			// Chmod is needed because ioutil.WriteFile() ends up calling
			// open(2) to create the file, so the final mode used is "mode &
			// ~umask". But we want to make sure the specified mode is used
			// in the file no matter what the umask is.
			if err := m.osInterface.Chmod(containerLogPath, 0666); err != nil {
				utilruntime.HandleError(fmt.Errorf("unable to set termination-log file permissions %q: %v", containerLogPath, err))
			}

			selinuxRelabel := selinux.SELinuxEnabled()
			volumeMounts = append(volumeMounts, &runtimeapi.Mount{
				HostPath:       containerLogPath,
				ContainerPath:  container.TerminationMessagePath,
				SelinuxRelabel: selinuxRelabel,
			})
		}
	}

	return volumeMounts
}

// getNodeletContainers lists containers managed by nodelet.
// The boolean parameter specifies whether returns all containers including
// those already exited and dead containers (used for garbage collection).
func (m *rioGenericRuntimeManager) getNodeletContainers(allContainers bool) ([]*runtimeapi.Container, error) {
	filter := &runtimeapi.ContainerFilter{}
	if !allContainers {
		runningState := runtimeapi.ContainerState_CONTAINER_RUNNING
		filter.State = &runtimeapi.ContainerStateValue{
			State: runningState,
		}
	}

	containers, err := m.getContainersHelper(filter)
	if err != nil {
		glog.Errorf("getNodeletContainers failed: %v", err)
		return nil, err
	}

	return containers, nil
}

// getContainers lists containers by filter.
func (m *rioGenericRuntimeManager) getContainersHelper(filter *runtimeapi.ContainerFilter) ([]*runtimeapi.Container, error) {
	resp, err := m.runtimeService.ListContainers(filter)
	if err != nil {
		return nil, err
	}

	return resp, err
}

// makeUID returns a randomly generated string.
func makeUID() string {
	return fmt.Sprintf("%08x", rand.Uint32())
}

// getTerminationMessage looks on the filesystem for the provided termination message path, returning a limited
// amount of those bytes, or returns true if the logs should be checked.
func getTerminationMessage(status *runtimeapi.ContainerStatus, terminationMessagePath string, fallbackToLogs bool) (string, bool) {
	if len(terminationMessagePath) != 0 {
		for _, mount := range status.Mounts {
			if mount.ContainerPath != terminationMessagePath {
				continue
			}
			path := mount.HostPath
			data, _, err := tail.ReadAtMost(path, rioruntime.MaxContainerTerminationMessageLength)
			if err != nil {
				return fmt.Sprintf("Error on reading termination log %s: %v", path, err), false
			}
			if !fallbackToLogs || len(data) != 0 {
				return string(data), false
			}
		}
	}
	return "", fallbackToLogs
}

// readLastStringFromContainerLogs attempts to read up to the max log length from the end of the CRI log represented
// by path. It reads up to max log lines.
func (m *rioGenericRuntimeManager) readLastStringFromContainerLogs(path string) string {
	value := int64(rioruntime.MaxContainerTerminationMessageLogLines)
	buf, _ := circbuf.NewBuffer(rioruntime.MaxContainerTerminationMessageLogLength)
	if err := m.ReadLogs(path, "", &v1.AssemblyLogOptions{TailLines: &value}, buf, buf); err != nil {
		return fmt.Sprintf("Error on reading termination message from logs: %v", err)
	}
	return buf.String()
}

// getAssemblyContainerStatuses gets all containers' statuses for the assembly.
func (m *rioGenericRuntimeManager) getAssemblyContainerStatuses(uid string, name, namespace string) ([]*rioruntime.InstanceStatus, error) {
	// Select all containers of the given assembly.
	containers, err := m.runtimeService.ListContainers(&runtimeapi.ContainerFilter{
		LabelSelector: map[string]string{types.RioosAssemblyUIDLabel: string(uid)},
	})
	if err != nil {
		glog.Errorf("ListContainers error: %v", err)
		return nil, err
	}

	statuses := make([]*rioruntime.InstanceStatus, len(containers))
	// TODO: optimization: set maximum number of containers per container name to examine.
	for i, c := range containers {
		status, err := m.runtimeService.ContainerStatus(c.Id)
		if err != nil {
			glog.Errorf("ContainerStatus for %s error: %v", c.Id, err)
			return nil, err
		}
		cStatus := toRioContainerStatus(status, m.runtimeName)
		if status.State == runtimeapi.ContainerState_CONTAINER_EXITED {
			// Populate the termination message if needed.
			annotatedInfo := getContainerInfoFromAnnotations(status.Annotations)
			labeledInfo := getContainerInfoFromLabels(status.Labels)
			fallbackToLogs := annotatedInfo.TerminationMessagePolicy == v1.TerminationMessageFallbackToLogsOnError && (cStatus.ExitCode != 0 || cStatus.Reason == "OOMKilled")
			tMessage, checkLogs := getTerminationMessage(status, annotatedInfo.TerminationMessagePath, fallbackToLogs)
			if checkLogs {
				path := buildFullContainerLogsPath(uid, labeledInfo.ContainerName, annotatedInfo.RestartCount)
				tMessage = m.readLastStringFromContainerLogs(path)
			}
			// Use the termination message written by the application is not empty
			if len(tMessage) != 0 {
				cStatus.Message = tMessage
			}
		}
		statuses[i] = cStatus
	}

	sort.Sort(containerStatusByCreated(statuses))
	return statuses, nil
}

func toRioContainerStatus(status *runtimeapi.ContainerStatus, runtimeName string) *rioruntime.InstanceStatus {
	annotatedInfo := getContainerInfoFromAnnotations(status.Annotations)
	labeledInfo := getContainerInfoFromLabels(status.Labels)
	cStatus := &rioruntime.InstanceStatus{
		ID: rioruntime.InstanceID{
			Type: runtimeName,
			ID:   status.Id,
		},
		Name:         labeledInfo.ContainerName,
		Image:        status.Image.Image,
		ImageID:      status.ImageRef,
		Hash:         annotatedInfo.Hash,
		RestartCount: annotatedInfo.RestartCount,
		State:        toRioContainerState(status.State),
		CreatedAt:    time.Unix(0, status.CreatedAt),
	}

	if status.State != runtimeapi.ContainerState_CONTAINER_CREATED {
		// If container is not in the created state, we have tried and
		// started the container. Set the StartedAt time.
		cStatus.StartedAt = time.Unix(0, status.StartedAt)
	}
	if status.State == runtimeapi.ContainerState_CONTAINER_EXITED {
		cStatus.Reason = status.Reason
		cStatus.Message = status.Message
		cStatus.ExitCode = int(status.ExitCode)
		cStatus.FinishedAt = time.Unix(0, status.FinishedAt)
	}
	return cStatus
}

// executePreStopHook runs the pre-stop lifecycle hooks if applicable and returns the duration it takes.
func (m *rioGenericRuntimeManager) executePreStopHook(assembly *v1.Assembly, containerID rioruntime.InstanceID, containerSpec *v1.Container, gracePeriod int64) int64 {
	glog.V(3).Infof("Running preStop hook for container %q", containerID.String())

	start := metav1.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer utilruntime.HandleCrash()
		if msg, err := m.runner.Run(containerID, assembly, containerSpec, containerSpec.Lifecycle.PreStop); err != nil {
			glog.Errorf("preStop hook for container %q failed: %v", containerSpec.Name, err)
			m.recordContainerEvent(assembly, containerSpec, containerID.ID, v1.EventTypeWarning, events.FailedPreStopHook, msg)
		}
	}()

	select {
	case <-time.After(time.Duration(gracePeriod) * time.Second):
		glog.V(2).Infof("preStop hook for container %q did not complete in %d seconds", containerID, gracePeriod)
	case <-done:
		glog.V(3).Infof("preStop hook for container %q completed", containerID)
	}

	return int64(metav1.Now().Sub(start.Time).Seconds())
}

// restoreSpecsFromContainerLabels restores all information needed for killing a container. In some
// case we may not have assembly and container spec when killing a container, e.g. assembly is deleted during
// nodelet restart.
// To solve this problem, we've already written necessary information into container labels. Here we
// just need to retrieve them from container labels and restore the specs.
// TODO(random-liu): Add a node e2e test to test this behaviour.
// TODO(random-liu): Change the lifecycle handler to just accept information needed, so that we can
// just pass the needed function not create the fake object.
func (m *rioGenericRuntimeManager) restoreSpecsFromContainerLabels(containerID rioruntime.InstanceID) (*v1.Assembly, *v1.Container, error) {
	var assembly *v1.Assembly
	var container *v1.Container
	s, err := m.runtimeService.ContainerStatus(containerID.ID)
	if err != nil {
		return nil, nil, err
	}

	l := getContainerInfoFromLabels(s.Labels)
	a := getContainerInfoFromAnnotations(s.Annotations)
	// Notice that the followings are not full spec. The container killing code should not use
	// un-restored fields.
	assembly = &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:                        l.AssemblyUID,
			Name:                       l.AssemblyName,
			Namespace:                  l.AssemblyNamespace,
			DeletionGracePeriodSeconds: a.AssemblyDeletionGracePeriod,
		},
		Spec: &v1.AssemblySpec{
			// TerminationGracePeriodSeconds: a.AssemblyTerminationGracePeriod,
		},
	}
	container = &v1.Container{
		Name:  l.ContainerName,
		Ports: a.ContainerPorts,
		TerminationMessagePath: a.TerminationMessagePath,
	}
	if a.PreStopHandler != nil {
		container.Lifecycle = &v1.Lifecycle{
			PreStop: a.PreStopHandler,
		}
	}
	return assembly, container, nil
}

// killContainer kills a container through the following steps:
// * Run the pre-stop lifecycle hooks (if applicable).
// * Stop the container.
func (m *rioGenericRuntimeManager) killContainer(assembly *v1.Assembly, containerID rioruntime.InstanceID, containerName string, reason string, gracePeriodOverride *int64) error {
	var containerSpec *v1.Container
	if assembly != nil {
		if containerSpec = rioruntime.GetContainerSpec(assembly, containerName); containerSpec == nil {
			return fmt.Errorf("failed to get containerSpec %q(id=%q) in assembly %q when killing container for reason %q",
				containerName, containerID.String(), format.Assembly(assembly), reason)
		}
	} else {
		// // Restore necessary information if one of the specs is nil.
		// restoredAssembly, restoredContainer, err := m.restoreSpecsFromContainerLabels(containerID)
		// if err != nil {
		// 	return err
		// }
		// assembly, containerSpec = restoredAssembly, restoredContainer
	}

	// // From this point , assembly and container must be non-nil.
	gracePeriod := minimumGracePeriodInSeconds
	// switch {
	// case assembly.DeletionGracePeriodSeconds != nil:
	// 	gracePeriod = *assembly.DeletionGracePeriodSeconds
	// case assembly. Spec.TerminationGracePeriodSeconds != nil:
	// 	gracePeriod = *assembly. Spec.TerminationGracePeriodSeconds
	// }

	glog.V(2).Infof("Killing container %q with %d second grace period", containerID.String(), gracePeriod)

	// // Run the pre-stop lifecycle hooks if applicable.
	// if containerSpec.Lifecycle != nil && containerSpec.Lifecycle.PreStop != nil {
	// 	gracePeriod = gracePeriod - m.executePreStopHook(assembly, containerID, containerSpec, gracePeriod)
	// }
	// // always give containers a minimal shutdown window to avoid unnecessary SIGKILLs
	// if gracePeriod < minimumGracePeriodInSeconds {
	// 	gracePeriod = minimumGracePeriodInSeconds
	// }
	// if gracePeriodOverride != nil {
	// 	gracePeriod = *gracePeriodOverride
	// 	glog.V(3).Infof("Killing container %q, but using %d second grace period override", containerID, gracePeriod)
	// }

	err := m.runtimeService.StopContainer(containerID.ID, gracePeriod)
	if err != nil {
		glog.Errorf("Container %q termination failed with gracePeriod %d: %v", containerID.String(), gracePeriod, err)
	} else {
		glog.V(3).Infof("Container %q exited normally", containerID.String())
	}

	message := fmt.Sprintf("Killing container with id %s", containerID.String())
	if reason != "" {
		message = fmt.Sprint(message, ":", reason)
	}
	m.recordContainerEvent(assembly, containerSpec, containerID.ID, v1.EventTypeNormal, events.KillingContainer, message)
	m.containerRefManager.ClearRef(containerID)

	return err
}

// killContainersWithSyncResult kills all assembly's containers with sync results.
func (m *rioGenericRuntimeManager) killContainersWithSyncResult(assembly *v1.Assembly, runningAssembly rioruntime.Assembly, gracePeriodOverride *int64) (syncResults []*rioruntime.SyncResult) {
	containerResults := make(chan *rioruntime.SyncResult, len(runningAssembly.Containers))
	wg := sync.WaitGroup{}

	wg.Add(len(runningAssembly.Containers))
	for _, container := range runningAssembly.Containers {
		go func(container *rioruntime.Container) {
			defer utilruntime.HandleCrash()
			defer wg.Done()

			killContainerResult := rioruntime.NewSyncResult(rioruntime.KillContainer, container.Name)
			if err := m.killContainer(assembly, container.ID, container.Name, "Need to kill Assembly", gracePeriodOverride); err != nil {
				killContainerResult.Fail(rioruntime.ErrKillContainer, err.Error())
			}
			containerResults <- killContainerResult
		}(container)
	}
	wg.Wait()
	close(containerResults)

	for containerResult := range containerResults {
		syncResults = append(syncResults, containerResult)
	}
	return
}

// pruneInitContainers ensures that before we begin creating init containers, we have reduced the number
// of outstanding init containers still present. This reduces load on the container garbage collector
// by only preserving the most recent terminated init container.
func (m *rioGenericRuntimeManager) pruneInitContainersBeforeStart(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus, initContainersToKeep map[rioruntime.InstanceID]int) {
	// // only the last execution of each init container should be preserved, and only preserve it if it is in the
	// // list of init containers to keep.
	// initContainerNames := sets.NewString()
	// for _, container := range assembly. Spec.InitContainers {
	// 	initContainerNames.Insert(container.Name)
	// }
	// for name := range initContainerNames {
	// 	count := 0
	// 	for _, status := range assemblyStatus.InstanceStatuses {
	// 		if status.Name != name || !initContainerNames.Has(status.Name) || status.State != rioruntime.ContainerStateExited {
	// 			continue
	// 		}
	// 		count++
	// 		// keep the first init container for this name
	// 		if count == 1 {
	// 			continue
	// 		}
	// 		// if there is a reason to preserve the older container, do so
	// 		if _, ok := initContainersToKeep[status.ID]; ok {
	// 			continue
	// 		}
	//
	// 		// prune all other init containers that match this container name
	// 		glog.V(4).Infof("Removing init container %q instance %q %d", status.Name, status.ID.ID, count)
	// 		if err := m.runtimeService.RemoveContainer(status.ID.ID); err != nil {
	// 			utilruntime.HandleError(fmt.Errorf("failed to remove assembly init container %q: %v; Skipping assembly %q", status.Name, err, format.Assembly(assembly)))
	// 			continue
	// 		}
	//
	// 		// remove any references to this container
	// 		if _, ok := m.containerRefManager.GetRef(status.ID); ok {
	// 			m.containerRefManager.ClearRef(status.ID)
	// 		} else {
	// 			glog.Warningf("No ref for container %q", status.ID)
	// 		}
	// 	}
	// }
}

// findNextInitContainerToRun returns the status of the last failed container, the
// next init container to start, or done if there are no further init containers.
// Status is only returned if an init container is failed, in which case next will
// point to the current container.
func findNextInitContainerToRun(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus) (status *rioruntime.InstanceStatus, next *v1.Container, done bool) {
	// if len(assembly. Spec.InitContainers) == 0 {
	// 	return nil, nil, true
	// }
	//
	// // If there are failed containers, return the status of the last failed one.
	// for i := len(assembly. Spec.InitContainers) - 1; i >= 0; i-- {
	// 	container := &assembly. Spec.InitContainers[i]
	// 	status := assemblyStatus.FindInstanceStatusByName(container.Name)
	// 	if status != nil && isContainerFailed(status) {
	// 		return status, container, false
	// 	}
	// }
	//
	// // There are no failed containers now.
	// for i := len(assembly. Spec.InitContainers) - 1; i >= 0; i-- {
	// 	container := &assembly. Spec.InitContainers[i]
	// 	status := assemblyStatus.FindInstanceStatusByName(container.Name)
	// 	if status == nil {
	// 		continue
	// 	}
	//
	// 	// container is still running, return not done.
	// 	if status.State == rioruntime.ContainerStateRunning {
	// 		return nil, nil, false
	// 	}
	//
	// 	if status.State == rioruntime.ContainerStateExited {
	// 		// all init containers successful
	// 		if i == (len(assembly. Spec.InitContainers) - 1) {
	// 			return nil, nil, true
	// 		}
	//
	// 		// all containers up to i successful, go to i+1
	// 		return nil, &assembly. Spec.InitContainers[i+1], false
	// 	}
	// }
	//
	// return nil, &assembly. Spec.InitContainers[0], false
	return nil, &v1.Container{}, false
}

// GetContainerLogs returns logs of a specific container.
func (m *rioGenericRuntimeManager) GetContainerLogs(assembly *v1.Assembly, containerID rioruntime.InstanceID, logOptions *v1.AssemblyLogOptions, stdout, stderr io.Writer) (err error) {
	status, err := m.runtimeService.ContainerStatus(containerID.ID)
	if err != nil {
		return fmt.Errorf("failed to get container status %q: %v", containerID, err)
	}
	labeledInfo := getContainerInfoFromLabels(status.Labels)
	annotatedInfo := getContainerInfoFromAnnotations(status.Annotations)
	path := buildFullContainerLogsPath(assembly.UID, labeledInfo.ContainerName, annotatedInfo.RestartCount)
	return m.ReadLogs(path, containerID.ID, logOptions, stdout, stderr)
}

// GetExec gets the endpoint the runtime will serve the exec request from.
func (m *rioGenericRuntimeManager) GetExec(id rioruntime.InstanceID, cmd []string, stdin, stdout, stderr, tty bool) (*url.URL, error) {
	req := &runtimeapi.ExecRequest{
		ContainerId: id.ID,
		Cmd:         cmd,
		Tty:         tty,
		Stdin:       stdin,
	}
	resp, err := m.runtimeService.Exec(req)
	if err != nil {
		return nil, err
	}

	return url.Parse(resp.Url)
}

// GetAttach gets the endpoint the runtime will serve the attach request from.
func (m *rioGenericRuntimeManager) GetAttach(id rioruntime.InstanceID, stdin, stdout, stderr, tty bool) (*url.URL, error) {
	req := &runtimeapi.AttachRequest{
		ContainerId: id.ID,
		Stdin:       stdin,
		Tty:         tty,
	}
	resp, err := m.runtimeService.Attach(req)
	if err != nil {
		return nil, err
	}
	return url.Parse(resp.Url)
}

// RunInContainer synchronously executes the command in the container, and returns the output.
func (m *rioGenericRuntimeManager) RunInContainer(id rioruntime.InstanceID, cmd []string, timeout time.Duration) ([]byte, error) {
	stdout, stderr, err := m.runtimeService.ExecSync(id.ID, cmd, 0)
	// NOTE(timstclair): This does not correctly interleave stdout & stderr, but should be sufficient
	// for logging purposes. A combined output option will need to be added to the ExecSyncRequest
	// if more precise output ordering is ever required.
	return append(stdout, stderr...), err
}

// removeContainer removes the container and the container logs.
// Notice that we remove the container logs first, so that container will not be removed if
// container logs are failed to be removed, and nodelet will retry this later. This guarantees
// that container logs to be removed with the container.
// Notice that we assume that the container should only be removed in non-running state, and
// it will not write container logs anymore in that state.
func (m *rioGenericRuntimeManager) removeContainer(containerID string) error {
	glog.V(4).Infof("Removing container %q", containerID)
	// Remove the container log.
	// TODO: Separate log and container lifecycle management.
	if err := m.removeContainerLog(containerID); err != nil {
		return err
	}
	// Remove the container.
	return m.runtimeService.RemoveContainer(containerID)
}

// removeContainerLog removes the container log.
func (m *rioGenericRuntimeManager) removeContainerLog(containerID string) error {
	// Remove the container log.
	status, err := m.runtimeService.ContainerStatus(containerID)
	if err != nil {
		return fmt.Errorf("failed to get container status %q: %v", containerID, err)
	}
	labeledInfo := getContainerInfoFromLabels(status.Labels)
	annotatedInfo := getContainerInfoFromAnnotations(status.Annotations)
	path := buildFullContainerLogsPath(labeledInfo.AssemblyUID, labeledInfo.ContainerName, annotatedInfo.RestartCount)
	if err := m.osInterface.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove container %q log %q: %v", containerID, path, err)
	}

	// Remove the legacy container log symlink.
	// TODO(random-liu): Remove this after cluster logging supports CRI container log path.
	legacySymlink := legacyLogSymlink(containerID, labeledInfo.ContainerName, labeledInfo.AssemblyName,
		labeledInfo.AssemblyNamespace)
	if err := m.osInterface.Remove(legacySymlink); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove container %q log legacy symbolic link %q: %v",
			containerID, legacySymlink, err)
	}
	return nil
}

// DeleteContainer removes a container.
func (m *rioGenericRuntimeManager) DeleteContainer(containerID rioruntime.InstanceID) error {
	return m.removeContainer(containerID.ID)
}
