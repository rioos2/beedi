/* Copyright (c) 2017 RioCorp Inc. */

package app

import (
	assemblycreate "gitlab.com/rioos/beedi/pkg/controller/assemblyset"
	"gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
)

func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		assemblyfactory.BurstReplicas,
	).Run(1, ctx.Stop)
	return true, nil
}

func startAssemblySetController(ctx ControllerContext) (bool, error) {
	go assemblycreate.NewAssemblySetController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyset-controller"),
		assemblycreate.BurstReplicas,
	).Run(1, ctx.Stop)
	// ).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
