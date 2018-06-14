/* Copyright (c) 2018 Rio Advancement Inc. */

package converters

import (
	"fmt"
	"strconv"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/conversion"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
)

const (
	defaultPublicDNS = "8.8.8.8"
)

type MachineConverters interface {
	ConvertAssemblyToMachine(assembly *v1.Assembly, networks []rioruntime.Network, labels map[string]string) (*rioruntime.MachineConfig, error)
	ConvertServiceToMachine(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.MachineConfig
}

var _ MachineConverters = &machine{}

type machine struct {
	//client configuation values
}

func NewMachine() MachineConverters {
	return &machine{}
}

func (m *machine) ConvertAssemblyToMachine(assembly *v1.Assembly, networks []rioruntime.Network, labels map[string]string) (*rioruntime.MachineConfig, error) {
	var domainUUID, domainname, asmType string
	if assembly.Metadata == nil {
		assembly.Metadata = make(map[string]string, 0)
	}

	if assembly.Metadata != nil && assembly.Metadata[v1.RioosInstanceID] != "" {
		domainUUID = assembly.Metadata[v1.RioosInstanceID]
	} else {
		domainUUID = string(uuid.NewUUID())
	}

	asmType = assembly.InstanceType(assembly.Metadata[v1.RioOSPlanName])
	domainname = "nodelet-" + assembly.Id[:5] + "-" + assembly.Name // production
	mem := assembly.Memory()
	stg := assembly.Storage()
	memBytes, err := bytefmt.ParseBytes(mem)
	if err != nil {
		return nil, fmt.Errorf("Failed to parse the memory size, expected unit size pattern (\"5 GiB\"), found (%s)", mem)
	}
	memKBytes := bytefmt.BinarySINumber(memBytes, bytefmt.KiB)
	stgBytes, err := bytefmt.ParseBytes(stg)
	if err != nil {
		return nil, fmt.Errorf("Failed to parse the storage size, expected unit size pattern (\"5 GiB\"), found (%s)", stg)
	}
	labels[v1.RioosMachineVNCPort] = assembly.Metadata[v1.RioosMachineVNCPort]
	labels[riotypes.RioosAssemblyName] = assembly.Name
	labels[riotypes.RioosAssemblyUID] = assembly.Id
	labels[riotypes.RioosHostName] = assembly.Name
	labels[riotypes.RioosAccountUID] = assembly.Account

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
			Namespace:           assembly.Metadata["origin"],
			Account:             assembly.Account,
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
	k4 := 0
	k6 := 0
	empty := rioruntime.Network{}
	for _, network := range networks {
		if network == empty {
			continue
		}
		prefix4 := riotypes.RioosNetworkInterfacePrefix + strconv.Itoa(k4)
		prefix6 := riotypes.RioosNetworkInterfacePrefix + strconv.Itoa(k6)
		if slice.ContainsString(nv1.NetworkIP4Types, network.NetworkType) {
			networkLabels[prefix4+riotypes.RioosNetworkIP4Suffix] = network.IP
			networkLabels[prefix4+riotypes.RioosNetworkGatewaySuffix] = network.Gateway
			networkLabels[prefix4+riotypes.RioosNetworkNetmaskSuffix] = network.Netmask
			if len(network.DNS) <= 0 {
				network.DNS = defaultPublicDNS
			}
			networkLabels[prefix4+riotypes.RioosNetworkDNS] = network.DNS
			if network.Mac != "" {
				networkLabels[prefix4+riotypes.RioosNetworkMacSuffix] = network.Mac
			}
			k4++
		} else {
			networkLabels[prefix6+riotypes.RioosNetworkIP6Suffix] = network.IP
			networkLabels[prefix6+riotypes.RioosNetworkGateway6Suffix] = network.Gateway
		}
	}
	return networkLabels
}

func (m *machine) ConvertServiceToMachine(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.MachineConfig {
	domainUUID := string(uuid.NewUUID())
	domainname := "nodelet-" + domainUUID[:5] + "-" + service.Name
	mem := service.Memory()
	stg := service.Storage()
	memBytes, _ := bytefmt.ParseBytes(mem)
	memKBytes := bytefmt.BinarySINumber(memBytes, bytefmt.KiB)
	stgBytes, err := bytefmt.ParseBytes(stg)
	if err != nil {
		fmt.Printf("unparsable storage size format : %s", stg)
	}
	parsedStorage := bytefmt.BinarySI(stgBytes, bytefmt.MiB)
	return &rioruntime.MachineConfig{
		Object: rioruntime.Object{
			Id:                  service.Id,
			MemoryLimitInKBytes: int64(memKBytes),
			CpuShares:           int64(service.CpuShares()),
			CpuPeriod:           int64(1),
			CpuQuota:            int64(1),
			Name:                service.Name,
			Account:             service.Account,
			DomainUUID:          domainUUID,
			DomainName:          domainname,
			Attempt:             1,
			Labels:              service.Labels,
			Annotations:         service.Annotations,
			Image:               service.ImageName(),
		},
		PrimaryDiskSize: parsedStorage,
	}
}

func CloneUpdateAssembly(assembly *v1.Assembly) (*v1.Assembly, error) {
	clonedasm, err := conversion.NewCloner().DeepCopy(assembly)
	if err != nil {
		glog.Errorf("Unable to clone %q assembly object %#v: %v", assembly.Name, assembly, err)
		return nil, err
	}

	originalAsm, ok := clonedasm.(*v1.Assembly)
	if !ok || originalAsm == nil {
		glog.Errorf("Unable to cast %q assembly object %#v to v1.Assembly", assembly.Name, clonedasm)
		return nil, fmt.Errorf("Unable to cast %q assembly object %#v to v1.Assembly", assembly.Name, clonedasm)
	}
	originalAsm.Spec = nil
	originalAsm.ObjectMeta.Initializers = nil
	return originalAsm, nil
}
