// Copyright (c) 2017 RioCorp Inc.

package containers

import (
 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/interface"
)

type ContainerConverters interface {

	// ConvertAssemblyToCreateContainer(assembly *v1.Assembly) *runtimeapi.CreateContainerRequest

	ConvertServiceToContainer(service *v1.Service) *rioruntime.ContainerConfig
}

var _ ContainerConverters = &container{}

type container struct {
	//client configuation values
}

func New() ContainerConverters {
	return &container{}
}

func (c *container) ConvertServiceToContainer(service *v1.Service) *rioruntime.ContainerConfig {
	// mem := assembly.Memory()
	// parsedMem := resource.MustParse(mem)
	// memoryLimit := parsedMem.Value()
	return &rioruntime.ContainerConfig{
		Object: rioruntime.Object{
			Id: service.Id,
			// MemoryLimitInBytes: memoryLimit,
			CpuShares:   service.CpuShares(),
			CpuPeriod:   int64(0),
			CpuQuota:    int64(0),
			Name:        service.Name,
			Namespace:   service.Namespace,
			Attempt:     1,
			Labels:      service.Labels,
			Annotations: service.Annotations,
		},
		ImageSpec: &rioruntime.ImageSpec {
			Image: service.ImageName(),
		},
	}
}
