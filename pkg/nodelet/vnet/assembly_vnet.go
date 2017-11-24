//Copyright 2017 The RioCorp Inc

package vnet

import (
	"fmt"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"net"
)

// AssemblyNetworkManager is an interface for adding and removing vnets for a given assembly.
type AssemblyNetworkManager interface {
	// Add implements vnet mappings.
	MatchAndAdd(assembly *corev1.Assembly) error
	// Remove cleans up matching vnet mappings
	MatchAndRemove(assembly *corev1.Assembly) error
}

type assemblyNetworkManager struct {
	networkMaps   *AssemblyNetworkMapping
	apiclient     clientset.Interface
	endpointClaim EndpointClaimer
}

func NewAssemblyNetworkManager(networkMappings *AssemblyNetworkMapping, apiclient clientset.Interface) AssemblyNetworkManager {
	return assemblyNetworkManager{
		networkMaps:   networkMappings,
		apiclient:     apiclient,
		endpointClaim: NewEndpointClaimer(apiclient),
	}
}

func (am assemblyNetworkManager) MatchAndAdd(assembly *corev1.Assembly) (err error) {
	ipassigner := make(map[string][]string, 0)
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
					ipassigner[network.NetworkType] = append(ipassigner[network.NetworkType], ip.String())
					assembly.ObjectMeta.Labels[bridge] = ip.String()
				}
			}
		}
	}
	err = am.endpointClaim.Claim(assembly, bridge, ipassigner)
	if err != nil {
		return err
	}

	return nil
}

func (am assemblyNetworkManager) MatchAndRemove(assembly *corev1.Assembly) (err error) {
	if am.networkMaps == nil {
		return nil
	}

	return nil
}

//
// endpoint := getEndpoints(assembly, ipassigner)
// result, err := am.apiclient.CoreV1().Endpoints("").Create(endpoint)
