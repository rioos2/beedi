/* Copyright (c) 2018 Rio Advancement Inc. */

package app

import (
	"gitlab.com/rioos/beedi/pkg/controller/assembly"
)

func startAssemblyController(ctx ControllerContext) (bool, error) {
	go assembly.NewAssemblyController(
		ctx.InformerFactory.Core().V1().Assemblys(),
		//ctx.ClientBuilder.ClientOrDie("assembly-controller"),
		ctx.Client,
		assembly.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
