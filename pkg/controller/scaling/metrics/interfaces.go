// Copyright (c) 2018 Rio Advancement Inc.

package metrics

import (
	"time"

	//	autoscaling "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v2"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// PodMetricsInfo contains pod metric values as a map from pod names to
// metric values (the metric values are expected to be the metric as a milli-value)
type PodMetricsInfo map[string]int64

// MetricsClient knows how to query a remote interface to retrieve container-level
// resource metrics as well as pod-level arbitrary metrics
type MetricsClient interface {
	// GetResourceMetric gets the given resource metric (and an associated oldest timestamp)
	// for all pods matching the specified selector in the given namespace
	GetResourceMetric(resource v1.ResourceName, namespace string) (PodMetricsInfo, time.Time, error)

	// GetRawMetric gets the given metric (and an associated oldest timestamp)
	// for all pods matching the specified selector in the given namespace
	GetRawMetric(metricName string, namespace string, selector labels.Selector) (PodMetricsInfo, time.Time, error)

	// GetObjectMetric gets the given metric (and an associated timestamp) for the given
	// object in the given namespace
	//GetObjectMetric(metricName string, namespace string, objectRef *autoscaling.CrossVersionObjectReference) (int64, time.Time, error)
	GetObjectMetric(metricName string, namespace string) (int64, time.Time, error)
}
