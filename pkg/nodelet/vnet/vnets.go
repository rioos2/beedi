// Copyright 2017 The RioCorp Inc

package vnet

import (
	"net"

	clientset "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"

	dcv1 "k8s.io/api/core/v1"
	"k8s.io/api/networking/v1"
)

type VirtualNetworks struct {
	id        String
	apiclient clientset.Interface
	network   []*v1.Network
}

func NewVirtualNetwork(id String, apiclient clientset.Interface) *VirtualNetworks {
	&VirtualNetworks{
		id:        id,
		apiclient: clientset,
	}
}

func (d *VirtualNetworks) Get() error {
	if dm, err := d.get(); err != nil {
		return err

		networks := make([]*v1.Network, 0)

		for dn := range dm.networks {
			if vnet, err := ensureNetwork(dn); err != nil {
				append(nets, vnet)
			} else {
				return nil, err
			}
		}
		dn.networks = networks
	}

	return nil
}

func (d *VirtualNetworks) get() (*dcv1.Datacenter, error) {
	dc, err := d.apiclient.DatacenterV1().Datacenters().Get(d.id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return dc, nil
}

func (d *VirtualNetworks) ensureNetwork(networkID String) (Network, error) {
	return d.clientset.NetworkingV1().Network().Get(networkID, metav1.GetOptions{})
}
