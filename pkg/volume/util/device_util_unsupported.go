// +build !linux

/* Copyright (c) 2017 RioCorp Inc. */

package util

// FindMultipathDeviceForDevice unsupported returns ""
func (handler *deviceHandler) FindMultipathDeviceForDevice(device string) string {
	return ""
}
