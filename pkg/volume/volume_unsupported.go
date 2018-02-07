// +build !linux

/* Copyright (c) 2018 Rio Advancement Inc. */

package volume

func SetVolumeOwnership(mounter Mounter, fsGroup *int64) error {
	return nil
}
