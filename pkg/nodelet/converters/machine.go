/* Copyright (c) 2017 RioCorp Inc. */

package converters

import (
	"fmt"
	"strconv"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	// sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
)

type MachineConverters interface {
	ConvertAssemblyToMachine(assembly *v1.Assembly, networks []rioruntime.Network) (*rioruntime.MachineConfig, error)
	ConvertServiceToMachine(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.MachineConfig
}

var _ MachineConverters = &machine{}

type machine struct {

	//client configuation values
}

func NewMachine() MachineConverters {
	return &machine{}
}

func (m *machine) ConvertAssemblyToMachine(assembly *v1.Assembly, networks []rioruntime.Network) (*rioruntime.MachineConfig, error) {
	var domainUUID, domainname, asmType string
	if assembly.Metadata == nil {
		assembly.Metadata = map[string]string{}
	}

	if assembly.Metadata != nil && assembly.Metadata[v1.RioosInstanceID] != "" {
		domainUUID = assembly.Metadata[v1.RioosInstanceID]
	} else {
		assembly.Metadata = make(map[string]string, 0)
		domainUUID = string(uuid.NewUUID())
	}

	asmType = assembly.InstanceType()
	// domainname = "nodelet-" + domainUUID[:5] + "-" + assembly.Name // testing
	domainname = "nodelet-" + assembly.Id[:5] + "-" + assembly.Name // production
	mem := assembly.Memory()
	stg := assembly.Storage()
	memBytes, err := bytefmt.ParseBytes(mem)
	if err != nil {
		return nil, fmt.Errorf("unparsable memory size format : %s", mem)
	}
	memKBytes := bytefmt.BinarySINumber(memBytes, bytefmt.KiB)
	stgBytes, err := bytefmt.ParseBytes(stg)
	if err != nil {
		fmt.Printf("unparsable storage size format : %s", stg)
	}
	labels := make(map[string]string, 0)
	labels[riotypes.RioosAssemblyName] = assembly.Name
	labels[riotypes.RioosAssemblyNamespace] = assembly.Namespace
	labels[riotypes.RioosAssemblyUID] = assembly.Id
	labels[riotypes.RioosHostName] = assembly.Name
	// labels[riotypes.RioosAssemblyFactoryUIDLabel] = assembly.ParentId()

	for k, v := range assembly.Labels {
		labels[k] = v
	}

	for k, v := range toMap(networks) {
		labels[k] = v
	}

	volumes := rioruntime.Volumes{}

	for i, vol := range assembly.Spec.Volumes {
		// bytes, err := bytefmt.ParseBytes(vol.Size)
		// if err != nil {
		// 	return nil, fmt.Errorf("unparsable storage size format : %s", mem)
		// }
		// stgMB := bytefmt.BinarySINumber(bytes, bytefmt.MiB)
		volume := rioruntime.Volume{
			VolumePath:  vol.Target,
			VolumeId:    i,
			StorageType: vol.ObjectMeta.Labels[v1.RioosAssemblyStorageType],
			VolumeType:  "disk",
			// StorageType: sv1.LocalStorage.String(),
			// SizeInMB:   stgMB,
		}
		volumes = append(volumes, volume)
	}

	parsedStorage := bytefmt.BinarySI(stgBytes, bytefmt.MiB)
	return &rioruntime.MachineConfig{
		Object: rioruntime.Object{
			Id:                  assembly.Id,
			DomainName:          domainname,
			MemoryLimitInKBytes: int64(memKBytes),
			CpuShares:           int64(assembly.CpuShares()),
			CpuPeriod:           int64(1),
			CpuQuota:            int64(1),
			Name:                assembly.Name,
			DomainUUID:          domainUUID,
			Namespace:           assembly.Namespace,
			Attempt:             1,
			Labels:              labels,
			Annotations:         assembly.Annotations,
			Region:              assembly.Region(),
			Image:               assembly.GetImageNameWithExtension(),
		},
		PrimaryDiskSize: parsedStorage,
		ParsedAnnotations: &rioruntime.VirtletAnnotations{
			VCPUCount: assembly.CpuShares(),
		},
		InstanceID: rioruntime.BuildInstanceID(asmType, domainUUID),
		Volumes:    volumes,
		NetworkMap: networks,
	}, nil
}

func toMap(networks []rioruntime.Network) map[string]string {
	networkLabels := map[string]string{}
	for i, network := range networks {
		prefix_no := strconv.Itoa(i)
		prefix := riotypes.RioosNetworkInterfacePrefix + prefix_no
		if slice.ContainsString(nv1.NetworkIP4Types, network.NetworkType) {
			networkLabels[prefix+riotypes.RioosNetworkIP4Suffix] = network.IP
			networkLabels[prefix+riotypes.RioosNetworkGatewaySuffix] = network.Gateway
			networkLabels[prefix+riotypes.RioosNetworkNetmaskSuffix] = network.Netmask
			networkLabels[prefix + riotypes.RioosNetworkDNS] = network.DNS
			networkLabels[prefix+riotypes.RioosNetworkMacSuffix] = network.Mac
		} else {
			networkLabels[prefix+riotypes.RioosNetworkIP6Suffix] = network.IP
			networkLabels[prefix+riotypes.RioosNetworkGateway6Suffix] = network.Gateway
		}

		networkLabels[riotypes.RioOSInstanceBridgeName+":"+prefix_no] = network.Bridge
		networkLabels[riotypes.RioOSInstanceBridgeType+":"+prefix_no] = network.BridgeType
		networkLabels[riotypes.RioOSMachineMacAddr+":"+prefix_no] = network.Mac
	}
  fmt.Printf("********************toMap****************************************\n")
	fmt.Printf("%v",networkLabels)
	return networkLabels
}

func (m *machine) ConvertServiceToMachine(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.MachineConfig {
	domainUUID := string(uuid.NewUUID())
	domainname := "nodelet-" + domainUUID[:5] + "-" + service.Name
	// mem := assembly.Memory()
	// parsedMem := resource.MustParse(mem)
	// memoryLimit := parsedMem.Value()
	return &rioruntime.MachineConfig{
		Object: rioruntime.Object{
			Id: service.Id,
			// MemoryLimitInBytes: memoryLimit,
			CpuShares:   service.CpuShares(),
			CpuPeriod:   int64(0),
			CpuQuota:    int64(0),
			Name:        service.Name,
			Namespace:   service.Namespace,
			DomainUUID:  domainUUID,
			DomainName:  domainname,
			Attempt:     1,
			Labels:      service.Labels,
			Annotations: service.Annotations,
			Image:       service.ImageName(),
		},
		PrimaryDiskSize: assemblyfactory.Storage(),
	}
}
