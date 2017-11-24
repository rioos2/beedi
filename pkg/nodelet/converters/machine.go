// Copyright (c) 2017 RioCorp Inc.

package converters

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
)

type MachineConverters interface {
	ConvertAssemblyToMachine(assembly *v1.Assembly) *rioruntime.MachineConfig
	ConvertServiceToMachine(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.MachineConfig
}

var _ MachineConverters = &machine{}

type machine struct {

	//client configuation values
}

func NewMachine() MachineConverters {
	return &machine{}
}

func (m *machine) ConvertAssemblyToMachine(assembly *v1.Assembly) *rioruntime.MachineConfig {
	domainUUID := string(uuid.NewUUID())
	domainname := "nodelet-" + domainUUID[:5] + "-" + assembly.Name
	// mem := assembly.Memory()
	// parsedMem := resource.MustParse(mem)
	// memoryLimit := parsedMem.Value()
	return &rioruntime.MachineConfig{
		Object: rioruntime.Object{
			Id: assembly.Id,
			// Image:              assembly.ImageName(),
			DomainName: domainname,
			// MemoryLimitInBytes: memoryLimit,
			CpuShares:   assembly.CpuShares(),
			CpuPeriod:   int64(0),
			CpuQuota:    int64(0),
			Name:        assembly.Name,
			DomainUUID:  domainUUID,
			Namespace:   assembly.Namespace,
			Attempt:     1,
			Labels:      assembly.Labels,
			Annotations: assembly.Annotations,
			Region:      assembly.Region(),
			Image:       assembly.GetImageName(),
		},
		PrimaryDiskSize: assembly.Storage(),
		ParsedAnnotations: &rioruntime.VirtletAnnotations{
			VCPUCount: 1,
		},
	}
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
