// Copyright (c) 2018 Rio Advancement Inc.

package metrics

import (
// scalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
)

func GetMetricUtilizationRatio(metrics map[string]float64, targetUtilization float64) (utilizationRatio float64, currentUtilization float64) {
	metricsTotal := float64(0)
	for _, metricValue := range metrics {
		metricsTotal += metricValue
	}
	currentUtilization = metricsTotal / float64(len(metrics))
	return currentUtilization / targetUtilization , currentUtilization
}
