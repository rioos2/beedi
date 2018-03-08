// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
  "strconv"
)

func GetMetricsData(metrics *ScalingMetricList) map[string]int64 {
	metricss := make(map[string]int64, 0)

	for _, scalingList := range metrics.Items {
		for assembly, metric := range scalingList.Metrics {
			met_val, _ := strconv.ParseInt(metric, 10, 64)
			metricss[assembly] = met_val
		}
	}
	return metricss
}
