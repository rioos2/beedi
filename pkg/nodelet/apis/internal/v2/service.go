// Copyright (c) 2017 RioCorp Inc.

package v2
/*
import (
	"time"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/internal/v2/runtime"
)


type InstanceManager interface {
  // CreateInstance creates a new instance in specified PodSandbox.
  CreateInstance(domainName string, config *runtimeapi.InstanceConfig, sandboxConfig *runtimeapi.PodSandboxConfig) (string, error)
  // StartInstance starts the instance.
  StartInstance(instanceID string) error
  // StopInstance stops a running instance with a grace period (i.e., timeout).
  StopInstance(instanceID string, timeout int64) error
  // RemoveInstance removes the instance.
  RemoveInstance(instanceID string) error
  // ListInstances lists all instances by filters.
  ListInstances(filter *runtimeapi.InstanceFilter) ([]*runtimeapi.Instance, error)
  // InstanceStatus returns the status of the instance.
  InstanceStatus(instanceID string) (*runtimeapi.InstanceStatus, error)
  // Attach prepares a streaming endpoint to attach to a running instance, and returns the address.
  Attach(req *runtimeapi.AttachRequest) (*runtimeapi.AttachResponse, error)
}
// type MachineManager interface {
// 	CreateMachine(assemblyDomainName string, config *runtimeapi.MachineConfig) (string, error)
// 	StopMachine(machineID string) error
// 	RemoveMachine(machineID string) error
// }

// PodSandboxManager contains methods for operating on PodSandboxes. The methods
// are thread-safe.
type PodSandboxManager interface {
	// RunPodSandbox creates and starts a pod-level sandbox. Runtimes should ensure
	// the sandbox is in ready state.
	RunPodSandbox(config *runtimeapi.PodSandboxConfig) (string, error)
	// StopPodSandbox stops the sandbox. If there are any running instances in the
	// sandbox, they should be force terminated.
	StopPodSandbox(podSandboxID string) error
	// RemovePodSandbox removes the sandbox. If there are running instances in the
	// sandbox, they should be forcibly removed.
	RemovePodSandbox(podSandboxID string) error
	// PodSandboxStatus returns the Status of the PodSandbox.
	PodSandboxStatus(podSandboxID string) (*runtimeapi.PodSandboxStatus, error)
	// ListPodSandbox returns a list of Sandbox.
	ListPodSandbox(filter *runtimeapi.PodSandboxFilter) ([]*runtimeapi.PodSandbox, error)
	// PortForward prepares a streaming endpoint to forward ports from a PodSandbox, and returns the address.
	PortForward(*runtimeapi.PortForwardRequest) (*runtimeapi.PortForwardResponse, error)
}

// InstanceStatsManager contains methods for retriving the instance
// statistics.
type InstanceStatsManager interface {
	// InstanceStats returns stats of the instance. If the instance does not
	// exist, the call returns an error.
	InstanceStats(req *runtimeapi.InstanceStatsRequest) (*runtimeapi.InstanceStatsResponse, error)
	// ListInstanceStats returns stats of all running instances.
	ListInstanceStats(req *runtimeapi.ListInstanceStatsRequest) (*runtimeapi.ListInstanceStatsResponse, error)
}

// RuntimeService interface should be implemented by a instance runtime.
// The methods should be thread-safe.
type RuntimeService interface {
	RuntimeVersioner
	InstanceManager
	PodSandboxManager
	InstanceStatsManager

	// UpdateRuntimeConfig updates runtime configuration if specified
	UpdateRuntimeConfig(runtimeConfig *runtimeapi.RuntimeConfig) error
	// Status returns the status of the runtime.
	Status() (*runtimeapi.RuntimeStatus, error)
}

// ImageManagerService interface should be implemented by a instance image
// manager.
// The methods should be thread-safe.
type ImageManagerService interface {
	// ListImages lists the existing images.
	ListImages(filter *runtimeapi.ImageFilter) ([]*runtimeapi.Image, error)
	// ImageStatus returns the status of the image.
	ImageStatus(image *runtimeapi.ImageSpec) (*runtimeapi.Image, error)
	// PullImage pulls an image with the authentication config.
	PullImage(image *runtimeapi.ImageSpec, auth *runtimeapi.AuthConfig) (string, error)
	// RemoveImage removes the image.
	RemoveImage(image *runtimeapi.ImageSpec) error
	// ImageFsInfo returns information of the filesystem that is used to store images.
	ImageFsInfo(req *runtimeapi.ImageFsInfoRequest) (*runtimeapi.ImageFsInfoResponse, error)
}

*/
