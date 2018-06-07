/* Copyright (c) 2018 Rio Advancement Inc. */

package path

import (
	"os"
	"path/filepath"
)

const (
	defaultRioosHome = "/var/lib/rioos/"
)

func GetRioHome() string {
	var riohome string

	if os.Getenv("RIOOS_HOME") != "" {
		riohome = os.Getenv("RIOOS_HOME")
	} else {
		riohome = defaultRioosHome
	}

	return riohome
}

func PathWithPrefix(suffixes ...string) string {
	paths := []string{GetRioHome()}
	return filepath.Join(append(paths, suffixes...)...)
}
