/* Copyright (c) 2018 Rio Advancement Inc. */
package vnet

import (
	"fmt"
	"net"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/net/sets"
)

// NetworkMapping represents a network  (pub/private) selected in the UI for a machine or container
type NetworkMapping struct {
	Name          string
	SubnetIPRange string
	Netmask       string
	Gateway       string
	Bridge        string
	BridgeType    string
	NetworkType   string
	DNS           string
	IP            net.IP
	UsedBits      []int
	//TO-DO: MEGAM: container specific fields
	HostPort      int32
	ContainerPort int32
	Protocol      v1.Protocol
	HostIP        string
	Mac           string
}

// AssemblyNetworkMapping represents a assembly's network state and associated machine ip mappings
type AssemblyNetworkMapping struct {
	Account         string
	Name            string
	NetworkMappings []*NetworkMapping
	HostNetwork     bool
	IP              net.IP
}

var networkTypes = []string{nv1.NetworkPublicIPv4, nv1.NetworkPublicIPv6, nv1.NetworkPrivateIPv4, nv1.NetworkPrivateIPv6}

// ConvertToAssemblyNetworkMapping creates a AssemblyNetworkMapping from the network ips specified in the machine's
// as per datacenter.
func ConvertToAssemblyNetworkMapping(vn *VirtualNetworks, assembly *v1.Assembly) (*AssemblyNetworkMapping, error) {
	glog.V(4).Infof("create network for assembly %s", assembly.Name)
	networkMappings := make([]*NetworkMapping, 0)
	requestNets := grabNetworkTypes(assembly.Resources())
	for _, c := range requestNets {
		for _, network := range vn.networks {
			if c == network.NetworkType {
				var bridgeName string
				if len(network.BridgeHostsMap[vn.nodeId]) > 0 {
					bridgeName = network.BridgeHostsMap[vn.nodeId]
				} else {
					bridgeName = network.BridgeHostsMap["*"]
				}
				if supoort, bridge := networkBridgeVerify(vn.nodeBridges, network.NetworkType, bridgeName); supoort {
					networkMappings = append(networkMappings, &NetworkMapping{
						Name:          network.Id,
						SubnetIPRange: network.SubnetIP,
						Netmask:       network.Netmask,
						Gateway:       network.Gateway,
						NetworkType:   network.NetworkType,
						UsedBits:      network.UsedBits,
						DNS:           network.DNS,
						Bridge:        bridge.Name,
						BridgeType:    bridge.Type,
						Mac:           sets.NewMacAddress(),
						//TO-DO: MEGAM Open it up for containers
						//		HostPort:      port.HostPort,
						//		ContainerPort: port.ContainerPort,
						//		Protocol:      port.Protocol,
						//		HostIP:        port.HostIP,
					})
					break
				} else {
					return nil, fmt.Errorf("Requested network type (%s) doesn't support by node bridge network", c)
				}
			}
		}
	}

	if len(networkMappings) == 0 {
		return nil, fmt.Errorf("Requested network(s) (%v) is not available in node bridges for assembly (%s)", requestNets, assembly.Name)
	}

	return &AssemblyNetworkMapping{
		Account:         assembly.Account,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}, nil
}

func (anm *AssemblyNetworkMapping) NetworkMap() []rioruntime.Network {
	networks := make([]rioruntime.Network, 0)
	if len(anm.NetworkMappings) == 0 {
		return nil
	}

	for _, network := range anm.NetworkMappings {
		network := rioruntime.Network{
			Id:          network.Name,
			Bridge:      network.Bridge,
			SubnetIP:    network.SubnetIPRange,
			IP:          network.IP.String(),
			NetworkType: network.NetworkType,
			Netmask:     network.Netmask,
			Gateway:     network.Gateway,
			Mac:         network.Mac,
			BridgeType:  network.BridgeType,
			DNS:         network.DNS,
		}
		networks = append(networks, network)
	}

	return networks
}

func grabNetworkTypes(compCollection map[string]string) []string {
	m := make([]string, 0)
	for _, networkType := range networkTypes {
		if val, ok := compCollection[networkType]; ok && strings.ToLower(val) == "true" {
			m = append(m, networkType)
		}
	}
	return m
}

func bridgeName(m map[string]string) []string {
	v := make([]string, len(m))
	idx := 0
	for _, value := range m {
		v[idx] = value
		idx++
	}
	return v
}
