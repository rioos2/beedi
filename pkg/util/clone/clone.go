package clone

import (

// "github.com/golang/glog"
// "gitlab.com/rioos/beedi/pkg/util/exec"
)

const (
	// Default mount command if mounter path is not specified
	defaultCloneCommand = "cp"
	defaultMoveCommand  = "mv"
)

type Interface interface {
	// Mount mounts source to target as fstype with given options.
	Clone(source string, target string) error
	// Unmount unmounts given target.
	Move(source string, target string) error

	Remove(target string, force bool) error
}

// Compile-time check to ensure all Mounter implementations satisfy
// the mount interface
var _ Interface = &Cloner{}

// New returns a mount.Interface for the current system.
// It provides options to override the default mounter behavior.
// mounterPath allows using an alternative to `/bin/mount` for mounting.
func New() Interface {
	return &Cloner{}
}
