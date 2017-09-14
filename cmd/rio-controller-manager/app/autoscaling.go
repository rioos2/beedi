// Copyright (c) 2017 RioCorp Inc.

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

import (
	"gitlab.com/rioos/beedi/pkg/controller/podautoscaler"
	assemblyautoscaler "gitlab.com/rioos/beedi/pkg/controller/assemblyautoscaler"
	"gitlab.com/rioos/beedi/pkg/controller/podautoscaler/metrics"
	resourceclient "k8s.io/metrics/pkg/client/clientset_generated/clientset/typed/metrics/v1alpha1"
	"k8s.io/metrics/pkg/client/custom_metrics"
)

func startHPAController(ctx ControllerContext) (bool, error) {
		return startHPAControllerWithRESTClient(ctx)
}

func startHPAControllerWithRESTClient(ctx ControllerContext) (bool, error) {
	clientConfig := ctx.ClientBuilder.ConfigOrDie("horizontal-assembly-autoscaler")
	metricsClient := metrics.NewRESTMetricsClient(
		resourceclient.NewForConfigOrDie(clientConfig),
		custom_metrics.NewForConfigOrDie(clientConfig),
	)

	return startHPAControllerWithMetricsClient(ctx, metricsClient)
}

func startHPAControllerWithMetricsClient(ctx ControllerContext, metricsClient metrics.MetricsClient) (bool, error) {
	hpaClient := ctx.ClientBuilder.ClientOrDie("horizontal-assembly-autoscaler")
	replicaCalc := podautoscaler.NewReplicaCalculator(metricsClient, hpaClient.Core())
	go podautoscaler.NewHorizontalController(
		ctx.ClientBuilder.ClientGoClientOrDie("horizontal-assembly-autoscaler").Core(),
		hpaClient.Extensions(),
		hpaClient.Autoscalingv1(),
		replicaCalc,
		ctx.InformerFactory.Autoscaling().V1().HorizontalPodAutoscalers(),
		ctx.Options.HorizontalPodAutoscalerSyncPeriod.Duration,
		ctx.Options.HorizontalPodAutoscalerUpscaleForbiddenWindow.Duration,
		ctx.Options.HorizontalPodAutoscalerDownscaleForbiddenWindow.Duration,
	).Run(ctx.Stop)
	return true, nil
}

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
