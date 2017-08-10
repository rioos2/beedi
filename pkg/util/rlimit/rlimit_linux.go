// +build linux

// Copyright (c) 2017 RioCorp Inc.

package rlimit

import (
	"syscall"
)

func RlimitNumFiles(maxOpenFiles uint64) {
	syscall.Setrlimit(syscall.RLIMIT_NOFILE, &syscall.Rlimit{Max: maxOpenFiles, Cur: maxOpenFiles})
}
