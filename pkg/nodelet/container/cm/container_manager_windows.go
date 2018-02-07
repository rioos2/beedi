// +build windows

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package cm

import (
	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/cadvisor"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type containerManagerImpl struct {
	containerManagerStub
}

var _ ContainerManager = &containerManagerImpl{}

func (cm *containerManagerImpl) Start(_ *v1.Node, _ ActivePodsFunc) error {
	glog.V(2).Infof("Starting Windows stub container manager")
	return nil
}

func NewContainerManager(mountUtil mount.Interface, cadvisorInterface cadvisor.Interface, nodeConfig NodeConfig, failSwapOn bool, recorder record.EventRecorder) (ContainerManager, error) {
	return &containerManagerImpl{}, nil
}
