/* Copyright (c) 2018 Rio Advancement Inc. */

package bridge

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"runtime"
	"strings"
)

type linuxBridge struct {
}

const (
	LinuxPluginName = "riocorp.io/linux"
)

func ProbeLinuxBridgePlugin() BridgePlugin {
	return &linuxBridge{}
}

var _ BridgeProvisionable = &linuxBridge{}
var _ BridgePlugin = &linuxBridge{}
var _ BridgeGetter = &linuxBridge{}

func (l *linuxBridge) NewBridgeGetter() BridgeGetter {
	return l.new()
}

func (l *linuxBridge) new() *linuxBridge {
	return &linuxBridge{}
}

func (l *linuxBridge) GetPluginName() string {
	return LinuxPluginName
}

func (l *linuxBridge) IsNodeSupport() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/brctl").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/brctl is missing : %v", err)
			return false
		}
	}
	return true
}

func (l *linuxBridge) GetBridges() ([]v1.Bridge, error) {
	var sout []byte
	var err error
	brs := make([]v1.Bridge, 0)
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if sout, err = exe.Command("/sbin/brctl", "show").CombinedOutput(); err != nil {
			glog.V(4).Infof("Bridge show error : %v", err)
			return brs, err
		}
	}
	return l.parseBridges(strings.Split(string(sout), "\n")), nil
}

func (l *linuxBridge) parseBridges(lines []string) []v1.Bridge {
	brs := make([]v1.Bridge, 0)
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) > 2 && !strings.Contains(line, "bridge name") {
			d := v1.Bridge{Type: "linux", Interfaces: []string{}}
			switch len(chunks) {
			case 3:
				d.Name = chunks[0]
			case 4:
				d.Name = chunks[0]
				d.PhysicalDevice = chunks[3]
			case 1:
				d.Interfaces = append(d.Interfaces, chunks[0])
			}
			brs = append(brs, d)
		}
	}
	return brs
}
