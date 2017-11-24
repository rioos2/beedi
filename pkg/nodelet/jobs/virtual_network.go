/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	// "fmt"
	// "strconv"

	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/portallocator"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
)

func AddVirtualNetworkInAssembly(assembly *v1.Assembly, apiclient clientset.Interface) error {
	vn := vnet.NewVirtualNetwork(assembly.Region(), apiclient)
	if err := vn.Get(); err != nil {
		return err
	}
	an := vnet.NewAssemblyNetworkManager(vnet.ConvertToAssemblyNetworkMapping(vn, assembly), apiclient)
	return an.MatchAndAdd(assembly)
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
