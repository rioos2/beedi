// +build !linux

// Copyright (c) 2018 Rio Advancement Inc.

package selinux

// SELinuxEnabled always returns false on non-linux platforms.
func SELinuxEnabled() bool {
	return false
}

// realSELinuxRunner is the NOP implementation of the SELinuxRunner interface.
type realSELinuxRunner struct{}

var _ SELinuxRunner = &realSELinuxRunner{}

func (_ *realSELinuxRunner) Getfilecon(path string) (string, error) {
	return "", nil
}
