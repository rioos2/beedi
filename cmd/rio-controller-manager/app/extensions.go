/* Copyright (c) 2018 Rio Advancement Inc. */

package app

import (
	"gitlab.com/rioos/beedi/pkg/api/legacyscheme"
	buildgenerator "gitlab.com/rioos/beedi/pkg/build/generator"
	buildstrategy "gitlab.com/rioos/beedi/pkg/build/strategy"
	"gitlab.com/rioos/beedi/pkg/controller/assembly"
	buildcontroller "gitlab.com/rioos/beedi/pkg/controller/build"
	"gitlab.com/rioos/beedi/pkg/controller/buildconfig"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
)

func startAssemblyController(ctx ControllerContext) (bool, error) {
	go assembly.NewAssemblyController(
		ctx.InformerFactory.Core().V1().Assemblys(),
		//ctx.ClientBuilder.ClientOrDie("assembly-controller"),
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
	// annotationCodec := legacyscheme.Codecs.UniversalDecoder()
	groupVersion := schema.GroupVersion{Group: "", Version: "v1"}
	annotationCodec := legacyscheme.Codecs.LegacyCodec(groupVersion)
	buildControllerParams := &buildcontroller.BuildControllerParams{
		BuildInformer:          ctx.InformerFactory.Build().V1().Builds(),
		BuildConfigInformer:    ctx.InformerFactory.Build().V1().BuildConfigs(),
		AssemblyInformer:       ctx.InformerFactory.Core().V1().Assemblys(),
		SecretInformer:         ctx.InformerFactory.Core().V1().Secrets(),
		ImageReferenceInformer: ctx.InformerFactory.Build().V1().ImageReferences(),
		AranClient:             ctx.Client,
		DockerBuildStrategy: &buildstrategy.DockerBuildStrategy{
			Image: "docker-builder",
			// TODO: this will be set to --storage-version (the internal schema we use)
			Codec: annotationCodec,
		},
		SourceBuildStrategy: &buildstrategy.SourceBuildStrategy{
			Image: "sti-builder",
			// TODO: this will be set to --storage-version (the internal schema we use)
			Codec: annotationCodec,
			// SecurityClient: securityClient.Security(),
		},
		CustomBuildStrategy: &buildstrategy.CustomBuildStrategy{
			// TODO: this will be set to --storage-version (the internal schema we use)
			Codec: annotationCodec,
		},
	}

	go buildcontroller.NewBuildController(buildControllerParams).Run(2, ctx.Stop)

	return true, nil
}

// int(ctx.Options.ConcurrentRSSyncs)
