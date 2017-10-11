// Copyright (c) 2017 RioCorp Inc.

package metrics

import (
	"fmt"
	"k8s.io/api/core/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v1"

)

// GetResourceUtilizationRatio takes in a set of metrics, a set of matching requests,
// and a target utilization percentage, and calculates the the ratio of
// desired to actual utilization (returning that, the actual utilization, and the raw average value)
func GetResourceUtilizationRatio(metrics PodMetricsInfo, requests map[string]int64, targetUtilization int32) (utilizationRatio float64, currentUtilization int32, rawAverageValue int64, err error) {
	metricsTotal := int64(0)
	requestsTotal := int64(0)
	numEntries := 0

	for podName, metricValue := range metrics {
		request, hasRequest := requests[podName]
		if !hasRequest {
			// we check for missing requests elsewhere, so assuming missing requests == extraneous metrics
			continue
		}

		metricsTotal += metricValue
		requestsTotal += request
		numEntries++
	}

	// if the set of requests is completely disjoint from the set of metrics,
	// then we could have an issue where the requests total is zero
	if requestsTotal == 0 {
		return 0, 0, 0, fmt.Errorf("no metrics returned matched known pods")
	}

	currentUtilization = int32((metricsTotal * 100) / requestsTotal)

	return float64(currentUtilization) / float64(targetUtilization), currentUtilization, metricsTotal / int64(numEntries), nil
}

// GetMetricUtilizationRatio takes in a set of metrics and a target utilization value,
// and calcuates the ratio of desired to actual utilization
// (returning that and the actual utilization)
func GetMetricUtilizationRatio(metrics v1.MetricsList, targetUtilization int64, metricType autoscalingv2.MetricSourceType, metricName v1.ResourceName) (utilizationRatio float64, currentUtilization int64) {
	metricsTotal := int64(0)

	switch metricType {

	case autoscalingv2.ResourceMetricSourceType:
		for _, metric := range metrics {
			  for _, res := range metric.Resources {
						if res.Name == string(metricName) {
							metricsTotal += totalValuesFromData(res.Data)
						}
		}
	}
	case autoscalingv2.ObjectMetricSourceType:
		for _, metric := range metrics {
			  for _, res := range metric.Objects {
						if res.Name == string(metricName) {
							metricsTotal += totalValuesFromData(res.Data)
						}
		}
	}
	}
	// for _, metricValue := range metrics {
	// 	metricsTotal += metricValue
	// }

	currentUtilization = metricsTotal / int64(len(metrics))

	return float64(currentUtilization) / float64(targetUtilization), currentUtilization
}

func totalValuesFromData(values []int64) int64 {
sum := int64(0)
for _, value := range values {
	sum += value
}
	return sum
}
