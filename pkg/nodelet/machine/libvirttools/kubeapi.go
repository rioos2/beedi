/* Copyright (c) 2017 RioCorp Inc. */

package libvirttools

import (
	"errors"

	kubeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
)

// TODO: this file should be moved to 'pkg/manager' at some point
// under a different name

// GetVMConfig translates CRI's CreateContainerRequest to a VMConfig
func GetVMConfig(in *kubeapi.CreateContainerRequest) (*VMConfig, error) {
	if in.Config == nil || in.Config.Metadata == nil || in.Config.Metadata.Name == "" || in.Config.Image == nil || in.SandboxConfig == nil || in.SandboxConfig.Metadata == nil {
		return nil, errors.New("invalid input data")
	}

	r := &VMConfig{
		PodSandboxId:         in.PodSandboxId,
		PodName:              in.SandboxConfig.Metadata.Name,
		PodNamespace:         in.SandboxConfig.Metadata.Namespace,
		Name:                 in.Config.Metadata.Name,
		Image:                in.Config.Image.Image,
		Attempt:              in.Config.Metadata.Attempt,
		PodAnnotations:       in.SandboxConfig.Annotations,
		ContainerAnnotations: in.Config.Annotations,
		ContainerLabels:      in.Config.Labels,
	}

	if linuxCfg := in.Config.Linux; linuxCfg != nil && linuxCfg.Resources != nil {
		res := linuxCfg.Resources
		r.MemoryLimitInBytes = res.MemoryLimitInBytes
		r.CpuShares = res.CpuShares
		r.CpuPeriod = res.CpuPeriod
		r.CpuQuota = res.CpuQuota
	}

	for _, entry := range in.Config.Envs {
		r.Environment = append(r.Environment, &VMKeyValue{Key: entry.Key, Value: entry.Value})
	}

	for _, mount := range in.Config.Mounts {
		r.Mounts = append(r.Mounts, &VMMount{
			ContainerPath: mount.ContainerPath,
			HostPath:      mount.HostPath,
		})
	}

	return r, nil
}
