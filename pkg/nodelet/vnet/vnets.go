// Copyright 2017 The RioCorp Inc

package vnet

import (
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type VirtualNetworks struct {
	id        string
	apiclient clientset.Interface
	networks  []*v1.Network
}

func NewVirtualNetwork(id string, apiclient clientset.Interface) *VirtualNetworks {
	return &VirtualNetworks{
		id:        id,
		apiclient: apiclient,
	}
}

func (v *VirtualNetworks) Get() error {
	if dm, err := v.get(); err != nil {
		return err
	} else {
		networks := make([]*v1.Network, 0)

		for _, dn := range dm.Networks {
			if vnet, err := v.ensureNetwork(dn); err != nil {
				return err
			} else {
				networks = append(networks, vnet)
			}
		}
		v.networks = networks
	}

	return nil
}

func (v *VirtualNetworks) get() (*dcv1.Datacenter, error) {
	dc, err := v.apiclient.DatacenterV1().Datacenters().Get(v.id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return dc, nil
}

func (v *VirtualNetworks) ensureNetwork(networkID string) (*v1.Network, error) {
	return v.apiclient.NetworkingV1().Network().Get(networkID, metav1.GetOptions{})
}
