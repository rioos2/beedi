// +build !linux,!windows

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package cm

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
)

type unsupportedContainerManager struct {
}

func NewContainerManager(_ string, _ libdocker.Interface) ContainerManager {
	return &unsupportedContainerManager{}
}

func (m *unsupportedContainerManager) Start() error {
	return fmt.Errorf("Container Manager is unsupported in this build")
}
