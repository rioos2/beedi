// Copyright (c) 2018 Rio Advancement Inc.

package converters

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	"strings"
)

type ContainerConverters interface {
	ConvertAssemblyToContainer(assembly *v1.Assembly, networks []rioruntime.Network, image string) *rioruntime.ContainerConfig
	ConvertServiceToContainer(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.ContainerConfig
}

var _ ContainerConverters = &container{}

type container struct {
	//client configuation values
}

func NewContainer() ContainerConverters {
	return &container{}
}

func (c *container) ConvertAssemblyToContainer(assembly *v1.Assembly, networks []rioruntime.Network, imageName string) *rioruntime.ContainerConfig {
	instanceId := rioruntime.InstanceID{}
	if assembly.Metadata != nil {
		instanceId.ID = assembly.Metadata[v1.RioosInstanceID]
	} else {
		assembly.Metadata = make(map[string]string, 0)
	}

	mem := assembly.Memory()
	// stg := assembly.Storage()
	memBytes, _ := bytefmt.ParseBytes(mem)
	// if err != nil {
	// 	return nil, fmt.Errorf("unparsable memory size format : %s", mem)
	// }
	memKBytes := bytefmt.BinarySINumber(memBytes, bytefmt.KiB)
	// stgBytes, err := bytefmt.ParseBytes(stg)
	// if err != nil {
	// 	fmt.Printf("unparsable storage size format : %s", stg)
	// }
	labels := make(map[string]string, 0)

	for k, v := range assembly.Labels {
		labels[k] = v
	}

	labels[v1.RioosAccountId] = assembly.Account

	volumes := make([]rioruntime.Volume, 0)
	for i, v := range assembly.Volumes() {
		// bytes, err := bytefmt.ParseBytes(vol.Size)
		// if err != nil {
		// 	return nil, fmt.Errorf("unparsable storage size format : %s", mem)
		// }
		// stgMB := bytefmt.BinarySINumber(bytes, bytefmt.MiB)
		vol := rioruntime.Volume{
			StorageType: v.ObjectMeta.Labels[v1.RioosAssemblyStorageType],
			VolumeType:  "disk",
			VolumePath:  v.Target,
			VolumeId:    i,
		}
		volumes = append(volumes, vol)
	}
	domainName := c.DomainName(assembly.Name)

	return &rioruntime.ContainerConfig{
		Object: rioruntime.Object{
			Id:                  assembly.Id,
			DomainName:          domainName,
			MemoryLimitInKBytes: int64(memKBytes),
			CpuShares:           int64(assembly.CpuShares()),
			CpuPeriod:           int64(1),
			CpuQuota:            int64(1),
			Name:                assembly.Name,
			Account:             assembly.Account,
			Attempt:             1,
			Labels:              labels,
			Annotations:         assembly.Annotations,
		},
		AssemblyFactory: assembly.Spec.AssemblyFactory,
		ImageSpec: &rioruntime.ImageSpec{
			Image: imageName,
		},
		InstanceID: instanceId,
		Volumes:    volumes,
		NetworkMap: networks,
	}
}

func (c *container) DomainName(name string) string {
	return strings.Replace(name, ".", "-", -1)
}

func (c *container) ConvertServiceToContainer(service *v1.Service, assemblyfactory *v1.AssemblyFactory) *rioruntime.ContainerConfig {
	mem := service.Memory()
	stg := service.Storage()
	memBytes, _ := bytefmt.ParseBytes(mem)
	memKBytes := bytefmt.BinarySINumber(memBytes, bytefmt.KiB)
	stgBytes, err := bytefmt.ParseBytes(stg)
	if err != nil {
		fmt.Printf("unparsable storage size format : %s", stg)
	}
	domainName := strings.Replace(service.Name, ".", "-", -1)
	parsedStorage := bytefmt.BinarySI(stgBytes, bytefmt.MiB)
	return &rioruntime.ContainerConfig{
		Object: rioruntime.Object{
			Id:                  service.Id,
			MemoryLimitInKBytes: int64(memKBytes),
			CpuShares:           int64(service.CpuShares()),
			CpuPeriod:           int64(1),
			CpuQuota:            int64(1),
			Name:                domainName,
			Account:             service.Account,
			Attempt:             1,
			Labels:              service.Labels,
			Annotations:         service.Annotations,
		},
		PrimaryDiskSize: parsedStorage,
		AssemblyFactory: assemblyfactory,
		ImageSpec: &rioruntime.ImageSpec{
			Image: service.ImageName(),
		},
	}
}
