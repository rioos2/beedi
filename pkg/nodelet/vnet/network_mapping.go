package vnet

import (
	"net"

	"k8s.io/api/core/v1"
)

// NetworkMapping represents a network  (pub/private) selected in the UI for a machine or container
type NetworkMapping struct {
	Name          string
	SubnetIPRange string
	Netmask       string
	Gateway       string
	Bridges       []string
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

// ConvertToAssemblyNetworkMapping creates a AssemblyNetworkMapping from the network ips specified in the machine's
// as per datacenter.
func ConvertToAssemblyNetworkMapping(vn *VirtualNetworks, assembly *v1.Assembly) *AssemblyNetworkMapping {
	networkMappings := make([]*NetworkMapping, 0)
	for _, c := range assembly.networks {
		for _, network := range vn.Networks {
			if c == network.NetworkType {
				networkMappings = append(networkMappings, &NetworkMapping{
					Name:          network.Name,
					SubnetIPRange: network.SubnetIP,
					Netmask:       network.Netmask,
					Gateway:       network.Gateway,
					Bridges:       network.BridgeHostsMap.values,
					//TO-DO: MEGAM Open it up for containers
					//		HostPort:      port.HostPort,
					//		ContainerPort: port.ContainerPort,
					//		Protocol:      port.Protocol,
					//		HostIP:        port.HostIP,
				})
			}
		}
	}

	return &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
}
