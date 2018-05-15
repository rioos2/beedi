/* Copyright (c) 2018 Rio Advancement Inc. */

package app

import (
	horizontalscaler "gitlab.com/rioos/beedi/pkg/controller/scaling/horizontalscaler"
	verticalscaler "gitlab.com/rioos/beedi/pkg/controller/scaling/verticalscaler"
)

func startHorizontalScalerController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.Client
	go horizontalscaler.NewHorizontalScalerController(
		ctx.Client.Core(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalScalers(),
		ctx.Options.HorizontalScalerSyncPeriod.Duration,
		haaClient,
	).Run(ctx.Stop)
	return true, nil
}

func startVerticalScalingController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.Client
	go verticalscaler.NewVerticalScalingController(
		ctx.Client.Core(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().VerticalScalings(),
		ctx.Options.VerticalScalingSyncPeriod.Duration,
		haaClient,
	).Run(ctx.Stop)
	return true, nil
}
