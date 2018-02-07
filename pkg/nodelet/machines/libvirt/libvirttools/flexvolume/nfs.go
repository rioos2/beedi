/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	//"fmt"

	// "github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

// nfsVolume denotes the root disk of the VM
type nfsVolume struct {
	volumeBase
}

func GetNFSVolume(config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error) {
	return &nfsVolume{
		volumeBase{config, owner},
	}, nil
}

func (v *nfsVolume) GetVolumeName() string {
	return v1.StorageNFS.String()
}

func (v *nfsVolume) cloneName() string {
	return "virtlet_root_" + v.config.DomainUUID
}

func (v *nfsVolume) Uuid() string { return "" }

func (v *nfsVolume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	return &libvirtxml.DomainDisk{
		Type:   "file",
		Device: volumeMap[VolumeDevice],
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: volumeMap[VolumeDeviceType]},
		Source: &libvirtxml.DomainDiskSource{File: volumeMap[VolumeTarget]},
	}, nil
}

func (v *nfsVolume) Teardown() error {
	return v.owner.StoragePool().RemoveVolumeByName(v.cloneName())
}
