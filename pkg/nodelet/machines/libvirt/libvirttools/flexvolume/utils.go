/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	"fmt"
	"os"
	"path/filepath"
)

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

func deviceType(path string) string {
	switch filepath.Ext(path) {
	case ".iso":
		return "raw"
	case ".qcow2", ".qcow":
		return "qcow2"
	case ".img", ".raw":
		return "raw"
	}
	return ""
}
