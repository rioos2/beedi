/* Copyright (c) 2018 Rio Advancement Inc. */

package app

import (
	buildgenerator "gitlab.com/rioos/beedi/pkg/build/generator"
	"gitlab.com/rioos/beedi/pkg/controller/assembly"
	buildcontroller "gitlab.com/rioos/beedi/pkg/controller/build"
	"gitlab.com/rioos/beedi/pkg/controller/buildconfig"
	"gitlab.com/rioos/beedi/pkg/controller/secret"
)

func startAssemblyController(ctx ControllerContext) (bool, error) {
	go assembly.NewAssemblyController(
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.Client,
		assembly.BurstReplicas,
	).Run(1, ctx.Stop)
	return true, nil
}

func startBuildConfigController(ctx ControllerContext) (bool, error) {
	buildGenerator := &buildgenerator.BuildGenerator{
		Client: buildgenerator.Client{
			Builds:          ctx.Client.BuildV1(),
			BuildConfigs:    ctx.Client.BuildV1(),
			ImageReferences: ctx.Client.BuildV1(),
			ImageMarks:      ctx.Client.BuildV1(),
		},
		ServiceAccounts: ctx.Client.CoreV1(),
		Secrets:         ctx.Client.CoreV1(),
	}
	go buildconfig.NewBuildConfigController(
		ctx.InformerFactory.Build().V1().BuildConfigs(),
		ctx.Client,
		buildGenerator,
	).Run(2, ctx.Stop)
	return true, nil
}

func startBuildController(ctx ControllerContext) (bool, error) {
	buildControllerParams := &buildcontroller.BuildControllerParams{
		BuildInformer:          ctx.InformerFactory.Build().V1().Builds(),
		BuildConfigInformer:    ctx.InformerFactory.Build().V1().BuildConfigs(),
		AssemblyInformer:       ctx.InformerFactory.Core().V1().Assemblys(),
		SecretInformer:         ctx.InformerFactory.Core().V1().Secrets(),
		ImageReferenceInformer: ctx.InformerFactory.Build().V1().ImageReferences(),
		AranClient:             ctx.Client,
	}

	go buildcontroller.NewBuildController(buildControllerParams).Run(2, ctx.Stop)

	return true, nil
}

func startSecretController(ctx ControllerContext) (bool, error) {
	go secret.NewSecretController(
		ctx.InformerFactory.Core().V1().Secrets(),
		ctx.Client,
	).Run(1, ctx.Stop)
	return true, nil
}
