// Copyright (c) 2017 RioCorp Inc.

package converters

import (
 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

type ContainerConverters interface {
	ConvertAssemblyToContainer(assembly *v1.Assembly) *rioruntime.ContainerConfig
	ConvertServiceToContainer(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.ContainerConfig
}

var _ ContainerConverters = &container{}

type container struct {
	//client configuation values
}

func NewContainer() ContainerConverters {
	return &container{}
}

func (c *container) ConvertAssemblyToContainer(assembly *v1.Assembly) *rioruntime.ContainerConfig {
  // mem := assembly.Memory()
  // parsedMem := resource.MustParse(mem)
  // memoryLimit := parsedMem.Value()
  return &rioruntime.ContainerConfig{
    Object: rioruntime.Object{
      Id: assembly.Id,
      // MemoryLimitInBytes: memoryLimit,
      CpuShares:   int64(assembly.CpuShares()),
      CpuPeriod:   int64(0),
      CpuQuota:    int64(0),
      Name:        assembly.Name,
      Namespace:   assembly.Namespace,
      Attempt:     1,
      Labels:      assembly.Labels,
      Annotations: assembly.Annotations,
    },
    AssemblyFactory: assembly.Spec.AssemblyFactory,
    ImageSpec: &rioruntime.ImageSpec {
      Image: assembly.ContainerImageName(),
    },
  }
}

func (c *container) ConvertServiceToContainer(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.ContainerConfig {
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
    AssemblyFactory: assemblyfactory,
		ImageSpec: &rioruntime.ImageSpec {
			Image: service.ImageName(),
		},
	}
}
