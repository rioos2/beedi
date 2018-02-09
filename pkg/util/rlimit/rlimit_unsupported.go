// +build !linux

// Copyright (c) 2018 Rio Advancement Inc.

package rlimit

import (
	"errors"
)

func RlimitNumFiles(maxOpenFiles uint64) error {
	return errors.New("SetRLimit unsupported in this platform")
}
