/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	"fmt"
	// "strconv"

	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/portallocator"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
)

type vnetAllocator struct {
	nodeID      string
	apiclient   clientset.Interface
	assemblyVnetMgr vnet.AssemblyNetworkManager
}

func NewVirtualNetworkAllocator(apiclient clientset.Interface, nodeID string) VnetManager {
  return &vnetAllocator{
		nodeID: nodeID,
		apiclient: apiclient,
		assemblyVnetMgr: vnet.NewAssemblyNetworkManager(apiclient),
	}
}

type VnetManager interface {
	SetNodeID(id string)
	AddVirtualNetworkInAssembly(assembly *v1.Assembly)  error
	AddVirtualNetworkInService(service *v1.Service)  error
}

func (va *vnetAllocator) SetNodeID(id string) {
	va.nodeID = id
}

func (va *vnetAllocator) AddVirtualNetworkInAssembly(assembly *v1.Assembly) error {
	vn := vnet.NewVirtualNetwork(assembly.Region(),va.nodeID, va.apiclient)
	if err := vn.Get(); err != nil {
		return err
	}
	return va.assemblyVnetMgr.MatchAndAdd(vnet.ConvertToAssemblyNetworkMapping(vn, assembly), assembly)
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
		apiclient:   apiclient,
		portRange:   prange,
		alloc:       portallocator.NewPortAllocator(prange),
	}
}

func (pa *portAllocator) GetNewVNCPort() (int, error) {
	return pa.alloc.AllocateNext()
}
