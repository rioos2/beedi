/* Copyright (c) 2018 Rio Advancement Inc. */

package util

//DeviceUtil is a util for common device methods
type DeviceUtil interface {
	FindMultipathDeviceForDevice(disk string) string
}

type deviceHandler struct {
	get_io IoUtil
}

//NewDeviceHandler Create a new IoHandler implementation
func NewDeviceHandler(io IoUtil) DeviceUtil {
	return &deviceHandler{get_io: io}
}
