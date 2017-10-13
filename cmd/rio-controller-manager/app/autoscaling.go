// Copyright (c) 2017 RioCorp Inc.

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

import (
	// "gitlab.com/rioos/beedi/pkg/controller/podautoscaler"
	scaler "gitlab.com/rioos/beedi/pkg/controller/scaler"
	assemblyautoscaler "gitlab.com/rioos/beedi/pkg/controller/assemblyautoscaler"
	// "gitlab.com/rioos/beedi/pkg/controller/podautoscaler/metrics"
	// resourceclient "k8s.io/metrics/pkg/client/clientset_generated/clientset/typed/metrics/v1alpha1"
	// "k8s.io/metrics/pkg/client/custom_metrics"
)

func startHAAController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.ClientBuilder.ClientOrDie("vertical-assembly-autoscaler")
	go assemblyautoscaler.NewHorizontalController(
		ctx.ClientBuilder.ClientGoClientOrDie("vertical-assembly-autoscaler").Core(),
		haaClient.Extensions(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalPodAutoscalers(),
		ctx.Options.HorizontalPodAutoscalerSyncPeriod.Duration,
		ctx.Options.HorizontalPodAutoscalerUpscaleForbiddenWindow.Duration,
		ctx.Options.HorizontalPodAutoscalerDownscaleForbiddenWindow.Duration,
	).Run(ctx.Stop)
	return true, nil
}

func startScalerController(ctx ControllerContext) (bool, error) {
	haaClient := ctx.ClientBuilder.ClientOrDie("scaler")
	go scaler.NewScalerController(
		ctx.ClientBuilder.ClientGoClientOrDie("scaler").Core(),
		haaClient.Extensions(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalPodAutoscalers(),
		ctx.Options.HorizontalPodAutoscalerSyncPeriod.Duration,
		ctx.Options.HorizontalPodAutoscalerUpscaleForbiddenWindow.Duration,
		ctx.Options.HorizontalPodAutoscalerDownscaleForbiddenWindow.Duration,
		haaClient,
	).Run(ctx.Stop)
	return true, nil
}
