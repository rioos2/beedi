/* Copyright (c) 2018 Rio Advancement Inc. */

package bridge

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/rio.io/client-go/openvswitch/ovs"
	"runtime"
)

type ovsBridge struct {
	client *ovs.Client
}

const (
	OpenVSwitchPluginName = "rioos.sh/openvswitch"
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
	c := ovs.New(ovs.Sudo()) // Prepend "sudo" to all commands.
	return &ovsBridge{c}
}

func (l *ovsBridge) GetBridges() ([]v1.Bridge, error) {
	brs := make([]v1.Bridge, 0)

	ovsBridge, err := l.client.VSwitch.Show()
	if err != nil {
		return brs, err
	}
	for _, ob := range ovsBridge {
		d := v1.Bridge{Name: ob.Name, Type: "openvswitch", Interfaces: []string{}}
		if len(ob.Ports) > 1 {
			for _, port := range ob.Ports {
				if port.Type != "internal" {
					d.Interfaces = append(d.Interfaces, port.Interface)
				}
			}
		}
		brs = append(brs, d)
	}
	if len(brs) <= 0 {
		fmt.Printf("openvswitch bridge list empty")
	}
	return brs, nil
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
