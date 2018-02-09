/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

const (
	secretNsUuid = "67b7fb47-7735-4b64-86d2-6d062d121966"
)

type ImageManager interface {
	GetImageVolume(imageName string) (virt.VirtStorageVolume, error)
}

type VolumeOwner interface {
	StoragePool() virt.VirtStoragePool
	DomainConnection() virt.VirtDomainConnection
	ImageManager() ImageManager
	RawDevices() []string
	NodeletRootDir() string
}

// VMVolumeSource is a function that provides `VMVolume`s for VMs
type VMVolumeSourceMap func(config *rioruntime.MachineConfig, owner VolumeOwner) (map[string]VMVolume, error)

type VMVolumeSource func(config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error)

type VMVolume interface {
	GetVolumeName() string
	Uuid() string
	Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error)
	Teardown() error
}

type volumeBase struct {
	config *rioruntime.MachineConfig
	owner  VolumeOwner
}

func CombineVMVolumeSources(srcs ...VMVolumeSource) VMVolumeSourceMap {
	return func(config *rioruntime.MachineConfig, owner VolumeOwner) (map[string]VMVolume, error) {
		vols := make(map[string]VMVolume, 0)
		for _, src := range srcs {
			vs, err := src(config, owner)
			if err != nil {
				return nil, err
			}
			name := vs.GetVolumeName()
			vols[name] = vs
		}
		return vols, nil
	}
}
