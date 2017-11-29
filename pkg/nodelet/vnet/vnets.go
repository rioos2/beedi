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
