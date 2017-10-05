//Copyright 2017 The RioCorp Inc

package vnet


// AssemblyNetworkManager is an interface for adding and removing vnets for a given assembly.
type AssemblyNetworkManager interface {
	// Add implements vnet mappings.
	MatchAndAdd(assembly *Assembly) error
	// Remove cleans up matching vnet mappings
	MatchAndRemove(assembly *Assembly) error
}

type assemblyNetworkManager struct {
	networkMaps AssemblyNetworkMapping
	apiclient   clientset.Interface
}

func NewAssemblyNetworkManager(networkMappings *AssemblyNetworkMapping, apiclient clientset.Interface) *AssemblyNetworkManager {
	return &assemblyNetworkManager{
		networkMaps: networkMappings,
		apiclient:   apiclient,
	}
}

func (am *assemblyNetworkManager) MatchAndAdd(assembly *Assembly) (err error) {
	var error err

	if am.networkMaps == nil {
		return err //return error here.
	}

	for network := range am.networkMaps {
		alloc := NewIPAllocator(am.apiclient, network.SubnetIPRange)

		for bridge := range network.Bridges {
			if ip, err = alloc.Allocate(); err != nil {
				assembly.ObjectMeta.Labels[network.Bridges] = ip
			}
		}
	}

	if err != nil {
		return err
	}

	return nil
}

func (am *assemblyNetworkManager) MatchAndRemove(assembly *Assembly) (err error) {
	if am.networkMap == nil {
		return nil
	}

	return nil
}
