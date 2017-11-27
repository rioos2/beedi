/* Copyright (c) 2017 RioCorp Inc. */

package runtime

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// VMKeyValue denotes a key-value pair
type VMKeyValue struct {
	Key   string
	Value string
}

// VMMount denotes a host directory corresponding to a volume which is
// to be mounted inside the VM

type Volume struct {
	StorageType string
	VolumeType  string
	VolumePath  string
	SizeInMB    int64
	VolumeId    int
}

type Object struct {
	// Id of the containing pod sandbox
	Id string

	UID string
	// Name of the containing pod sandbox
	Name string
	// Id of the datacenter user selected
	Region string
	// Namespace of the containing pod sandbox
	Namespace string
	// Name of the container/ (VM)
	DomainName string
	// Image to use for the VM
	Image string
	// Attempt is the number of container creation attempts before this one
	Attempt uint32
	// Memory limit in Kilo bytes. Default: 0 (not specified)
	MemoryLimitInKBytes int64
	// CPU shares (relative weight vs. other containers). Default: 0 (not specified)
	CpuShares int64
	// CPU CFS (Completely Fair Scheduler) period. Default: 0 (not specified)
	CpuPeriod int64
	// CPU CFS (Completely Fair Scheduler) quota. Default: 0 (not specified)
	CpuQuota int64
	// Annotations for the containing pod
	Annotations map[string]string
	// Labels for the container
	Labels map[string]string
	// Domain UUID (set by the CreateContainer)
	// TODO: this field should be moved to VMStatus
	DomainUUID string
	// Environment variables to set in the VM
	BackOff *flowcontrol.Backoff

	Secrets []v1.Secret
}

// ImageSpec is an internal representation of an image.  Currently, it wraps the
// value of a Container's Image field, but in the future it will include more detailed
// information about the different image types.
type ImageSpec struct {
	Image string
}

type Volumes []Volume

// VMConfig contains the information needed to start create a VM
// TODO: use this struct to store VM metadata
type ContainerConfig struct {
	Object

	InstanceID InstanceID

	Environment []*VMKeyValue
	// Host directories corresponding to the volumes which are to
	// be mounted inside the VM
	Volumes Volumes

	AssemblyFactory *v1.AssemblyFactory

	ImageSpec *ImageSpec
}

// VMConfig contains the information needed to start create a VM
// TODO: use this struct to store VM metadata
type MachineConfig struct {
	Object

	InstanceID InstanceID

	VncPort int64

	Environment []*VMKeyValue

	PrimaryDiskSize string
	// Host directories corresponding to the volumes which are to
	// be mounted inside the VM
	Volumes  Volumes
  // bridge_name is key of the Map and Value is Network informations for
	NetworkMap  map[string][]Network

	ParsedAnnotations *VirtletAnnotations
}

type Network struct {
	Id string `json:"id"`

	IP string `json:"ip_address"`

	NetworkType string `json:"network_type"`

	SubnetIP string `json:"subnet_ip"`

	Netmask string `json:"netmask"`

	Gateway string `json:"gateway"`

}

func (config *ContainerConfig) Assembly() *v1.Assembly {
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.Name,
			UID:       config.UID,
			Namespace: config.Namespace,
		},
		Id:   config.Id,
		Name: config.Name,
		Spec: &v1.AssemblySpec{
			AssemblyFactory: config.AssemblyFactory,
		},
	}
}

func (config *MachineConfig) Assembly() *v1.Assembly {
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.Name,
			UID:       config.UID,
			Namespace: config.Namespace,
		},
		InstanceId: config.InstanceID.ID,
		Id:         config.Id,
		Name:       config.Name,
	}
}

func (config *MachineConfig) TotalStorage() string {
	// var totalSize int64
	// for vol := range config.Volumes {
  //    totalSize += int64(vol.SizeInMB)
	// }

	return "10240 MiB"// strconv.Itoa(totalSize)
}
