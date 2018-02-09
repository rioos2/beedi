// +build windows

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package cm

import (
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
)

// no-op
type containerManager struct {
}

func NewContainerManager(_ string, _ libdocker.Interface) ContainerManager {
	return &containerManager{}
}

func (m *containerManager) Start() error {
	return nil
}
