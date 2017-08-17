// Copyright (c) 2017 RioCorp Inc.

package app

import "gitlab.com/rioos/beedi/pkg/controller/bootstrap"

func startBootstrapSignerController(ctx ControllerContext) (bool, error) {
	go bootstrap.NewBootstrapSigner(
		ctx.ClientBuilder.ClientGoClientOrDie("bootstrap-signer"),
		bootstrap.DefaultBootstrapSignerOptions(),
	).Run(ctx.Stop)
	return true, nil
}

func startTokenCleanerController(ctx ControllerContext) (bool, error) {
	go bootstrap.NewTokenCleaner(
		ctx.ClientBuilder.ClientGoClientOrDie("token-cleaner"),
		bootstrap.DefaultTokenCleanerOptions(),
	).Run(ctx.Stop)
	return true, nil
}
