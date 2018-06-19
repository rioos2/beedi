/* Copyright (c) 2018 Rio Advancement Inc. */

package util

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// getNestedMountpoints returns a list of mountpoint directories that should be created
// for the volume indicated by name.
// note: the returned list is relative to baseDir
func getNestedMountpoints(name, baseDir string, assembly v1.Assembly) ([]string, error) {
	var retval []string
	checkContainer := func(container *v1.Container) error {
		var allMountPoints []string // all mount points in this container
		var myMountPoints []string  // mount points that match name
		for _, vol := range container.VolumeMounts {
			cleaned := filepath.Clean(vol.MountPath)
			allMountPoints = append(allMountPoints, cleaned)
			if vol.Name == name {
				myMountPoints = append(myMountPoints, cleaned)
			}
		}
		sort.Strings(allMountPoints)
		parentPrefix := ".." + string(os.PathSeparator)
		// Examine each place where this volume is mounted
		for _, myMountPoint := range myMountPoints {
			if strings.HasPrefix(myMountPoint, parentPrefix) {
				// Don't let a container trick us into creating directories outside of its rootfs
				return fmt.Errorf("Invalid container mount point %v", myMountPoint)
			}
			myMPSlash := myMountPoint + string(os.PathSeparator)
			// The previously found nested mountpoint (or "" if none found yet)
			prevNestedMP := ""
			// examine each mount point to see if it's nested beneath this volume
			// (but skip any that are double-nested beneath this volume)
			// For example, if this volume is mounted as /dir and other volumes are mounted
			//              as /dir/nested and /dir/nested/other, only create /dir/nested.
			for _, mp := range allMountPoints {
				if !strings.HasPrefix(mp, myMPSlash) {
					continue // skip -- not nested beneath myMountPoint
				}
				if prevNestedMP != "" && strings.HasPrefix(mp, prevNestedMP) {
					continue // skip -- double nested beneath myMountPoint
				}
				// since this mount point is nested, remember it so that we can check that following ones aren't nested beneath this one
				prevNestedMP = mp + string(os.PathSeparator)
				retval = append(retval, mp[len(myMPSlash):])
			}
		}
		return nil
	}
	container := assembly.ContainerV1(assembly.GetImageName())
	if err := checkContainer(container); err != nil {
		return nil, err
	}
	return retval, nil
}

// MakeNestedMountpoints creates mount points in baseDir for volumes mounted beneath name
func MakeNestedMountpoints(name, baseDir string, assembly v1.Assembly) error {
	dirs, err := getNestedMountpoints(name, baseDir, assembly)
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		err := os.MkdirAll(path.Join(baseDir, dir), 0755)
		if err != nil {
			return fmt.Errorf("Unable to create nested volume mountpoints: %v", err)
		}
	}
	return nil
}
