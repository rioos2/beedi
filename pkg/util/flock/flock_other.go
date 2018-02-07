// +build !linux,!darwin,!freebsd,!openbsd,!netbsd,!dragonfly

// Copyright (c) 2018 Rio Advancement Inc.

package flock

// Acquire is not implemented on non-unix systems.
func Acquire(path string) error {
	return nil
}
