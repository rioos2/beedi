/* Copyright (c) 2018 Rio Advancement Inc. */

package libvirttools

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"sync"
)

const (
	emulatorUserName = "libvirt-qemu"
)

var emulatorUser struct {
	sync.Mutex
	initialized bool
	uid, gid    int
}

// ChownForEmulator makes a file or directory owned by the emulator user.
func ChownForEmulator(filePath string) error {
	emulatorUser.Lock()
	defer emulatorUser.Unlock()
	if !emulatorUser.initialized {
		u, err := user.Lookup(emulatorUserName)
		if err != nil {
			return fmt.Errorf("can't find user %q: %v", emulatorUserName, err)
		}
		emulatorUser.uid, err = strconv.Atoi(u.Uid)
		if err != nil {
			return fmt.Errorf("bad uid %q for user %q: %v", u.Uid, emulatorUserName, err)
		}
		emulatorUser.gid, err = strconv.Atoi(u.Gid)
		if err != nil {
			return fmt.Errorf("bad gid %q for user %q: %v", u.Gid, emulatorUserName, err)
		}
	}
	if err := os.Chown(filePath, emulatorUser.uid, emulatorUser.gid); err != nil {
		return fmt.Errorf("can't set the owner of tapmanager socket: %v", err)
	}
	return nil
}
