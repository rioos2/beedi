// Copyright (c) 2018 Rio Advancement Inc.

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

import (
	horizontalscaler "gitlab.com/rioos/beedi/pkg/controller/scaling/horizontalscaler"
	verticalscaler "gitlab.com/rioos/beedi/pkg/controller/scaling/verticalscaler"
)

func startHorizontalScalerController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.Client
	go horizontalscaler.NewHorizontalScalerController(
		//ctx.ClientBuilder.ClientGoClientOrDie("horizontalscaler").Core(),
		ctx.Client.Core(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalScalers(),
		ctx.Options.HorizontalScalerSyncPeriod.Duration,
		haaClient,
	).Run(ctx.Stop)
	return true, nil
}

func startVerticalScalerController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.Client
	go verticalscaler.NewVerticalScalerController(
		ctx.Client.Core(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().VerticalScalers(),
		ctx.Options.VerticalScalerSyncPeriod.Duration,
		haaClient,
	).Run(ctx.Stop)
	return true, nil
}
