// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"fmt"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"strconv"
)

func GetMetricsData(resourceMetrics AssemblyMetricsInfo) map[string]float64 {
	metrics := make(map[string]float64, 0)
	for assembly, metric := range resourceMetrics {
		met_val, err := strconv.ParseFloat(metric, 64)
		if err != nil {
			fmt.Errorf("Error parsing metrics value (%s) of assembly (%s) err :(%s)", metric, assembly, err)
		}
		metrics[assembly] = met_val
	}
	return metrics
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
