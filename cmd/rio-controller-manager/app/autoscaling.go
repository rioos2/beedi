// Copyright (c) 2017 RioCorp Inc.

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/controller/podautoscaler"
	assemblyautoscaler "gitlab.com/rioos/beedi/pkg/controller/assemblyautoscaler"
	"gitlab.com/rioos/beedi/pkg/controller/podautoscaler/metrics"
//	"k8s.io/apimachinery/pkg/runtime/schema"
	resourceclient "k8s.io/metrics/pkg/client/clientset_generated/clientset/typed/metrics/v1alpha1"
	"k8s.io/metrics/pkg/client/custom_metrics"
)

func startHPAController(ctx ControllerContext) (bool, error) {
	/*if !ctx.AvailableResources[schema.GroupVersionResource{Group: "autoscaling", Version: "v1", Resource: "horizontalpodautoscalers"}] {
		return false, nil
	}*/
	// use the new-style clients if support for custom metrics is enabled
	fmt.Println("00000000000000000000000000000000000000000000000000000000000qq")
	return startHPAControllerWithRESTClient(ctx)
}

func startHPAControllerWithRESTClient(ctx ControllerContext) (bool, error) {
	clientConfig := ctx.ClientBuilder.ConfigOrDie("horizontal-pod-autoscaler")
	metricsClient := metrics.NewRESTMetricsClient(
		resourceclient.NewForConfigOrDie(clientConfig),
		custom_metrics.NewForConfigOrDie(clientConfig),
	)
	fmt.Println("00000000000000000000000000000000000000000000000000000000000qq0")

	return startHPAControllerWithMetricsClient(ctx, metricsClient)
}

func startHPAControllerWithMetricsClient(ctx ControllerContext, metricsClient metrics.MetricsClient) (bool, error) {
	fmt.Println("00000000000000000000000000000000000000000000000000000000000qq1")

	hpaClient := ctx.ClientBuilder.ClientOrDie("horizontal-pod-autoscaler")
	replicaCalc := podautoscaler.NewReplicaCalculator(metricsClient, hpaClient.Core())
	go podautoscaler.NewHorizontalController(
		ctx.ClientBuilder.ClientGoClientOrDie("horizontal-pod-autoscaler").Core(),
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
	//if !ctx.AvailableResources[schema.GroupVersionResource{Group: "autoscaling", Version: "v1", Resource: "horizontalpodautoscalers"}] {
	//	return false, nil
	//}
	fmt.Println("00000000000000000000000000000000000000000000000000000000000qq2")


	haaClient := ctx.ClientBuilder.ClientOrDie("horizontal-assembly-autoscaler")
	go assemblyautoscaler.NewHorizontalController(
		ctx.ClientBuilder.ClientGoClientOrDie("horizontal-assembly-autoscaler").Core(),
		haaClient.Extensions(),
		haaClient.Autoscalingv1(),
		ctx.InformerFactory.Autoscaling().V1().HorizontalPodAutoscalers(),
		ctx.Options.HorizontalPodAutoscalerSyncPeriod.Duration,
		ctx.Options.HorizontalPodAutoscalerUpscaleForbiddenWindow.Duration,
		ctx.Options.HorizontalPodAutoscalerDownscaleForbiddenWindow.Duration,
	).Run(ctx.Stop)
	return true, nil
}
