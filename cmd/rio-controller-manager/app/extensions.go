// Copyright (c) 2017 RioCorp Inc.

package app

import (
 "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
 "gitlab.com/rioos/beedi/pkg/controller/assemblycreate"
)


func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
  	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		assemblyfactory.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}


func startAssemblyCreateController(ctx ControllerContext) (bool, error) {
	go assemblycreate.NewAssemblyCreateController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblycreate-controller"),
		assemblycreate.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
