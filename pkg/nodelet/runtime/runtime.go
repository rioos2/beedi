/* Copyright (c) 2018 Rio Advancement Inc. */

package runtime

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

const (
	RuntimePrefix          = "rioos"
	RioosInternalDnsServer = "RIOOS_SH_DNS_SERVER"
)

type Virtualization string

const (
	DIGITALCLOUD Virtualization = "digitalcloud"
	CONTAINER    Virtualization = "container"
	BLOCKCHAIN   Virtualization = "blockchain"
)

type VirtServer string

const (
	Docker VirtServer = "docker"
	Rocket VirtServer = "rkt"
	LXD    VirtServer = "lxd"

	Libvirt VirtServer = "libvirt"
)

// type RuntimeType struct {
// 	RuntimeType Virtualization
// 	Server      VirtServer
// }

type Version interface {
	// Compare compares two versions of the runtime. On success it returns -1
	// if the version is less than the other, 1 if it is greater than the other,
	// or 0 if they are equal.
	Compare(other string) (int, error)
	// String returns a string that represents the version.
	String() string
}

type RuntimeVersion interface {
	// // Type returns the type of the container runtime.
	Type() string
	// // Version returns the version information of the container runtime.
	Version() (Version, error)
	//
	// // APIVersion returns the cached API version information of the container
	// // runtime. Implementation is expected to update this cache periodically.
	// // This may be different from the runtime engine's version.
	// // TODO(random-liu): We should fold this into Version()
	APIVersion() (Version, error)
	// // Status returns the status of the runtime. An error is returned if the Status
	// // function itself fails, nil otherwise.
	Status() (*RuntimeStatus, error)
}

type RuntimeGetters interface {
	GetContainerRuntimes() map[VirtServer]Containers
	GetDockerCRIHandler() http.Handler
}

type RuntimeMachine interface {
	RuntimeVersion

	ImageService
}

type LifeCycle interface {
	Stop(in InstanceID) error
	Start(in InstanceID) error
	Reboot(in InstanceID) error
	ForceStop(in InstanceID) error
}

type RuntimeContainer interface {
	RuntimeVersion

	ImageService
}

// Provisioner interface defines the interfaces that should be implemented
// by a container runtime.
// Thread safety is required from implementations of this interface.
type Provisioner interface {
	GetAssemblys(all bool) ([]*Assembly, error)
	// GetAssemblyStatus retrieves the status of the assembly, including the
	// information of all containers in the assembly that are visble in Runtime.

	GetAssemblyStatus(uid string, name, account string) (*AssemblyStatus, error)
}

// RuntimeConditionType is the types of required runtime conditions.
type RuntimeConditionType string

const (
	// RuntimeReady means the runtime is up and ready to accept basic containers/vms.
	RuntimeReady RuntimeConditionType = "RuntimeReady"
	// NetworkReady means the runtime network is up and ready to accept containers/vms which require network.
	NetworkReady RuntimeConditionType = "NetworkReady"

	// StorageReady means the runtime storage is up and ready to accept containers/vms which require storage.
	StorageReady RuntimeConditionType = "StorageReady"
)

// RuntimeStatus contains the status of the runtime.
type RuntimeStatus struct {
	Type Virtualization

	Servers []VirtServer
	// Conditions is an array of current observed runtime conditions.
	Conditions []RuntimeCondition
}

// GetRuntimeCondition gets a specified runtime condition from the runtime status.
func (r *RuntimeStatus) GetRuntimeCondition(t RuntimeConditionType) *RuntimeCondition {
	for i := range r.Conditions {
		c := &r.Conditions[i]
		if c.Type == t {
			return c
		}
	}
	return nil
}

// RuntimeCondition contains condition information for the runtime.
type RuntimeCondition struct {
	// Type of runtime condition.
	Type RuntimeConditionType
	// Status of the condition, one of true/false.
	Status bool
	// Reason is brief reason for the condition's last transition.
	Reason string
	// Message is human readable message indicating details about last transition.
	Message string
}

// String formats the runtime condition into human readable string.
func (c *RuntimeCondition) String() string {
	return fmt.Sprintf("%s=%t reason:%s message:%s", c.Type, c.Status, c.Reason, c.Message)
}

// String formats the runtime status into human readable string.
func (s *RuntimeStatus) String() string {
	var ss []string
	for _, c := range s.Conditions {
		ss = append(ss, c.String())
	}
	return fmt.Sprintf("Runtime Conditions: %s", strings.Join(ss, ", "))
}

type ImageService interface {
	// PullImage pulls an image from the network to local storage using the supplied
	// secrets if necessary. It returns a reference (digest or ID) to the pulled image.
	PullImage(image ImageSpec, pullSecrets []v1.Secret) (string, error)
	// GetImageRef gets the reference (digest or ID) of the image which has already been in
	// the local storage. It returns ("", nil) if the image isn't in the local storage.
	GetImageRef(image ImageSpec) (string, error)
	// Gets all images currently on the machine.
	ListImages() ([]Image, error)
	// Removes the specified image.
	RemoveImage(image ImageSpec) error
	// Returns Image statistics.
	ImageStats() (*ImageStats, error)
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
