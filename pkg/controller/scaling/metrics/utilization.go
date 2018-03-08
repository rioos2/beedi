// Copyright (c) 2018 Rio Advancement Inc.

package metrics

import (
	// scalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
)

func GetMetricUtilizationRatio(metrics map[string]int64, targetUtilization int64) (utilizationRatio float64, currentUtilization int64) {
	metricsTotal := int64(0)
	for _, metricValue := range metrics {
		metricsTotal += metricValue
	}
	currentUtilization = metricsTotal / int64(len(metrics))
	return float64(currentUtilization) / float64(targetUtilization), currentUtilization
}
