// Copyright (c) 2018 Rio Advancement Inc.

//TO-DO: We will use this when serviceaccount is enabled in api aran server.

package app

import "gitlab.com/rioos/beedi/pkg/controller/bootstrap"

func startBootstrapSignerController(ctx ControllerContext) (bool, error) {
	go bootstrap.NewBootstrapSigner(
		//ctx.ClientBuilder.ClientGoClientOrDie("bootstrap-signer"),
		ctx.Client,
		bootstrap.DefaultBootstrapSignerOptions(),
	).Run(ctx.Stop)
	return true, nil
}

func startTokenCleanerController(ctx ControllerContext) (bool, error) {
	go bootstrap.NewTokenCleaner(
		//ctx.ClientBuilder.ClientGoClientOrDie("token-cleaner"),
		ctx.Client,
		bootstrap.DefaultTokenCleanerOptions(),
	).Run(ctx.Stop)
	return true, nil
}
