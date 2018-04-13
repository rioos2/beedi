/* Copyright (c) 2018 Rio Advancement Inc. */

package nodelet

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	networking "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	//metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"net"
)

func NewInitializedBridgePluginMgr(
	nodelet *Nodelet,
	plugins []bridge.BridgePlugin,
) (*bridge.BridgeManager, error) {
	bridgePluginMgr := bridge.NewBridgeManager()

	if err := bridgePluginMgr.InitPlugins(plugins); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for NodeletBridgePluginMgr: %v", err)
	}
	return bridgePluginMgr, nil
}

func (kl *Nodelet) setNodeBridgeNetworkCondition(node *v1.Node) {
	allBridges := make([]v1.Bridge, 0)
	finalBridges := make([]v1.Bridge, 0)
	plugins := kl.bridgePluginMgr.GetPlugins()
	for name, plugin := range plugins {
		if plugin.IsNodeSupport() {
			provision, err := kl.bridgePluginMgr.GetProvisionablePluginByName(name)
			if err != nil {
				glog.V(4).Infof("error getting provisionable plugin %s : %v", name, err)
				continue
			}
			bridges, err := provision.NewBridgeGetter().GetBridges()
			if err != nil {
				glog.V(4).Infof("error getting %s bridges info : %v", name, err)
				continue
			}
			allBridges = append(allBridges, bridges...)
		}
	}
	finalBridges = SetNetworkTypes(allBridges)
	//currentTime := metav1.NewTime(kl.clock.Now())
	currentTime := kl.clock.Now().String()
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
		// To fix bridge field null register issue at api-server
		emptyBridges := append(emptyBridges, v1.Bridge{
			Type:         "rioos_sh/noop",
			NetworkTypes: []string{},
			Interfaces:   []string{},
		})
		node.SetBridges(emptyBridges)
	}
	node.RemoveCondition(v1.NodeNetworkReady)
	node.Status.Conditions = append(node.Status.Conditions, cond)
}

func SetNetworkTypes(allBridges []v1.Bridge) []v1.Bridge {
	finalBridges := make([]v1.Bridge, 0)
	mapIPs, _ := allLocalIPsWithoutLoopback()
	for _, bridge := range allBridges {
		if ips, ok := mapIPs[bridge.Name]; ok {
			bridge.NetworkTypes = findNetworkType(ips)
		} else if ips, ok = mapIPs[bridge.PhysicalDevice]; ok {
			bridge.NetworkTypes = findNetworkType(ips)
		} else {
			bridge.NetworkTypes = []string{}
		}
		finalBridges = append(finalBridges, bridge)
	}
	return finalBridges
}

func findNetworkType(ips []net.IP) []string {
	iptypes := []string{}
	for _, ip := range ips {
		if ip4 := ip.To4(); ip4 != nil {
			if (ip4[0] == 192 && ip4[1] <= 168) || ip4[0] == 10 || ip4[0] == 172 {
				iptypes = append(iptypes, networking.NetworkPrivateIPv4)
			} else {
				iptypes = append(iptypes, networking.NetworkPublicIPv4)
			}
		} else {
			iptypes = append(iptypes, networking.NetworkPrivateIPv6)
		}

	}
	return iptypes
}
