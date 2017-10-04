// +build !linux

/* Copyright (c) 2017 RioCorp Inc. */

package volume

func SetVolumeOwnership(mounter Mounter, fsGroup *int64) error {
	return nil
}
