// Copyright (c) 2017 RioCorp Inc.

package apparmor

func init() {
	// If Rioos was not built for linux, apparmor is always disabled.
	isDisabledBuild = true
}
