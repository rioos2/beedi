package annotations

const (
	// Annotations carries the received Nodelet annotations
	Annotations = "rioos.sh.cri-o.Annotations"

	// ContainerID is the container ID annotation
	ContainerID = "rioos.sh.cri-o.ContainerID"

	// ContainerName is the container name annotation
	ContainerName = "rioos.sh.cri-o.ContainerName"

	// ContainerType is the container type (sandbox or container) annotation
	ContainerType = "rioos.sh.cri-o.ContainerType"

	// Created is the container creation time annotation
	Created = "rioos.sh.cri-o.Created"

	// HostName is the container host name annotation
	HostName = "rioos.sh.cri-o.HostName"

	// IP is the container ipv4 or ipv6 address
	IP = "rioos.sh.cri-o.IP"

	// Image is the container image ID annotation
	Image = "rioos.sh.cri-o.Image"

	// ImageName is the container image name annotation
	ImageName = "rioos.sh.cri-o.ImageName"

	// ImageRef is the container image ref annotation
	ImageRef = "rioos.sh.cri-o.ImageRef"

	// RioOSName is the rioos name annotation
	RioOSName = "rioos.sh.cri-o.RioOSName"

	// Labels are the rioos labels annotation
	Labels = "rioos.sh.cri-o.Labels"

	// LogPath is the container logging path annotation
	LogPath = "rioos.sh.cri-o.LogPath"

	// Metadata is the container metadata annotation
	Metadata = "rioos.sh.cri-o.Metadata"

	// Name is the pod name annotation
	Name = "rioos.sh.cri-o.Name"

	// PrivilegedRuntime is the annotation for the privileged runtime path
	PrivilegedRuntime = "rioos.sh.cri-o.PrivilegedRuntime"

	// ResolvPath is the resolver configuration path annotation
	ResolvPath = "rioos.sh.cri-o.ResolvPath"

	// HostnamePath is the path to /etc/hostname to bind mount annotation
	HostnamePath = "rioos.sh.cri-o.HostnamePath"

	// SandboxID is the sandbox ID annotation
	SandboxID = "rioos.sh.cri-o.SandboxID"

	// SandboxName is the sandbox name annotation
	SandboxName = "rioos.sh.cri-o.SandboxName"

	// ShmPath is the shared memory path annotation
	ShmPath = "rioos.sh.cri-o.ShmPath"

	// MountPoint is the mount point of the container rootfs
	MountPoint = "rioos.sh.cri-o.MountPoint"

	// TrustedSandbox is the annotation for trusted sandboxes
	TrustedSandbox = "rioos.sh.cri-o.TrustedSandbox"

	// TTY is the terminal path annotation
	TTY = "rioos.sh.cri-o.TTY"

	// Stdin is the stdin annotation
	Stdin = "rioos.sh.cri-o.Stdin"

	// StdinOnce is the stdin_once annotation
	StdinOnce = "rioos.sh.cri-o.StdinOnce"

	// Volumes is the volumes annotatoin
	Volumes = "rioos.sh.cri-o.Volumes"
)

// ContainerType values
const (
	// ContainerTypeSandbox represents a pod sandbox container
	ContainerTypeSandbox = "sandbox"

	// ContainerTypeContainer represents a container running within a pod
	ContainerTypeContainer = "container"
)
