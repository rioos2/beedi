// Copyright (c) 2017 RioCorp Inc.

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

import (
	// "gitlab.com/rioos/beedi/pkg/controller/podautoscaler"
	horizontalscaler "gitlab.com/rioos/beedi/pkg/controller/scaling/horizontalscaler"
	horizontalscalerdecider "gitlab.com/rioos/beedi/pkg/controller/scaling/horizontalscalerdecider"
	// "gitlab.com/rioos/beedi/pkg/controller/podautoscaler/metrics"
	// resourceclient "k8s.io/metrics/pkg/client/clientset_generated/clientset/typed/metrics/v1alpha1"
	// "k8s.io/metrics/pkg/client/custom_metrics"
)

func startHorizontalScalerDeciderController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.ClientBuilder.ClientOrDie("horizontalscalerdecider")
	go horizontalscalerdecider.NewHorizontalScalerDeciderController(
		ctx.ClientBuilder.ClientGoClientOrDie("horizontalscalerdecider").Core(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalPodAutoscalers(),
		ctx.Options.HorizontalScalerSyncPeriod.Duration,
	).Run(ctx.Stop)
	return true, nil
}

func startHorizontalScalerController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.ClientBuilder.ClientOrDie("horizontalscaler")
	go horizontalscaler.NewHorizontalScalerController(
		ctx.ClientBuilder.ClientGoClientOrDie("horizontalscaler").Core(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalPodAutoscalers(),
		ctx.Options.HorizontalScalerSyncPeriod.Duration,
		haaClient,
	).Run(ctx.Stop)
	return true, nil
}
