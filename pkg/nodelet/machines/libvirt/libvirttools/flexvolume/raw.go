/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	"fmt"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"path/filepath"
	"strings"

	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
)

type rawVolumeOptions struct {
	Path string `json:"path"`
	Uuid string `json:"uuid"`
}

func (vo *rawVolumeOptions) validate() error {
	if !strings.HasPrefix(vo.Path, "/dev/") {
		return fmt.Errorf("raw volume path needs to be prefixed by '/dev/', but it's whole value is: ", vo.Path)
	}
	return nil
}

// rawDeviceVolume denotes a raw device that's made accessible for a VM
type rawDeviceVolume struct {
	volumeBase
	opts *rawVolumeOptions
}

func newRawDeviceVolume(volumeName, configPath string, config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error) {
	var opts rawVolumeOptions
	if err := utils.ReadJson(configPath, &opts); err != nil {
		return nil, fmt.Errorf("failed to parse raw volume config %q: %v", configPath, err)
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &rawDeviceVolume{
		volumeBase: volumeBase{config, owner},
		opts:       &opts,
	}, nil
}

func (v *rawDeviceVolume) GetVolumeName() string {
	return ""
}

func (v *rawDeviceVolume) verifyRawDeviceWhitelisted(path string) error {
	for _, deviceTemplate := range v.owner.RawDevices() {
		devicePaths, err := filepath.Glob("/dev/" + deviceTemplate)
		if err != nil {
			return fmt.Errorf("error in raw device whitelist glob pattern '%s': %v", deviceTemplate, err)
		}
		for _, devicePath := range devicePaths {
			if path == devicePath {
				return nil
			}
		}
	}
	return fmt.Errorf("device '%s' not whitelisted on this virtlet node", path)
}

func (v *rawDeviceVolume) Uuid() string {
	return v.opts.Uuid
}

func (v *rawDeviceVolume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	if err := v.verifyRawDeviceWhitelisted(v.opts.Path); err != nil {
		return nil, err
	}

	if err := verifyRawDeviceAccess(v.opts.Path); err != nil {
		return nil, err
	}
	return &libvirtxml.DomainDisk{
		Type:   "block",
		Device: "disk",
		Source: &libvirtxml.DomainDiskSource{Device: v.opts.Path},
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: "raw"},
	}, nil
}

func (v *rawDeviceVolume) Teardown() error { return nil }

func init() {
	AddFlexvolumeSource("raw", newRawDeviceVolume)
}

// TODO: this file needs a test
