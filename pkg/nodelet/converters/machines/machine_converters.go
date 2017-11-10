// Copyright (c) 2017 RioCorp Inc.

package machines

import (
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/interface"
		"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
)

type MachineConverters interface {
	ConvertAssemblyToMachine(assembly *v1.Assembly) *rioruntime.MachineConfig
}

var _ MachineConverters = &machine{}

type machine struct {

	//client configuation values
}

func New() MachineConverters {
	return &machine{}
}

func (m *machine) ConvertAssemblyToMachine(assembly *v1.Assembly) *rioruntime.MachineConfig {

	domainUUID := string(uuid.NewUUID())
	// FIXME: this field should be moved to VMStatus struct (to be added)
	config.DomainUUID = domainUUID
	domainname := "nodelet-" + domainUUID[:5] + "-" + assembly.Name
	memoryLimit := resource.MustParse(assembly.Memory()).Value()
	return &rioruntime.MachineConfig{
     Id: assembly.Id,
		 Image: assembly.ImageName(),
		 DomainName: domainname,
		 MemoryLimitInBytes: memoryLimit,
		 CpuShares:          assembly.CpuShares(),
		 CpuPeriod:          int64(0),
		 CpuQuota:           int64(0),
		 Name:      assembly.Name,
		 Uid:       domainUUID,
		 Namespace: assembly.Namespace,
		 Attempt:   1,
		 Labels: assembly.Labels,
		 Annotations: assembly.Annotations,
	}
}
