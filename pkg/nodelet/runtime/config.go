/* Copyright (c) 2018 Rio Advancement Inc. */

package runtime

import (
	helpers "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	"strconv"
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
	DiskDriver  string
	VolumeId    int
	StorageArgs map[string]string
}

type Object struct {
	// Id of the containing pod sandbox
	Id string

	UID string
	// Name of the containing pod sandbox
	Name string
	// Id of the datacenter user selected
	Region string // riomachines "gitlab.com/rioos/beedi/pkg/nodelet/machines"

	// Namespace of the containing assembly
	Namespace string
	// Account id of the containing assembly
	Account string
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
	// PrimaryDiskSize in string. Default: 5 (not specified)
	PrimaryDiskSize string

	AssemblyFactory *v1.AssemblyFactory

	Container *v1.Container
	// bridge_name is key of the Map and Value is Network informations for
	NetworkMap []Network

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
	Volumes Volumes
	//map of network information
	NetworkMap []Network

	ParsedAnnotations *VirtletAnnotations
}

type Network struct {
	Id string `json:"id"`

	Bridge string `json:"bridge"`

	IP string `json:"ip_address"`

	NetworkType string `json:"network_type"`

	SubnetIP string `json:"subnet_ip"`

	Netmask string `json:"netmask"`

	Gateway string `json:"gateway"`

	Mac string `json:"mac"`

	DNS string `json:"dns"`

	BridgeType string `json:"bridge_type"`
}

func (config *ContainerConfig) Assembly() *v1.Assembly {
	assembly := &v1.Assembly{
		ObjectMeta: helpers.FormObjectMeta(config.AssemblyFactory, config.AssemblyFactory.Id, config.Name),
		Id:         config.Id,
		Spec: &v1.AssemblySpec{
			AssemblyFactory: config.AssemblyFactory,
		},
	}
	assembly.ObjectMeta.UID = config.Id
	assembly.ObjectMeta.Labels = config.Labels
	return assembly
}

func (config *MachineConfig) Assembly() *v1.Assembly {
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.Name,
			UID:       config.UID,
			Account:   config.Account,
			Namespace: config.Namespace,
			Labels:    config.Labels,
		},
		Id:       config.Id,
		Metadata: map[string]string{"origin": config.Namespace},
	}
}

// func (config *MachineConfig) TotalStorage() string {
// 	var totalSize int64
// 	for vol := range config.Volumes {
//      totalSize += int64(vol.SizeInMB)
// 	}
//
// 	return strconv.Itoa(totalSize) + " MiB"
// }

func (v Volume) NewAssemblyVolume(assembly *v1.Assembly, pool *sv1.StoragePool) *v1.Volume {
	block := true
	volume := &v1.Volume{
		ObjectMeta: helpers.FormObjectMeta(assembly, assembly.Id, helpers.ConcatRandonString(assembly.Name, 3)),
		TypeMeta:   helpers.TypeMeta(v1.Volume{}),
		Target:     v.VolumePath,
		Size:       strconv.Itoa(int(v.SizeInMB)) + " MiB",
	}
	volume.ObjectMeta.Labels = map[string]string{v1.RioosStorageInternalDevice: v1.Device(v.VolumePath)}
	own := metav1.OwnerReference{
		APIVersion:         pool.APIVersion,
		Kind:               pool.Kind,
		UID:                pool.Id,
		Name:               pool.Name,
		BlockOwnerDeletion: &block,
	}
	own2 := metav1.OwnerReference{
		APIVersion:         pool.APIVersion,
		Kind:               "StorageConnector",
		UID:                pool.ConnectorId,
		BlockOwnerDeletion: &block,
	}
	volume.ObjectMeta.OwnerReferences = append(volume.ObjectMeta.OwnerReferences, own, own2)
	volume.ObjectMeta.Labels[v1.RioosAssemblyStorageType] = pool.ObjectMeta.Labels[v1.RioosAssemblyStorageType]
	volume.Status = v1.VolumeStatus{
		Phase:      v1.VolumeReady,
		Conditions: []v1.VolumeCondition{},
	}
	return volume
}
