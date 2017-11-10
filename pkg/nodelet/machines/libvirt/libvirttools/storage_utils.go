/* Copyright (c) 2017 RioCorp Inc. */

package libvirttools

import (
	"fmt"
	"github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"os"

	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
)

var supportedStoragePools = map[string]string{
	"virtimages": "/var/lib/virt/images",
	"volumes":    "/var/lib/virtlet/volumes",
}

func ensureStoragePool(conn virt.VirtStorageConnection, name string) (virt.VirtStoragePool, error) {
	poolDir, found := supportedStoragePools[name]
	if !found {
		return nil, fmt.Errorf("pool with name '%s' is unknown", name)
	}

	pool, err := conn.LookupStoragePoolByName(name)
	if err == nil {
		return pool, nil
	}
	return conn.CreateStoragePool(&libvirtxml.StoragePool{
		Type:   "dir",
		Name:   name,
		Target: &libvirtxml.StoragePoolTarget{Path: poolDir},
	})
}

func verifyRawDeviceAccess(path string) error {
	// TODO: verify access rights for qemu process to this path
	pathInfo, err := os.Stat(path)
	if err != nil {
		return err
	}

	// is this device and not char device?
	if pathInfo.Mode()&os.ModeDevice != 0 && pathInfo.Mode()&os.ModeCharDevice == 0 {
		return nil
	}

	return fmt.Errorf("path '%s' points to something other than block device", path)
}

func verifyFSDeviceAccess(path string) error {
	// TODO: verify access rights for qemu process to this path

	glog.V(4).Infof("verify local file system device access")
	pathInfo, err := os.Stat(path)
	if err != nil {
		return err
	}
	glog.V(4).Infof("***********verifyFSDeviceAccess**********************%v    : mode %v", pathInfo, pathInfo.Mode())
	return nil
	// // is this device and not char device?
	// if pathInfo.Mode()&os.ModeDevice != 0 && pathInfo.Mode()&os.ModeCharDevice == 0 {
	// 	return nil
	// }
	//
	// return fmt.Errorf("path '%s' points to something other than block device", path)
}
