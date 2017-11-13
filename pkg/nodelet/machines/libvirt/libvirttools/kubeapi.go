/* Copyright (c) 2017 RioCorp Inc. */

package libvirttools

import (
	"errors"

  rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/interface"
	rioapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
)

// TODO: this file should be moved to 'pkg/manager' at some point
// under a different name

// GetVMConfig translates CRI's CreateContainerRequest to a rioruntime.MachineConfig
func GetVMConfig(in *rioapi.CreateContainerRequest) (*rioruntime.MachineConfig, error) {
	if in.Config == nil || in.Config.Metadata == nil || in.Config.Metadata.Name == "" || in.Config.Image == nil || in.SandboxConfig == nil || in.SandboxConfig.Metadata == nil {
		return nil, errors.New("invalid input data")
	}

	r := &rioruntime.MachineConfig{
		Object: rioruntime.Object{
			Id:         in.PodSandboxId,
			Name:              in.SandboxConfig.Metadata.Name,
			Namespace:         in.SandboxConfig.Metadata.Namespace,
			DomainName:                 in.Config.Metadata.Name,
			Image:                in.Config.Image.Image,
			Attempt:              in.Config.Metadata.Attempt,
			Annotations:       in.SandboxConfig.Annotations,
			// ContainerAnnotations: in.Config.Annotations,
			Labels:      in.Config.Labels,
		},

	}

	if linuxCfg := in.Config.Linux; linuxCfg != nil && linuxCfg.Resources != nil {
		res := linuxCfg.Resources
		r.MemoryLimitInBytes = res.MemoryLimitInBytes
		r.CpuShares = res.CpuShares
		r.CpuPeriod = res.CpuPeriod
		r.CpuQuota = res.CpuQuota
	}

	// for _, entry := range in.Config.Envs {
	// 	r.Environment = append(r.Environment, &VMKeyValue{Key: entry.Key, Value: entry.Value})
	// }
	//
	// for _, mount := range in.Config.Mounts {
	// 	r.Mounts = append(r.Mounts, &VMMount{
	// 		ContainerPath: mount.ContainerPath,
	// 		HostPath:      mount.HostPath,
	// 	})
	// }

	return r, nil
}
