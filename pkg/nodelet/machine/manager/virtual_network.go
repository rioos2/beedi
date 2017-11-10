// Copyright (c) 2017 RioCorp Inc.

package machines

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/portallocator"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	"strconv"
)

func AddVirtualNetworkInAssembly(assembly *v1.Assembly, apiclient clientset.Interface) error {
	vn := vnet.NewVirtualNetwork(assembly.Region(), apiclient)
	if err := vn.Get(); err != nil {
		return err
	}
	an := vnet.NewAssemblyNetworkManager(vnet.ConvertToAssemblyNetworkMapping(vn, assembly), apiclient)
	return an.MatchAndAdd(assembly)
}

type portAllocator struct {
	hostIP      string
	vncProtocal string
	apiclient   clientset.Interface
	portRange   utilnet.PortRange
	alloc       *portallocator.PortAllocator
}

func NewPortAllocator(prange utilnet.PortRange, apiclient clientset.Interface, hostIP, vncProtocal string) *portAllocator {
	return &portAllocator{
		apiclient:   apiclient,
		portRange:   prange,
		vncProtocal: vncProtocal,
		hostIP:      hostIP,
		alloc:       portallocator.NewPortAllocator(prange),
	}
}

func (pa *portAllocator) AddVNCPortInAssembly(assembly *v1.Assembly) error {
	if assembly.Urls == nil {
		assembly.Urls = map[string]string{}
	}
	if port, err := pa.alloc.AllocateNext(); err != nil {
		return err
	} else {
		assembly.ObjectMeta.Labels["vnc_port"] = strconv.Itoa(port)
		assembly.Urls["vnc_console"] = fmt.Sprintf("%s://%s:%d", pa.vncProtocal, pa.hostIP, port)
	}
	return nil
}
