/* Copyright (c) 2018 Rio Advancement Inc */

package nodemetrics

import (
	"path"

	"github.com/prometheus/procfs"
	"gopkg.in/alecthomas/kingpin.v2"
)

var (
	// The path of the proc filesystem.
	procPath = kingpin.Flag("path.procfs", "procfs mountpoint.").Default(procfs.DefaultMountPoint).String()
	sysPath  = kingpin.Flag("path.sysfs", "sysfs mountpoint.").Default("/sys").String()
)

func procFilePath(name string) string {
	return path.Join(procfs.DefaultMountPoint, name)
}

func sysFilePath(name string) string {
	return path.Join(*sysPath, name)
}
