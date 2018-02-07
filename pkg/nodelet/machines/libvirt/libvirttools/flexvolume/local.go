/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	//"fmt"

	// "github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

// localVolume denotes the root disk of the VM
type localVolume struct {
	volumeBase
}

func GetLocalVolume(config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error) {
	return &localVolume{
		volumeBase{config, owner},
	}, nil
}

func (v *localVolume) GetVolumeName() string {
	return v1.LocalStorage.String()
}

func (v *localVolume) cloneName() string {
	return "virtlet_root_" + v.config.DomainUUID
}

//
// func (v *localVolume) cloneVolume(name string, from virt.VirtStorageVolume) (virt.VirtStorageVolume, error) {
// 	return v.owner.StoragePool().CreateStorageVolClone(&libvirtxml.StorageVolume{
// 		Name: name,
// 		Type: "file",
// 		Target: &libvirtxml.StorageVolumeTarget{
// 			Format: &libvirtxml.StorageVolumeTargetFormat{Type: "qcow2"},
// 		},
// 	}, from)
// }

func (v *localVolume) Uuid() string { return "" }

func (v *localVolume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	return &libvirtxml.DomainDisk{
		Type:   "file",
		Device: volumeMap[VolumeDevice],
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: volumeMap[VolumeDeviceType]},
		Source: &libvirtxml.DomainDiskSource{File: volumeMap[VolumeTarget]},
	}, nil
}

func (v *localVolume) Teardown() error {
	return v.owner.StoragePool().RemoveVolumeByName(v.cloneName())
}
