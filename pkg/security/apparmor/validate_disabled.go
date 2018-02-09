// Copyright (c) 2018 Rio Advancement Inc.

package apparmor

func init() {
	// If Rioos was not built for linux, apparmor is always disabled.
	isDisabledBuild = true
}
