// +build !linux

// Copyright (c) 2017 RioCorp Inc.

package resourcecontainer

import (
	"errors"
)

func RunInResourceContainer(containerName string) error {
	return errors.New("resource-only containers unsupported in this platform")
}
