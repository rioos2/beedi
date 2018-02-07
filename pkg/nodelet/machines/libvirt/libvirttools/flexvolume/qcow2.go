/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	"fmt"
	"regexp"
	"strconv"

	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

const (
	defaultVolumeCapacity     = 1024
	defaultVolumeCapacityUnit = "MB"
)

var capacityUnits []string = []string{
	// https://libvirt.org/formatstorage.html#StorageVolFirst
	"B", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G",
	"GiB", "TB", "T", "TiB", "PB", "P", "PiB", "EB", "E", "EiB",
}

var capacityRx = regexp.MustCompile(`^\s*(\d+)\s*(\S*)\s*$`)

type qcow2VolumeOptions struct {
	Capacity string `json:"capacity,omitempty"`
	Uuid     string `json:"uuid"`
}

// qcow2Volume denotes a volume in QCOW2 format
type qcow2Volume struct {
	volumeBase
	capacity     int
	capacityUnit string
	name         string
	uuid         string
}

func newQCOW2Volume(volumeName, configPath string, config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error) {
	var err error
	var opts qcow2VolumeOptions
	if err = utils.ReadJson(configPath, &opts); err != nil {
		return nil, fmt.Errorf("failed to parse qcow2 volume config %q: %v", configPath, err)
	}
	v := &qcow2Volume{
		volumeBase: volumeBase{config, owner},
		name:       volumeName,
		uuid:       opts.Uuid,
	}

	v.capacity, v.capacityUnit, err = parseCapacityStr(opts.Capacity)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (v *qcow2Volume) volumeName() string {
	return "virtlet-" + v.config.DomainUUID + "-" + v.name
}

func (v *qcow2Volume) GetVolumeName() string {
	return ""
}

func (v *qcow2Volume) createQCOW2Volume(capacity uint64, capacityUnit string) (virt.VirtStorageVolume, error) {
	return v.owner.StoragePool().CreateStorageVol(&libvirtxml.StorageVolume{
		Name:       v.volumeName(),
		Allocation: &libvirtxml.StorageVolumeSize{Value: 0},
		Capacity:   &libvirtxml.StorageVolumeSize{Unit: capacityUnit, Value: capacity},
		Target:     &libvirtxml.StorageVolumeTarget{Format: &libvirtxml.StorageVolumeTargetFormat{Type: "qcow2"}},
	})
}

func (v *qcow2Volume) Uuid() string {
	return v.uuid
}

func (v *qcow2Volume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	vol, err := v.createQCOW2Volume(uint64(v.capacity), v.capacityUnit)
	if err != nil {
		return nil, fmt.Errorf("error during creation of volume '%s' with virtlet description %s: %v", v.volumeName(), v.name, err)
	}

	path, err := vol.Path()
	if err != nil {
		return nil, err
	}

	err = vol.Format()
	if err != nil {
		return nil, err
	}

	return &libvirtxml.DomainDisk{
		Type:   "file",
		Device: "disk",
		Source: &libvirtxml.DomainDiskSource{File: path},
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: "qcow2"},
	}, nil
}

func (v *qcow2Volume) Teardown() error {
	return v.owner.StoragePool().RemoveVolumeByName(v.volumeName())
}

func parseCapacityStr(capacityStr string) (int, string, error) {
	if capacityStr == "" {
		return defaultVolumeCapacity, defaultVolumeCapacityUnit, nil
	}

	subs := capacityRx.FindStringSubmatch(capacityStr)
	if subs == nil {
		return 0, "", fmt.Errorf("invalid capacity spec: %q", capacityStr)
	}
	capacity, err := strconv.Atoi(subs[1])
	if err != nil {
		return 0, "", fmt.Errorf("invalid capacity spec: %q", capacityStr)
	}
	capacityUnit := subs[2]
	if capacityUnit == "" {
		return capacity, defaultVolumeCapacityUnit, nil
	} else {
		for _, item := range capacityUnits {
			if item == capacityUnit {
				return capacity, capacityUnit, nil
			}
		}
	}
	return 0, "", fmt.Errorf("invalid capacity unit: %q", capacityUnit)
}

func init() {
	AddFlexvolumeSource("qcow2", newQCOW2Volume)
}

// TODO: this file needs a test
