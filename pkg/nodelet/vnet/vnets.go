// Copyright 2017 The RioCorp Inc

package vnet

import (
	"fmt"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type VirtualNetworks struct {
	id          string
	nodeId      string
	apiclient   clientset.Interface
	networks    []*v1.Network
	nodeBridges []corev1.Bridge
}

func NewVirtualNetwork(id, nodeId string, apiclient clientset.Interface) *VirtualNetworks {
	return &VirtualNetworks{
		id:        id,
		nodeId:    nodeId,
		apiclient: apiclient,
	}
}

func (v *VirtualNetworks) Get() error {
	if dm, err := v.get(); err != nil {
		return err
	} else {
		networks := make([]*v1.Network, 0)
		if node, err := v.getNode(); err != nil {
			return err
		} else {
			v.nodeBridges = node.GetBrides()
		}
		netList, err := v.listNetwork()
    if err != nil {
			return err
		}
		for _, dn := range dm.Networks {
			if vnet, err := v.ensureNetwork(netList, dn); err != nil {
				return err
			} else {
				// if supoort, _ := networkVerify(v.nodeBridges, vnet.NetworkType); supoort {
					networks = append(networks, vnet)
				// }
			}
			v.networks = networks
		}
	}
	return nil
}

func networkVerify(bridges []corev1.Bridge, nettype string) (bool, corev1.Bridge) {
	for _, br := range bridges {
		if slice.ContainsString(br.NetworkTypes, nettype) {
			return true, br
		}
	}
	return false, corev1.Bridge{}
}

// TODO: RioOS have to fix with bridgeHost record
// func networkVerifyBridge(bridges []corev1.Bridge, nodeAddress[]string, hostBridges map[string]string) (bool, corev1.Bridge) {
// 	for _, br := range bridges {
// 		if slice.ContainsString(br.NetworkTypes, nettype) {
// 			return true, br
// 		}
// 	}
// 	return false, corev1.Bridge{}
// }

func (v *VirtualNetworks) get() (*dcv1.Datacenter, error) {
	dcList, err := v.apiclient.DatacenterV1().Datacenters().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _,item := range dcList.Items {
		if item.Name == v.id {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("cloud not find region (%s)",v.id)
}

func (v *VirtualNetworks) getNode() (*corev1.Node, error) {
	return v.apiclient.CoreV1().Nodes().Get(v.nodeId, metav1.GetOptions{})
}

// Temptrary fix until Network SHOW ready at api server
// func (v *VirtualNetworks) ensureNetwork(networkID string) (*v1.Network, error) {
// 	return v.apiclient.NetworkingV1().Network().Get(networkID, metav1.GetOptions{})
// }

func (v *VirtualNetworks) ensureNetwork(netList *v1.NetworkList, networkID string) (*v1.Network, error) {
	for _, item := range netList.Items {
		if item.Id == networkID {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("no network (%s) not found ",networkID)
}

func (v *VirtualNetworks) listNetwork() (*v1.NetworkList, error) {
	return v.apiclient.NetworkingV1().Network().List(metav1.ListOptions{})
}


func (v *VirtualNetworks) ConvertToEndpointNetworkMapping(assembly *v1.Assembly) *AssemblyNetworkMapping {
	networkMappings := make([]*NetworkMapping, 0)
	if assembly.Spec == nil {
		return nil
	}
	netList, err := v.getNetworks(assembly.Spec.Endpoints.Subsets)
	if err != nil {
		return nil
	}
	for ip, network := range netList {
		if c == network.NetworkType {
			// if supoort, bridge := networkVerify(vn.nodeBridges, network.NetworkType); supoort {
				networkMappings = append(networkMappings, &NetworkMapping{
					Name:          network.Id,
					SubnetIPRange: network.SubnetIP,
					Netmask:       network.Netmask,
					Gateway:       network.Gateway,
					NetworkType:   network.NetworkType,
					// Bridge:        bridge.Name,
					// BridgeType:    bridge.Type,
					//TO-DO: MEGAM Open it up for containers
					//		HostPort:      port.HostPort,
					//		ContainerPort: port.ContainerPort,
					//		Protocol:      port.Protocol,
					//		HostIP:        port.HostIP,
					IP: net.ParseIP(ip),
				})

			// } else {
			// 	fmt.Printf("requested network (%s) doesn't support by node bridge network", c)
			// }
		}
	}
	return &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
}

func (v *VirtualNetworks) getNetworks(endpoints v1.EndpointSubset) (map[string]*nv1.Network, error) {
	ns := make(map[string]*nv1.Network, 0)
	nsList, err := v.listNetwork()
	if err != nil {
		return ns, err
	}
	for _, addr := range endpoints.Addresses {
		if n := v.getNetwork(nsList, addr.Name); n != nil {
			ns[addr.IP] = n
		}
	}
	if len(ns) == 0 {
		return ns, fmt.Errorf("no network available for assembly")
	}
	return ns, nil
}

func (anm *VirtualNetworks) getNetwork(ns *nv1.NetworkList, id string) *nv1.Network {
	for _, n := range ns.Items {
		if n.Id == id {
			return &n
		}
	}
	return nil
}
