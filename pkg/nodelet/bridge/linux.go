/* Copyright (c) 2017 RioCorp Inc. */

package bridge

import (
  "runtime"
	"gitlab.com/rioos/beedi/pkg/util/exec"
  "strings"
  "k8s.io/api/core/v1"
  "github.com/golang/glog"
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
      glog.V(4).Infof("Required binary /sbin/brctl is missing : %v",err)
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
      glog.V(4).Infof("Bridge show error : %v",err)
      return brs, err
    }
  }
  return l.parseBridges(strings.Split(string(sout), "\n")), nil
}

// func (l *linuxBridge) bridgeNet(name string) []string {
//   exe := exec.New()
//   switch runtime.GOOS {
//   case "linux":
//     if sout, err := exe.Command("/sbin/ifconfig", name).CombinedOutput(); err != nil {
//       glog.V(4).Infof("Bridge show error : %v",err)
//       return brs
//     }
//   }
// }

// func (l *linuxBridge) findBridgeNet(brs []v1.Bridge) []v1.Bridge {
//   newbrs := make([]v1.Bridge, 0)
//   for _, br := range brs {
//
//   }
//   return newbrs
// }

func (l *linuxBridge) parseBridges(lines []string) []v1.Bridge {
  brs := make([]v1.Bridge, 0)
  for _, line := range lines {
    chunks := strings.Fields(line)
    if len(chunks) > 2 && !strings.Contains(line, "bridge name") {
      d := v1.Bridge{BridgeType: "linux"}
      switch len(chunks) {
      case 3:
        d.BridgeName = chunks[0]
      case 4:
          d.BridgeName = chunks[0]
          d.PhysicalDevice = chunks[3]
      }
      brs = append(brs, d)
    }
  }
  return brs
}
