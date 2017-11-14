/* Copyright (c) 2017 RioCorp Inc. */

package libvirttools

import (
	//"fmt"

	"github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/interface"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
)

// rootVolume denotes the root disk of the VM
type rootVolume struct {
	volumeBase
}

func GetRootVolume(config *rioruntime.MachineConfig, owner VolumeOwner) ([]VMVolume, error) {
	return []VMVolume{
		&rootVolume{
			volumeBase{config, owner},
		},
	}, nil
}

func (v *rootVolume) cloneName() string {
	return "virtlet_root_" + v.config.DomainUUID
}

func (v *rootVolume) cloneVolume(name string, from virt.VirtStorageVolume) (virt.VirtStorageVolume, error) {
	return v.owner.StoragePool().CreateStorageVolClone(&libvirtxml.StorageVolume{
		Name: name,
		Type: "file",
		Target: &libvirtxml.StorageVolumeTarget{
			Format: &libvirtxml.StorageVolumeTargetFormat{Type: "qcow2"},
		},
	}, from)
}

func (v *rootVolume) Uuid() string { return "" }

func (v *rootVolume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	glog.V(4).Infof("**************rootVolume**Setup******owner******************* %#v", v.owner)
	// glog.V(4).Infof("**************rootVolume**Setup*****owner.ImageManager()******* %#v", v.owner.ImageManager())
	glog.V(4).Infof("**************rootVolume**Setup*****v.config.Image******* %#v", v.config.Image)
	// 	imageVolume, err := v.owner.ImageManager().GetImageVolume(v.config.Image)
	// 	if err != nil {
	// 		glog.V(4).Infof("**************rootVolume**Setup*****GetImageVolume***err**** %s", err.Error())
	// 		return nil, err
	// 	}
	// glog.V(4).Infof("**************rootVolume**Setup*****cloneVolume***")
	// 	vol, err := v.cloneVolume(v.cloneName(), imageVolume)
	// 	if err != nil {
	// 		glog.V(4).Infof("**************rootVolume**Setup*****cloneVolume**** %s", err.Error())
	// 		return nil, err
	// 	}
	// 	volPath, err := vol.Path()
	// 	if err != nil {
	// 		glog.V(4).Infof("**************rootVolume**Setup*****vol.Path()**** %s", err.Error())
	// 		return nil, fmt.Errorf("error getting root volume path: %v", err)
	// 	}
	return &libvirtxml.DomainDisk{
		Type:   "file",
		Device: "disk",
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: "raw"},
		Source: &libvirtxml.DomainDiskSource{File: v.config.Image},
	}, nil
}

func (v *rootVolume) Teardown() error {
	return v.owner.StoragePool().RemoveVolumeByName(v.cloneName())
}
