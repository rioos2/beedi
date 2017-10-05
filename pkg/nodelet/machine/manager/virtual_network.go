// Copyright (c) 2017 RioCorp Inc.

package manager

import (
	"fmt"
	"net"
	"time"

	clientset "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"k8s.io/api/core/v1"

	"gitlab.com/rioos/beedi/pkg/registry/core/rangeallocation"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/ipallocator"
)

func AddVirtualNetworkInAssembly(assembly *v1.Assembly, apiclient clientset.Interface) error {
	vn, err := vnet.NewVirtualNetwork(assembly.Region(), apiclient)
	if err != nil {
		return err
	}

	asn, err := ConvertToAssemblyNetworkMapping(vn, assembly)
	if err != nil {
		return err
	}

	an, err := vnet.NewAssemblyNetworkManager(asn, apiclient)
	if err != nil {

	}

	return an.MatchAndAdd(assembly)

}
