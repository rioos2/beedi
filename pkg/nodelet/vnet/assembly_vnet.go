//Copyright 2017 The RioCorp Inc

package vnet

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"net"
)

// AssemblyNetworkManager is an interface for adding and removing vnets for a given assembly.
type AssemblyNetworkManager interface {
	// Add implements vnet mappings.
	MatchAndAdd(assembly *v1.Assembly) error
	// Remove cleans up matching vnet mappings
	MatchAndRemove(assembly *v1.Assembly) error
}

type assemblyNetworkManager struct {
	networkMaps *AssemblyNetworkMapping
	apiclient   clientset.Interface
}

func NewAssemblyNetworkManager(networkMappings *AssemblyNetworkMapping, apiclient clientset.Interface) AssemblyNetworkManager {
	return assemblyNetworkManager{
		networkMaps: networkMappings,
		apiclient:   apiclient,
	}
}

func (am assemblyNetworkManager) MatchAndAdd(assembly *v1.Assembly) (err error) {
	if am.networkMaps == nil {
		return fmt.Errorf("no networks found to add ips")
	}

	for _, network := range am.networkMaps.NetworkMappings {
		if _, cidr, err := net.ParseCIDR(network.SubnetIPRange); err != nil {

			alloc := NewIPAllocator(am.apiclient, cidr)

			for _, bridge := range network.Bridges {
				if ip, err := alloc.Allocate(); err != nil {
					// HandleError
				} else {
					assembly.ObjectMeta.Labels[bridge] = ip.String()
				}

			}
		}
	}

	if err != nil {
		return err
	}

	return nil
}

func (am assemblyNetworkManager) MatchAndRemove(assembly *v1.Assembly) (err error) {
	if am.networkMaps == nil {
		return nil
	}

	return nil
}
