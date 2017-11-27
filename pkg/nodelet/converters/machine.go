// Copyright (c) 2017 RioCorp Inc.

package converters

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
)

type MachineConverters interface {
	ConvertAssemblyToMachine(assembly *v1.Assembly, netLabels map[string]string) (*rioruntime.MachineConfig, error)
	ConvertServiceToMachine(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.MachineConfig
}

var _ MachineConverters = &machine{}

type machine struct {

	//client configuation values
}

func NewMachine() MachineConverters {
	return &machine{}
}

func (m *machine) ConvertAssemblyToMachine(assembly *v1.Assembly, netLabels map[string]string) (*rioruntime.MachineConfig, error) {
	domainUUID := string(uuid.NewUUID())
	domainname := "nodelet-" + domainUUID[:5] + "-" + assembly.Name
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
	labels[riotypes.RioosHostName] = assembly.Domain()
	// labels[riotypes.RioosAssemblyFactoryUIDLabel] = assembly.ParentId

  for _, port := range assembly.Endpoints.Subsets.EndpointPorts {
    labels[port.Name] = port.Port
	}

	for k, v := range assembly.Labels {
		labels[k] = v
	}

	for k, v := range netLabels {
		labels[k] = v
	}

	parsedStorage := bytefmt.BinarySI(stgBytes, bytefmt.MiB)
	return &rioruntime.MachineConfig{
		Object: rioruntime.Object{
			Id: assembly.Id,
			DomainName: domainname,
			MemoryLimitInKBytes: int64(memKBytes),
			CpuShares:   assembly.CpuShares(),
			CpuPeriod:   int64(0),
			CpuQuota:    int64(0),
			Name:        assembly.Name,
			DomainUUID:  domainUUID,
			Namespace:   assembly.Namespace,
			Attempt:     1,
			Labels:      labels,
			Annotations: assembly.Annotations,
			Region:      assembly.Region(),
			Image:       assembly.GetImageName(),
		},
		PrimaryDiskSize: parsedStorage,
		ParsedAnnotations: &rioruntime.VirtletAnnotations{
			// VCPUCount: assembly.CpuShares(),
		},
	}, nil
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
