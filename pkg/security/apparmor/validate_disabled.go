// Copyright (c) 2017 RioCorp Inc.

package apparmor

func init() {
	// If Kubernetes was not built for linux, apparmor is always disabled.
	isDisabledBuild = true
}
