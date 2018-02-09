// +build !linux

// Copyright (c) 2018 Rio Advancement Inc.

package rionet

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
)

type rionetNetworkPlugin struct {
	network.NoopNetworkPlugin
}

func NewPlugin(networkPluginDir string) network.NetworkPlugin {
	return &rionetNetworkPlugin{}
}

func (plugin *rionetNetworkPlugin) Init(host network.Host, hairpinMode componentconfig.HairpinMode, nonMasqueradeCIDR string, mtu int) error {
	return fmt.Errorf("Rionet is not supported in this build")
}

func (plugin *rionetNetworkPlugin) Name() string {
	return "rionet"
}

func (plugin *rionetNetworkPlugin) SetUpPod(namespace string, name string, id riocontainer.ContainerID, annotations map[string]string) error {
	return fmt.Errorf("Rionet is not supported in this build")
}

func (plugin *rionetNetworkPlugin) TearDownPod(namespace string, name string, id riocontainer.ContainerID) error {
	return fmt.Errorf("Rionet is not supported in this build")
}

func (plugin *rionetNetworkPlugin) GetPodNetworkStatus(namespace string, name string, id riocontainer.ContainerID) (*network.PodNetworkStatus, error) {
	return nil, fmt.Errorf("Rionet is not supported in this build")
}
