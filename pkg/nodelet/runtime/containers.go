/* Copyright 2015 The Rioos Authors. */

package runtime

import (
	"fmt"
	"io"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	// rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

type Version interface {
	// Compare compares two versions of the runtime. On success it returns -1
	// if the version is less than the other, 1 if it is greater than the other,
	// or 0 if they are equal.
	Compare(other string) (int, error)
	// String returns a string that represents the version.
	String() string
}

// ImageStats contains statistics about all the images currently available.
type ImageStats struct {
	// Total amount of storage consumed by existing images.
	TotalStorageBytes uint64
}

// Runtime interface defines the interfaces that should be implemented
// by a container runtime.
// Thread safety is required from implementations of this interface.
type ContainerRuntime interface {
	Runtime

	GetAssemblys(all bool) ([]*Assembly, error)
	// GarbageCollect removes dead containers using the specified container gc policy
	// If allSourcesReady is not true, it means that nodelet doesn't have the
	// complete list of assemblys from all avialble sources (e.g., apiserver, http,
	// file). In this case, garbage collector should refrain itself from aggressive
	// behavior such as removing all containers of unrecognized assemblys (yet).
	// If evictNonDeletedAssemblys is set to true, containers and sandboxes belonging to assemblys
	// that are terminated, but not deleted will be evicted.  Otherwise, only deleted assemblys will be GC'd.
	// TODO: Revisit this method and make it cleaner.
	GarbageCollect(gcPolicy ContainerGCPolicy, allSourcesReady bool, evictNonDeletedAssemblys bool) error

	CreateContainer(config *ContainerConfig, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (InstanceID, error)
	// KillAssembly kills all the containers of a assembly. Assembly may be nil, running assembly must not be.
	// TODO(random-liu): Return AssemblySyncResult in KillAssembly.
	// gracePeriodOverride if specified allows the caller to override the assembly default grace period.
	// only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
	// it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
	KillAssembly(assembly *v1.Assembly, runningAssembly Assembly, gracePeriodOverride *int64) error
	// GetAssemblyStatus retrieves the status of the assembly, including the
	// information of all containers in the assembly that are visble in Runtime.
	GetAssemblyStatus(uid types.UID, name, namespace string) (*AssemblyStatus, error)
	// Returns the filesystem path of the assembly's network namespace; if the
	// runtime does not handle namespace creation itself, or cannot return
	// the network namespace path, it should return an error.
	// TODO: Change InstanceID to a Assembly ID since the namespace is shared
	// by all containers in the assembly.
	GetNetNS(containerID InstanceID) (string, error)
	// Returns the container ID that represents the Assembly, as passed to network
	// plugins. For example, if the runtime uses an infra container, returns
	// the infra container's InstanceID.
	// TODO: Change InstanceID to a Assembly ID, see GetNetNS()
	GetAssemblyInstanceID(*Assembly) (InstanceID, error)
	// TODO(vmarmol): Unify assembly and containerID args.
	// GetContainerLogs returns logs of a specific container. By
	// default, it returns a snapshot of the container log. Set 'follow' to true to
	// stream the log. Set 'follow' to false and specify the number of lines (e.g.
	// "100" or "all") to tail the log.
	GetContainerLogs(assembly *v1.Assembly, containerID InstanceID, logOptions *v1.AssemblyLogOptions, stdout, stderr io.Writer) (err error)
	// Delete a container. If the container is still running, an error is returned.
	DeleteContainer(containerID InstanceID) error
	// UpdateAssemblyCIDR sends a new assemblyCIDR to the runtime.
	// This method just proxies a new runtimeConfig with the updated
	// CIDR value down to the runtime shim.
	UpdateAssemblyCIDR(assemblyCIDR string) error
}

// DirectStreamingRuntime is the interface implemented by runtimes for which the streaming calls
// (exec/attach/port-forward) should be served directly by the Nodelet.
type DirectStreamingRuntime interface {
	// Runs the command in the container of the specified assembly using nsenter.
	// Attaches the processes stdin, stdout, and stderr. Optionally uses a
	// tty.
	ExecInContainer(containerID InstanceID, cmd []string, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error
	// Forward the specified port from the specified assembly to the stream.
	PortForward(assembly *Assembly, port int32, stream io.ReadWriteCloser) error
	// ContainerAttach encapsulates the attaching to containers for testability
	ContainerAttacher
}

// IndirectStreamingRuntime is the interface implemented by runtimes that handle the serving of the
// streaming calls (exec/attach/port-forward) themselves. In this case, Nodelet should redirect to
// the runtime server.
type IndirectStreamingRuntime interface {
	GetExec(id InstanceID, cmd []string, stdin, stdout, stderr, tty bool) (*url.URL, error)
	GetAttach(id InstanceID, stdin, stdout, stderr, tty bool) (*url.URL, error)
	GetPortForward(assemblyName, assemblyNamespace string, assemblyUID types.UID, ports []int32) (*url.URL, error)
}

type ContainerAttacher interface {
	AttachContainer(id InstanceID, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) (err error)
}

type ContainerCommandRunner interface {
	// RunInContainer synchronously executes the command in the container, and returns the output.
	// If the command completes with a non-0 exit code, a pkg/util/exec.ExitError will be returned.
	RunInContainer(id InstanceID, cmd []string, timeout time.Duration) ([]byte, error)
}

// Assembly is a group of containers.
type Assembly struct {
	// The ID of the assembly, which can be used to retrieve a particular assembly
	// from the assembly list returned by GetAssemblys().
	ID types.UID
	// The name and namespace of the assembly, which is readable by human.
	Name      string
	Namespace string
	// List of containers that belongs to this assembly. It may contain only
	// running containers, or mixed with dead ones (when GetAssemblys(true)).
	Containers []*Container
	// List of sandboxes associated with this assembly. The sandboxes are converted
	// to Container temporariliy to avoid substantial changes to other
	// components. This is only populated by rioruntime.
	// TODO: use the runtimeApi.AssemblySandbox type directly.
	Sandboxes []*Container
}

// AssemblyPair contains both runtime#Assembly and api#Assembly
type AssemblyPair struct {
	// APIAssembly is the v1.Assembly
	APIAssembly *v1.Assembly
	// RunningAssembly is the assembly defined in pkg/nodelet/container/runtime#Assembly
	RunningAssembly *Assembly
}

// InstanceID is a type that identifies a container.
type InstanceID struct {
	// The type of the container runtime. e.g. 'virtualmachin:libvirt', 'container:docker', 'container:rkt'.
	Type string
	// The identification of the container, this is comsumable by
	// the underlying container runtime. (Note that the container
	// runtime interface still takes the whole struct as input).
	ID string
}

func BuildInstanceID(typ, ID string) InstanceID {
	return InstanceID{Type: typ, ID: ID}
}

// Convenience method for creating a InstanceID from an ID string.
func ParseInstanceID(containerID string) InstanceID {
	var id InstanceID
	if err := id.ParseString(containerID); err != nil {
		glog.Error(err)
	}
	return id
}

func (c *InstanceID) String() string {
	return fmt.Sprintf("%s://%s", c.Type, c.ID)
}

func (c *InstanceID) IsEmpty() bool {
	return *c == InstanceID{}
}

func (c *InstanceID) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", c.String())), nil
}

func (c *InstanceID) UnmarshalJSON(data []byte) error {
	return c.ParseString(string(data))
}

func (c *InstanceID) ParseString(data string) error {
	// Trim the quotes and split the type and ID.
	parts := strings.Split(strings.Trim(data, "\""), "://")
	if len(parts) != 2 {
		return fmt.Errorf("invalid container ID: %q", data)
	}
	c.Type, c.ID = parts[0], parts[1]
	return nil
}

// DockerID is an ID of docker container. It is a type to make it clear when we're working with docker container Ids
type DockerID string

func (id DockerID) InstanceID() InstanceID {
	return InstanceID{
		Type: "container:docker",
		ID:   string(id),
	}
}

// VirtualMachineID is an ID of libvirt virtualmachine. It is a type to make it clear when we're working with libvirt VM Ids
type VirtualMachineID string

func (id VirtualMachineID) InstanceID() InstanceID {
	return InstanceID{
		Type: "virtualmachine:libvirt",
		ID:   string(id),
	}
}

type InstanceState string

const (
	InstanceStateCreated InstanceState = "created"
	InstanceStateRunning InstanceState = "running"
	InstanceStateExited  InstanceState = "exited"
	// This unknown encompasses all the states that we currently don't care.
	InstanceStateUnknown  InstanceState = "unknown"

	ContainerStateCreated InstanceState = "created"
	ContainerStateRunning InstanceState = "running"
	ContainerStateExited  InstanceState = "exited"
	// This unknown encompasses all the states that we currently don't care.
	ContainerStateUnknown InstanceState = "unknown"
)

// Container provides the runtime information for a container, such as ID, hash,
// state of the container.
type Container struct {
	// The ID of the container, used by the container runtime to identify
	// a container.
	ID InstanceID
	// The name of the container, which should be the same as specified by
	// v1.Container.
	Name string
	// The image name of the container, this also includes the tag of the image,
	// the expected form is "NAME:TAG".
	Image string
	// The id of the image used by the container.
	ImageID string
	// Hash of the container, used for comparison. Optional for containers
	// not managed by nodelet.
	Hash uint64
	// State is the state of the container.
	State InstanceState
}

// AssemblyStatus represents the status of the assembly and its containers.
// v1.AssemblyStatus can be derived from examining AssemblyStatus and v1.Assembly.
type AssemblyStatus struct {
	// ID of the assembly.
	ID types.UID
	// Name of the assembly.
	Name string
	// Namspace of the assembly.
	Namespace string
	// IP of the assembly.
	IP string
	// Status of containers in the assembly.
	InstanceStatuses []*InstanceStatus
	// Status of the assembly sandbox.
	// Only for rioruntime now, other runtime may keep it nil.
	SandboxStatuses []*runtimeapi.PodSandboxStatus
}

// InstanceStatus represents the status of a container.
type InstanceStatus struct {
	// ID of the container.
	ID InstanceID
	// Name of the container.
	Name string
	// Status of the container.
	State InstanceState
	// Creation time of the container.
	CreatedAt time.Time
	// Start time of the container.
	StartedAt time.Time
	// Finish time of the container.
	FinishedAt time.Time
	// Exit code of the container.
	ExitCode int
	// Name of the image, this also includes the tag of the image,
	// the expected form is "NAME:TAG".
	Image string
	// ID of the image.
	ImageID string
	// Hash of the container, used for comparison.
	Hash uint64
	// Number of times that the container has been restarted.
	RestartCount int
	// A string explains why container is in such a status.
	Reason string
	// Message written by the container before exiting (stored in
	// TerminationMessagePath).
	Message string
}

// FindInstanceStatusByName returns container status in the assembly status with the given name.
// When there are multiple containers' statuses with the same name, the first match will be returned.
func (assemblyStatus *AssemblyStatus) FindInstanceStatusByName(containerName string) *InstanceStatus {
	for _, containerStatus := range assemblyStatus.InstanceStatuses {
		if containerStatus.Name == containerName {
			return containerStatus
		}
	}
	return nil
}

// Get container status of all the running containers in a assembly
func (assemblyStatus *AssemblyStatus) GetRunningInstanceStatuses() []*InstanceStatus {
	runningInstanceStatuses := []*InstanceStatus{}
	for _, containerStatus := range assemblyStatus.InstanceStatuses {
		if containerStatus.State == InstanceStateRunning {
			runningInstanceStatuses = append(runningInstanceStatuses, containerStatus)
		}
	}
	return runningInstanceStatuses
}

// Basic information about a container image.
type Image struct {
	// ID of the image.
	ID string
	// Other names by which this image is known.
	RepoTags []string
	// Digests by which this image is known.
	RepoDigests []string
	// The size of the image in bytes.
	Size int64
}

type EnvVar struct {
	Name  string
	Value string
}

type Mount struct {
	// Name of the volume mount.
	// TODO(yifan): Remove this field, as this is not representing the unique name of the mount,
	// but the volume name only.
	Name string
	// Path of the mount within the container.
	ContainerPath string
	// Path of the mount on the host.
	HostPath string
	// Whether the mount is read-only.
	ReadOnly bool
	// Whether the mount needs SELinux relabeling
	SELinuxRelabel bool
}

type PortMapping struct {
	// Name of the port mapping
	Name string
	// Protocol of the port mapping.
	Protocol v1.Protocol
	// The port number within the container.
	ContainerPort int
	// The port number on the host.
	HostPort int
	// The host IP.
	HostIP string
}

type DeviceInfo struct {
	// Path on host for mapping
	PathOnHost string
	// Path in Container to map
	PathInContainer string
	// Cgroup permissions
	Permissions string
}

// RunContainerOptions specify the options which are necessary for running containers
type RunContainerOptions struct {
	// The environment variables list.
	Envs []EnvVar
	// The mounts for the containers.
	Mounts []Mount
	// The host devices mapped into the containers.
	Devices []DeviceInfo
	// The port mappings for the containers.
	PortMappings []PortMapping
	// If the container has specified the TerminationMessagePath, then
	// this directory will be used to create and mount the log file to
	// container.TerminationMessagePath
	AssemblyContainerDir string
	// The list of DNS servers for the container to use.
	DNS []string
	// The list of DNS search domains.
	DNSSearch []string
	// The parent cgroup to pass to Docker
	CgroupParent string
	// The type of container rootfs
	ReadOnly bool
	// hostname for assembly containers
	Hostname string
	// EnableHostUserNamespace sets userns=host when users request host namespaces (pid, ipc, net),
	// are using non-namespaced capabilities (mknod, sys_time, sys_module), the assembly contains a privileged container,
	// or using host path volumes.
	// This should only be enabled when the container runtime is performing user remapping AND if the
	// experimental behavior is desired.
	EnableHostUserNamespace bool
}

// VolumeInfo contains information about the volume.
type VolumeInfo struct {
	// Mounter is the volume's mounter
	Mounter volume.Mounter
	// SELinuxLabeled indicates whether this volume has had the
	// assembly's SELinux label applied to it or not
	SELinuxLabeled bool
}

type VolumeMap map[string]VolumeInfo

type Assemblys []*Assembly

// FindAssemblyByID finds and returns a assembly in the assembly list by UID. It will return an empty assembly
// if not found.
func (p Assemblys) FindAssemblyByID(assemblyUID types.UID) Assembly {
	for i := range p {
		if p[i].ID == assemblyUID {
			return *p[i]
		}
	}
	return Assembly{}
}

// FindAssemblyByFullName finds and returns a assembly in the assembly list by the full name.
// It will return an empty assembly if not found.
func (p Assemblys) FindAssemblyByFullName(assemblyFullName string) Assembly {
	for i := range p {
		if BuildAssemblyFullName(p[i].Name, p[i].Namespace) == assemblyFullName {
			return *p[i]
		}
	}
	return Assembly{}
}

// FindAssembly combines FindAssemblyByID and FindAssemblyByFullName, it finds and returns a assembly in the
// assembly list either by the full name or the assembly ID. It will return an empty assembly
// if not found.
func (p Assemblys) FindAssembly(assemblyFullName string, assemblyUID types.UID) Assembly {
	if len(assemblyFullName) > 0 {
		return p.FindAssemblyByFullName(assemblyFullName)
	}
	return p.FindAssemblyByID(assemblyUID)
}

// FindContainerByName returns a container in the assembly with the given name.
// When there are multiple containers with the same name, the first match will
// be returned.
func (p *Assembly) FindContainerByName(containerName string) *Container {
	for _, c := range p.Containers {
		if c.Name == containerName {
			return c
		}
	}
	return nil
}

func (p *Assembly) FindContainerByID(id InstanceID) *Container {
	for _, c := range p.Containers {
		if c.ID == id {
			return c
		}
	}
	return nil
}

func (p *Assembly) FindSandboxByID(id InstanceID) *Container {
	for _, c := range p.Sandboxes {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// ToAPIAssembly converts Assembly to v1.Assembly. Note that if a field in v1.Assembly has no
// corresponding field in Assembly, the field would not be populated.
func (p *Assembly) ToAPIAssembly() *v1.Assembly {
	var assembly v1.Assembly
	assembly.UID = p.ID
	assembly.Name = p.Name
	assembly.Namespace = p.Namespace

	// for _, c := range p.Containers {
	// 	var container v1.Container
	// 	container.Name = c.Name
	// 	container.Image = c.Image
	// 	assembly.Spec.Containers = append(assembly.Spec.Containers, container)
	// }
	return &assembly
}

// IsEmpty returns true if the assembly is empty.
func (p *Assembly) IsEmpty() bool {
	return reflect.DeepEqual(p, &Assembly{})
}

// GetAssemblyFullName returns a name that uniquely identifies a assembly.
func GetAssemblyFullName(assembly *v1.Assembly) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the container name format.
	return assembly.Name + "_" + assembly.Namespace
}

// Build the assembly full name from assembly name and namespace.
func BuildAssemblyFullName(name, namespace string) string {
	return name + "_" + namespace
}

// Parse the assembly full name.
func ParseAssemblyFullName(assemblyFullName string) (string, string, error) {
	parts := strings.Split(assemblyFullName, "_")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("failed to parse the assembly full name %q", assemblyFullName)
	}
	return parts[0], parts[1], nil
}

// Option is a functional option type for Runtime, useful for
// completely optional settings.
type Option func(Runtime)

// Sort the container statuses by creation time.
type SortInstanceStatusesByCreationTime []*InstanceStatus

func (s SortInstanceStatusesByCreationTime) Len() int      { return len(s) }
func (s SortInstanceStatusesByCreationTime) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s SortInstanceStatusesByCreationTime) Less(i, j int) bool {
	return s[i].CreatedAt.Before(s[j].CreatedAt)
}

const (
	// MaxAssemblyTerminationMessageLogLength is the maximum bytes any one assembly may have written
	// as termination message output across all containers. Containers will be evenly truncated
	// until output is below this limit.
	MaxAssemblyTerminationMessageLogLength = 1024 * 12
	// MaxContainerTerminationMessageLength is the upper bound any one container may write to
	// its termination message path. Contents above this length will be truncated.
	MaxContainerTerminationMessageLength = 1024 * 4
	// MaxContainerTerminationMessageLogLength is the maximum bytes any one container will
	// have written to its termination message when the message is read from the logs.
	MaxContainerTerminationMessageLogLength = 1024 * 2
	// MaxContainerTerminationMessageLogLines is the maximum number of previous lines of
	// log output that the termination message can contain.
	MaxContainerTerminationMessageLogLines = 80
)
