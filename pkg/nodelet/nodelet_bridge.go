/* Copyright (c) 2017 RioCorp Inc. */

package nodelet

import (
  "gitlab.com/rioos/beedi/pkg/nodelet/bridge"
  "fmt"
  "k8s.io/api/core/v1"
  "github.com/golang/glog"
  metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
  "net"
  networking "k8s.io/api/networking/v1"
)

func NewInitializedBridgePluginMgr(
	nodelet *Nodelet,
	plugins []bridge.BridgePlugin,
)(*bridge.BridgeManager, error) {
bridgePluginMgr := bridge.NewBridgeManager()

if err := bridgePluginMgr.InitPlugins(plugins); err != nil {
	return nil, fmt.Errorf("Could not initialize volume plugins for NodeletBridgePluginMgr: %v",err)
}
return bridgePluginMgr, nil
}

func (kl *Nodelet) setNodeBridgeNetworkCondition(node *v1.Node) {
  finalBridges := make([]v1.Bridge, 0)
	plugins := kl.bridgePluginMgr.GetPlugins()
  for name, plugin := range plugins {
    if plugin.IsNodeSupport() {
      provision, err := kl.bridgePluginMgr.GetProvisionablePluginByName(name)
      if err != nil {
        glog.V(4).Infof("error getting provisionable plugin %s : %v",name, err)
        continue
      }
      bridges, err := provision.NewBridgeGetter().GetBridges()
      if err != nil {
        glog.V(4).Infof("error getting %s bridges info : %v",name, err)
        continue
      }
      finalBridges = append(finalBridges, bridges...)
    }
  }
  mapIPs, _ := allLocalIPsWithoutLoopback()
  for _, bridge := range finalBridges {
    if ips, ok := mapIPs[bridge.BridgeName]; ok {
      bridge.NetworkType = findNetworkType(ips)
    }
  }
  currentTime := metav1.NewTime(kl.clock.Now())
  cond := v1.NodeCondition{Type: v1.NodeNetworkReady}
  if len(finalBridges) > 0 {
    cond.Status = v1.ConditionTrue
    cond.Message = "Nodelet Network bridges available"
    cond.Reason = "Network Bridge Available"
    cond.LastTransitionTime = currentTime
    cond.LastHeartbeatTime = currentTime
    node.SetBridges(finalBridges)
  } else {
    cond.Status = v1.ConditionFalse
    cond.Message = "Nodelet doesn't have any network bridges"
    cond.Reason = "Network Bridge Unavailable"
    cond.LastTransitionTime = currentTime
    cond.LastHeartbeatTime = currentTime
  }
  node.RemoveOldCondition(v1.NodeNetworkReady)
  node.Status.Conditions = append(node.Status.Conditions, cond)
}

func findNetworkType(ips []net.IP) string {
  // var iptypes []string
  for _, ip := range ips {
    if ip4 := ip.To4(); ip4 != nil {
    if ip4[0] == 192 || ip4[0] == 10 || ip4[0] == 172 {
        return networking.NetworkPrivateIPv4
    } else {
        return networking.NetworkPublicIPv4
    }
    } else {
        return networking.NetworkPrivateIPv6
    }

  }

  return ""
}
