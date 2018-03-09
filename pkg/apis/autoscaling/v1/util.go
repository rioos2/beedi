// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"fmt"
	"strconv"
	"github.com/golang/glog"
)

func GetMetricsData(metrics *ScalingMetricList) map[string]float64 {
	metricss := make(map[string]float64, 0)
	for _, scalingList := range metrics.Items {
		for assembly, metric := range scalingList.Metrics {
			met_val, err := strconv.ParseFloat(metric, 64)
      if err != nil {
        fmt.Errorf("Error getting metrics value %s", err)
      }
			metricss[assembly] = met_val
		}
	}
	glog.V(4).Info("****** util ******")
	glog.V(4).Info(metricss)
	glog.V(4).Info("****** util ******")
	return metricss
}
