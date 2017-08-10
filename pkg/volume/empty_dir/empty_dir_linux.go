// +build linux

// Copyright (c) 2017 RioCorp Inc.

package empty_dir

import (
	"fmt"
	"syscall"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/util/mount"
)

// Defined by Linux - the type number for tmpfs mounts.
const linuxTmpfsMagic = 0x01021994

// realMountDetector implements mountDetector in terms of syscalls.
type realMountDetector struct {
	mounter mount.Interface
}

func (m *realMountDetector) GetMountMedium(path string) (storageMedium, bool, error) {
	glog.V(5).Infof("Determining mount medium of %v", path)
	notMnt, err := m.mounter.IsLikelyNotMountPoint(path)
	if err != nil {
		return 0, false, fmt.Errorf("IsLikelyNotMountPoint(%q): %v", path, err)
	}
	buf := syscall.Statfs_t{}
	if err := syscall.Statfs(path, &buf); err != nil {
		return 0, false, fmt.Errorf("statfs(%q): %v", path, err)
	}

	glog.V(5).Infof("Statfs_t of %v: %+v", path, buf)
	if buf.Type == linuxTmpfsMagic {
		return mediumMemory, !notMnt, nil
	}
	return mediumUnknown, !notMnt, nil
}
