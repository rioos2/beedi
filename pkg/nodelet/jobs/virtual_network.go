/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	"fmt"
	// "strconv"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/portallocator"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
)

type vnetAllocator struct {
	nodeID          string
	apiclient       clientset.Interface
	assemblyVnetMgr vnet.AssemblyNetworkManager
}

func NewVirtualNetworkAllocator(apiclient clientset.Interface, nodeID string) VnetManager {
	return &vnetAllocator{
		nodeID:          nodeID,
		apiclient:       apiclient,
		assemblyVnetMgr: vnet.NewAssemblyNetworkManager(apiclient),
	}
}

type VnetManager interface {
	SetNodeID(id string)
	AddVirtualNetworkInAssembly(assembly *v1.Assembly) ([]rioruntime.Network, error)
	AddVirtualNetworkInService(service *v1.Service) error
}

func (va *vnetAllocator) SetNodeID(id string) {
	va.nodeID = id
}

func (va *vnetAllocator) AddVirtualNetworkInAssembly(assembly *v1.Assembly) ([]rioruntime.Network, error) {
	glog.Infof("add new virtual network to instance %s/%s ", assembly.Namespace, assembly.Name)
	networkMaps := make([]rioruntime.Network, 0)
	vn := vnet.NewVirtualNetwork(assembly.Region(), va.nodeID, va.apiclient)
	if err := vn.Get(); err != nil {
		return networkMaps, err
	}

	netMappping := vnet.ConvertToAssemblyNetworkMapping(vn, assembly)
	if len(netMappping.NetworkMappings) <= 0 {
		return networkMaps, fmt.Errorf("no network is available for assembly (%s) ", assembly.Id)
	}
	err := va.assemblyVnetMgr.MatchAndAdd(netMappping, assembly)

	if err != nil && len(netMappping.NetworkMappings) > 0 {
		return networkMaps, err
	} else {
		networkMaps = netMappping.NetworkMap()
	}
	return networkMaps, nil
}

func (va *vnetAllocator) AddVirtualNetworkInService(service *v1.Service) error {
	return fmt.Errorf("not yet implemented")
}

type PortManager interface {
	GetNewVNCPort() (int, error)
}

type portAllocator struct {
	hostIP      string
	vncProtocal string
	apiclient   clientset.Interface
	portRange   utilnet.PortRange
	alloc       *portallocator.PortAllocator
}

func NewPortAllocator(prange utilnet.PortRange, apiclient clientset.Interface) PortManager {
	return &portAllocator{
		apiclient: apiclient,
		portRange: prange,
		alloc:     portallocator.NewPortAllocator(prange),
	}
}

func (pa *portAllocator) GetNewVNCPort() (int, error) {
	return pa.alloc.AllocateNext()
}
