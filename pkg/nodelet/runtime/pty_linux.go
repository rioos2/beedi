// +build linux

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package runtime

import (
	"os"
	"os/exec"

	"github.com/kr/pty"
)

func StartPty(c *exec.Cmd) (*os.File, error) {
	return pty.Start(c)
}
