// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"fmt"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"strconv"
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
	return metricss
}

func GetFactoryIdInObjectMeta(objectmeta metav1.ObjectMeta) string {
	factory_id := ""
	for _, owner := range objectmeta.GetOwnerReferences() {
		if owner.Kind == "AssemblyFactory" {
			factory_id = owner.UID
		}
	}
	return factory_id
}
