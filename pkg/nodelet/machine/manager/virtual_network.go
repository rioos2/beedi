// Copyright (c) 2017 RioCorp Inc.

package manager

import (

	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"k8s.io/api/core/v1"
)

func AddVirtualNetworkInAssembly(assembly *v1.Assembly, apiclient clientset.Interface) error {
	vn := vnet.NewVirtualNetwork(assembly.Region(), apiclient)
	an := vnet.NewAssemblyNetworkManager(vnet.ConvertToAssemblyNetworkMapping(vn, assembly), apiclient)
	return an.MatchAndAdd(assembly)
}
