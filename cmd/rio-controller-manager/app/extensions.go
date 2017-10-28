/* Copyright (c) 2017 RioCorp Inc. */

package app

import (
	"gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
	assemblycreate "gitlab.com/rioos/beedi/pkg/controller/deployment"
)

func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		assemblyfactory.BurstReplicas,
	).Run(5, ctx.Stop)
	return true, nil
}

func startDeploymentController(ctx ControllerContext) (bool, error) {
	go assemblycreate.NewDeploymentController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyset-controller"),
		assemblycreate.BurstReplicas,
	).Run(5, ctx.Stop)
	return true, nil
}
