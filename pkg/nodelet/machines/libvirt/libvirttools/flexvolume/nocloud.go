/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	"os"

	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
)

const (
	// FIXME: make this configurable
	nocloudIsoDir = "/var/lib/virtlet/nocloud"
)

// nocloudVolume denotes an ISO image using nocloud format
// that contains cloud-init meta-data nad user-data
type nocloudVolume struct {
	volumeBase
}

func GetNocloudVolume(config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error) {
	return &nocloudVolume{
		volumeBase{config, owner},
	}, nil
}

func (v *nocloudVolume) GetVolumeName() string {
	return "nocloud"
}

func (v *nocloudVolume) Uuid() string { return "" }

func (v *nocloudVolume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	g := NewCloudInitGenerator(v.config, volumeMap, nocloudIsoDir)
	nocloudDiskDef, err := g.GenerateDisk()
	if err != nil {
		return nil, err
	}
	return nocloudDiskDef, nil
}

func (v *nocloudVolume) Teardown() error {
	isoPath := NewCloudInitGenerator(v.config, nil, nocloudIsoDir).IsoPath()
	// don't fail to remove the pod if the file cannot be removed, just warn
	if err := os.Remove(isoPath); err != nil {
		glog.Warningf("Cannot remove temporary nocloud file %q: %v", isoPath, err)
	}
	return nil
}

// TODO: this file needs a test
