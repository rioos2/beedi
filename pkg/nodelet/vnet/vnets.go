// Copyright (c) 2018 Rio Advancement Inc

package vnet

import (
	"fmt"
	"net"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/apis/networking/v1"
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

func NewVirtualNetwork(id, nodeID string, nodeBridges []corev1.Bridge, apiclient clientset.Interface) *VirtualNetworks {
	return &VirtualNetworks{
		id:          id,
		nodeId:      nodeID,
		nodeBridges: nodeBridges,
		apiclient:   apiclient,
	}
}

func (v *VirtualNetworks) Get() error {
	fmt.Printf("get networks for the region (%s)", v.id)
	if dm, err := v.get(); err != nil {
		return err
	} else {
		networks := make([]*v1.Network, 0)
		netList, err := v.listNetwork()
		if err != nil {
			return err
		}

		for _, dn := range dm.Networks {
			if vnet, err := v.ensureNetwork(netList, dn); err != nil {
				return err
			} else {
				// TODO: have to open this checking
				var bridgeName string
				if len(vnet.BridgeHostsMap[v.nodeId]) > 0 {
					bridgeName = vnet.BridgeHostsMap[v.nodeId]
				} else {
					bridgeName = vnet.BridgeHostsMap["*"]
				}
				if len(bridgeName) > 0 {
					if supoort, _ := networkBridgeVerify(v.nodeBridges, vnet.NetworkType, bridgeName); supoort {
						networks = append(networks, vnet)
					}
				} else {
					glog.Infof("node [%s] doesn't support network %s/%v", v.nodeId, vnet.Id, vnet.NetworkType)
				}
			}
		}
		v.networks = networks
	}
	if len(v.networks) <= 0 {
		return fmt.Errorf("no network support by node with networktype and bridge-name ")
	}
	return nil
}

func networkBridgeVerify(bridges []corev1.Bridge, nettype, bridgeName string) (bool, corev1.Bridge) {
	for _, br := range bridges {
		if bridgeName == br.Name && slice.ContainsString(br.NetworkTypes, nettype) {
			return true, br
		}
	}
	return false, corev1.Bridge{}
}

func networkVerify(bridges []corev1.Bridge, nettype string) (bool, corev1.Bridge) {
	for _, br := range bridges {
		if slice.ContainsString(br.NetworkTypes, nettype) {
			return true, br
		}
	}
	return false, corev1.Bridge{}
}

func (v *VirtualNetworks) get() (*dcv1.Datacenter, error) {
	dcList, err := v.apiclient.DatacenterV1().Datacenters().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, item := range dcList.Items {
		if item.Name == v.id {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("cloud not find region (%s)", v.id)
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
	return nil, fmt.Errorf("no network (%s) not found ", networkID)
}

func (v *VirtualNetworks) listNetwork() (*v1.NetworkList, error) {
	return v.apiclient.NetworkingV1().Network().List(metav1.ListOptions{})
}

func (vn *VirtualNetworks) ConvertToEndpointNetworkMapping(assembly *corev1.Assembly) (*AssemblyNetworkMapping, error) {
	networkMappings := make([]*NetworkMapping, 0)
	if assembly.Spec == nil {
		return nil, fmt.Errorf("assembly endpoints empty")
	}
	err := vn.Get()
	if err != nil {
		return nil, err
	}
	netList, macMap, err := vn.getNetworks(assembly.Spec.Endpoints.Subsets)
	if err != nil {
		return nil, err
	}
	for ip, network := range netList {
		// if supoort, bridge := networkVerify(vn.nodeBridges, network.NetworkType); supoort {
		networkMappings = append(networkMappings, &NetworkMapping{
			Name:          network.Id,
			SubnetIPRange: network.SubnetIP,
			Netmask:       network.Netmask,
			Gateway:       network.Gateway,
			NetworkType:   network.NetworkType,
			DNS:           network.DNS,
			Mac:           macMap[ip],
			// Bridge:          bridge.Name,
			// BridgeType:      bridge.Type,
			// InterfaceTarget: bridge.NextInterface(),
			//TO-DO: MEGAM Open it up for containers
			//		HostPort:      port.HostPort,
			//		ContainerPort: port.ContainerPort,
			//		Protocol:      port.Protocol,
			//		HostIP:        port.HostIP,
			IP: net.ParseIP(ip),
		})
		// } else {
		// 	fmt.Printf("requested network (%v) doesn't support by node bridge network", network.NetworkType)
		// }
	}
	return &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}, nil
}

func (v *VirtualNetworks) getNetworks(endpoints corev1.EndpointSubset) (map[string]*v1.Network, map[string]string, error) {
	ns := make(map[string]*v1.Network, 0)
	macAddress := make(map[string]string, 0)

	for _, addr := range endpoints.Addresses {
		if n := v.getNetwork(v.networks, addr.Name); n != nil {
			ns[addr.IP] = n
			macAddress[addr.IP] = addr.MacAddress
		}
	}
	if len(ns) == 0 {
		return ns, macAddress, fmt.Errorf("No network available for endpoints")
	}
	return ns, macAddress, nil
}

func (anm *VirtualNetworks) getNetwork(ns []*v1.Network, id string) *v1.Network {
	for _, n := range ns {
		if n.Id == id {
			return n
		}
	}
	return nil
}
