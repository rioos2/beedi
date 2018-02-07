/* Copyright (c) 2018 Rio Advancement Inc. */

package bridge

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"runtime"
)

type ovsBridge struct {
}

const (
	OpenVSwitchPluginName = "riocorp.io/openvswitch"
)

func ProbeOVSBridgePlugin() BridgePlugin {
	return &ovsBridge{}
}

var _ BridgeProvisionable = &ovsBridge{}
var _ BridgePlugin = &ovsBridge{}
var _ BridgeGetter = &ovsBridge{}

func (l *ovsBridge) NewBridgeGetter() BridgeGetter {
	return l.new()
}

func (l *ovsBridge) new() *ovsBridge {
	return &ovsBridge{}
}

func (l *ovsBridge) GetBridges() ([]v1.Bridge, error) {
	brs := make([]v1.Bridge, 0)
	return brs, fmt.Errorf("not yet implemented")
}

func (l *ovsBridge) GetPluginName() string {
	return OpenVSwitchPluginName
}

func (l *ovsBridge) IsNodeSupport() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/usr/bin/ovs-vsctl").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /usr/bin/ovs-vsctl is missing : %v", err)
			return false
		}
	}
	return true
}
