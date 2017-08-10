// +build !linux

// Copyright (c) 2017 RioCorp Inc.

package empty_dir

import (
	"gitlab.com/rioos/beedi/pkg/util/mount"
)

// realMountDetector pretends to implement mediumer.
type realMountDetector struct {
	mounter mount.Interface
}

func (m *realMountDetector) GetMountMedium(path string) (storageMedium, bool, error) {
	return mediumUnknown, false, nil
}
