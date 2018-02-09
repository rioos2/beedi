/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	cadvisorapi "github.com/google/cadvisor/info/v1"
	cadvisorapiv2 "github.com/google/cadvisor/info/v2"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// GetContainerInfo returns stats (from Cadvisor) for a container.
func (kl *Nodelet) GetContainerInfo(podFullName string, podUID string, containerName string, req *cadvisorapi.ContainerInfoRequest) (*cadvisorapi.ContainerInfo, error) {

	// podUID = kl.assemblyManager.TranslatePodUID(podUID)

	pods, err := kl.runtimeCache.GetPods()
	if err != nil {
		return nil, err
	}
	pod := riocontainer.Pods(pods).FindPod(podFullName, podUID)
	container := pod.FindContainerByName(containerName)
	if container == nil {
		return nil, riocontainer.ErrContainerNotFound
	}

	ci, err := kl.cadvisor.DockerContainer(container.ID.ID, req)
	if err != nil {
		return nil, err
	}
	return &ci, nil
}

// GetContainerInfoV2 returns stats (from Cadvisor) for containers.
func (kl *Nodelet) GetContainerInfoV2(name string, options cadvisorapiv2.RequestOptions) (map[string]cadvisorapiv2.ContainerInfo, error) {
	return kl.cadvisor.ContainerInfoV2(name, options)
}

// ImagesFsInfo returns information about docker image fs usage from
// cadvisor.
func (kl *Nodelet) ImagesFsInfo() (cadvisorapiv2.FsInfo, error) {
	return kl.cadvisor.ImagesFsInfo()
}

// RootFsInfo returns info about the root fs from cadvisor.
func (kl *Nodelet) RootFsInfo() (cadvisorapiv2.FsInfo, error) {
	return kl.cadvisor.RootFsInfo()
}

// Returns stats (from Cadvisor) for a non-Rioos container.
func (kl *Nodelet) GetRawContainerInfo(containerName string, req *cadvisorapi.ContainerInfoRequest, subcontainers bool) (map[string]*cadvisorapi.ContainerInfo, error) {
	if subcontainers {
		return kl.cadvisor.SubcontainerInfo(containerName, req)
	} else {
		containerInfo, err := kl.cadvisor.ContainerInfo(containerName, req)
		if err != nil {
			return nil, err
		}
		return map[string]*cadvisorapi.ContainerInfo{
			containerInfo.Name: containerInfo,
		}, nil
	}
}

// GetCachedMachineInfo assumes that the machine info can't change without a reboot
func (kl *Nodelet) GetCachedMachineInfo() (*cadvisorapi.MachineInfo, error) {
	if kl.machineInfo == nil {
		info, err := kl.cadvisor.MachineInfo()
		if err != nil {
			return nil, err
		}
		kl.machineInfo = info
	}
	return kl.machineInfo, nil
}

// GetCachedRootFsInfo assumes that the rootfs info can't change without a reboot
func (kl *Nodelet) GetCachedRootFsInfo() (cadvisorapiv2.FsInfo, error) {
	if kl.rootfsInfo == nil {
		info, err := kl.cadvisor.RootFsInfo()
		if err != nil {
			return cadvisorapiv2.FsInfo{}, err
		}
		kl.rootfsInfo = &info
	}
	return *kl.rootfsInfo, nil
}
