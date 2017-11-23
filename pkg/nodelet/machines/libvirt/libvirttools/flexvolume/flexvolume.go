/* Copyright (c) 2017 RioCorp Inc. */

package flexvolume

import (
	// "encoding/base64"
	"fmt"
	"strings"

	"github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	// "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	// "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

const (
	// /path/ubuntu.img
	VolumeTarget = "volume_target"
	// device disk/cdrom/empty_data_block
	VolumeDevice = "volume_device"
	// raw/iso/qcow
	VolumeDeviceType = "volume_device_type"
)

const (
	defaultNodeletRootDir = ""
)

type FlexVolume struct {
	volumeSource VMVolumeSourceMap
	domainConn   virt.VirtDomainConnection
	volumePool   virt.VirtStoragePool
	imageManager ImageManager
	forceKVM       bool
	nodeletRootDir string
	rawDevices     []string
}

func NewFlexVolume(
	domainConn virt.VirtDomainConnection,
	storageConn virt.VirtStorageConnection,
	imageManager ImageManager,
	volumePoolName, rawDevices string,
	) (*FlexVolume, error) {
	// TODO: there should be easy-to-use VirtualizationTool (or at least VMVolumeSource) provider
	volumeSource := CombineVMVolumeSources(
		GetLocalVolume,
		// GetCephVolume,
		// GetIscsiVolume,
		// ScanFlexvolumes,
		// XXX: GetNocloudVolume must go last because it
		// doesn't produce correct name for cdrom devices
		GetNFSVolume,
		GetNocloudVolume)
	// volumePool, err := ensureStoragePool(storageConn, volumePoolName)

	return &FlexVolume{
		domainConn:   domainConn,
		// volumePool:   volumePool,
		imageManager: imageManager,
		nodeletRootDir: defaultNodeletRootDir,
		rawDevices:     strings.Split(rawDevices, ","),
		volumeSource:   volumeSource,
	}, nil
}

func (v *FlexVolume) getVMVolumes(config *rioruntime.MachineConfig) (map[string]VMVolume, error) {
	return v.volumeSource(config, v)
}

func (v *FlexVolume) SetupVolumes(config *rioruntime.MachineConfig, domainDef *libvirtxml.Domain) error {
	volumeSources, err := v.getVMVolumes(config)
	if err != nil {
		return err
	}
	diskDriverFactory, err := getDiskDriverFactory(DiskDriverVirtio) // config.ParsedAnnotations.DiskDriver
	if err != nil {
		return err
	}

	for _, vol := range config.Volumes {
		source, found := volumeSources[vol.StorageType]
		if !found {
			return fmt.Errorf("specified storage (%s) libvirt volume not initialized")
		}
		driver, err := diskDriverFactory(vol.VolumeId)
		if err != nil {
			return err
		}
	volumeMap := make(map[string]string, 0)
		uuid := source.Uuid()
		if uuid != "" {
			volumeMap[uuid] = driver.devPath()
		}
		volumeMap[VolumeDevice] = vol.VolumeType
		if device := deviceType(vol.VolumePath); device != "" {
			 volumeMap[VolumeDeviceType] = device
		} else {
			glog.V(4).Infof("unsupported file type (%s)",device)
			continue
			// return
		}

		volumeMap[VolumeTarget] = vol.VolumePath

		diskDef, err := source.Setup(volumeMap)
		if err != nil {
			// try to tear down volumes that were already set up
			// for _, vmVol := range volumeSources[:n] {
			// 	if err := vmVol.Teardown(); err != nil {
			// 		glog.Warningf("Failed to tear down a volume on error: %v", err)
			// 	}
			// }

			return err
		}
		diskDef.Target = driver.target()
		diskDef.Address = driver.address()
		domainDef.Devices.Disks = append(domainDef.Devices.Disks, *diskDef)
	}

  return nil
}


func (v *FlexVolume) TeardownVolumes(config *rioruntime.MachineConfig) error {
	vmVols, err := v.getVMVolumes(config)
	if err != nil {
		return err
	}
	var errs []string
	for _, vmVol := range vmVols {
		if err := vmVol.Teardown(); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if errs != nil {
		return fmt.Errorf("failed to tear down some of the volumes:\n%s", strings.Join(errs, "\n"))
	}
	return nil
}


// VolumeOwner implementation follows

func (v *FlexVolume) StoragePool() virt.VirtStoragePool           { return v.volumePool }
func (v *FlexVolume) DomainConnection() virt.VirtDomainConnection { return v.domainConn }
func (v *FlexVolume) ImageManager() ImageManager                  { return v.imageManager }
func (v *FlexVolume) RawDevices() []string                        { return v.rawDevices }
func (v *FlexVolume) NodeletRootDir() string                      { return v.nodeletRootDir }
