// +build !linux

/* Copyright (c) 2018 Rio Advancement Inc. */

package util

// FindMultipathDeviceForDevice unsupported returns ""
func (handler *deviceHandler) FindMultipathDeviceForDevice(device string) string {
	return ""
}
