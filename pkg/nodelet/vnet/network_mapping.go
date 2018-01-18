/* Copyright (c) 2017 RioCorp Inc. */
package vnet

import (
	"math/rand"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

// NetworkMapping represents a network  (pub/private) selected in the UI for a machine or container
type NetworkMapping struct {
	Name            string
	SubnetIPRange   string
	Netmask         string
	Gateway         string
	Bridge          string
	BridgeType      string
	InterfaceTarget string
	NetworkType     string
	DNS             string
	IP              net.IP
	//TO-DO: MEGAM: container specific fields
	HostPort      int32
	ContainerPort int32
	Protocol      v1.Protocol
	HostIP        string
}

// AssemblyNetworkMapping represents a assembly's network state and associated machine ip mappings
type AssemblyNetworkMapping struct {
	Namespace       string
	Name            string
	NetworkMappings []*NetworkMapping
	HostNetwork     bool
	IP              net.IP
}

var networkTypes = []string{nv1.NetworkPublicIPv4, nv1.NetworkPublicIPv6, nv1.NetworkPrivateIPv4, nv1.NetworkPrivateIPv6}

// ConvertToAssemblyNetworkMapping creates a AssemblyNetworkMapping from the network ips specified in the machine's
// as per datacenter.
func ConvertToAssemblyNetworkMapping(vn *VirtualNetworks, assembly *v1.Assembly) *AssemblyNetworkMapping {
	glog.V(4).Infof("create network for assembly %s",assembly.Name)
	networkMappings := make([]*NetworkMapping, 0)
	for c, _ := range grabNetworkTypes(assembly.Resources()) {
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
						Name:            network.Id,
						SubnetIPRange:   network.SubnetIP,
						Netmask:         network.Netmask,
						Gateway:         network.Gateway,
						NetworkType:     network.NetworkType,
						DNS:             network.DNS,
						Bridge:          bridge.Name,
						BridgeType:      bridge.Type,
						InterfaceTarget: bridge.NextInterface(),
						//TO-DO: MEGAM Open it up for containers
						//		HostPort:      port.HostPort,
						//		ContainerPort: port.ContainerPort,
						//		Protocol:      port.Protocol,
						//		HostIP:        port.HostIP,
					})
					break
				} else {
					fmt.Printf("\n requested network (%s) doesn't support by node bridge network", c)
				}
			}
		}
	}

	return &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
}

func (anm *AssemblyNetworkMapping) NetworkMap() []rioruntime.Network {
	networks := make([]rioruntime.Network, 0)
	if len(anm.NetworkMappings) == 0 {
		return nil
	}

	for i, network := range anm.NetworkMappings {
		mac := genMac()
		prefix_no := strconv.Itoa(i)
		network := rioruntime.Network{
			Id:          prefix_no,
			Bridge:      network.Bridge,
			IP:          network.IP.String(),
			NetworkType: network.NetworkType,
			Netmask:     network.Netmask,
			Gateway:     network.Gateway,
			Mac:         mac,
			BridgeType:  network.BridgeType,
			DNS:         network.DNS,
			InterfaceTarget: network.InterfaceTarget,
		}
		networks = append(networks, network)
	}

	return networks
}

func grabNetworkTypes(compCollection map[string]string) map[string]string {
	m := make(map[string]string)
	for _, networkType := range networkTypes {
		if val, ok := compCollection[networkType]; ok {
			m[networkType] = val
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

func genMac() string {
	// Reference: https://access.redhat.com/documentation/en-US/Red_Hat_Enterprise_Linux/5/html/Virtualization/sect-Virtualization-Tips_and_tricks-Generating_a_new_unique_MAC_address.html
	mac := [6]byte{}
	mac[0] = byte(52)
	mac[1] = byte(54)
	mac[2] = 0x3e

	// Make sure we have a good seed right now, not sure it is the best way for that
	rand.Seed(time.Now().UTC().UnixNano())
	mac[3] = byte(rand.Intn(255))
	mac[4] = byte(rand.Intn(255))
	mac[5] = byte(rand.Intn(255))
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
}
