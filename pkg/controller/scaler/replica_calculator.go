// Copyright (c) 2017 RioCorp Inc.

package podautoscaler

import (
	"fmt"
	"math"
	"time"

	// podutil "gitlab.com/rioos/beedi/pkg/api/v1/pod"
	v1coreclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	metricsclient "gitlab.com/rioos/beedi/pkg/controller/scaler/metrics"
//	autoscaling "k8s.io/api/autoscaling/v2"
	"k8s.io/api/core/v1"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/labels"
	// "k8s.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"github.com/golang/glog"
	// clientv1 "k8s.io/api/core/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ReplicaCalculator struct {
	metricsClient metricsclient.MetricsClient
	podsGetter    v1coreclient.PodsGetter
	rioClient clientset.Interface
}

func NewReplicaCalculator(metricsClient metricsclient.MetricsClient, podsGetter v1coreclient.PodsGetter) *ReplicaCalculator {
	return &ReplicaCalculator{
		metricsClient: metricsClient,
		podsGetter:    podsGetter,
	}
}

// GetResourceReplicas calculates the desired replica count based on a target resource utilization percentage
// of the given resource for pods matching the given selector in the given namespace, and the current replica count
func (c *ReplicaCalculator) GetResourceReplicas(currentReplicas int32, targetUtilization int32, resource v1.ResourceName, namespace string) (replicaCount int32, utilization int32, rawUtilization int64, timestamp time.Time, err error) {
c.metricsClient.GetResourceMetric(resource, namespace)
	return 0, 0, 0, time.Time{}, nil
}

func (c *ReplicaCalculator) GetRawResourceReplicas(currentReplicas int32, targetUtilization int64, resource v1.ResourceName, namespace string, hpaid string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {


	replicaCount, utilization, err = c.calcPlainMetricReplicas(currentReplicas, targetUtilization, namespace, hpaid, autoscalingv2.ResourceMetricSourceType, resource)

		return replicaCount, utilization, timestamp, err

}


func (c *ReplicaCalculator) GetMetricReplicas(currentReplicas int32, targetUtilization int64, metricName v1.ResourceName, namespace string, hpaid string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {


	replicaCount, utilization, err = c.calcPlainMetricReplicas(currentReplicas, targetUtilization, namespace, hpaid, autoscalingv2.ObjectMetricSourceType, metricName)
	return replicaCount, utilization, timestamp, err
}

func (c *ReplicaCalculator) calcPlainMetricReplicas(currentReplicas int32, targetUtilization int64, namespace string, hpaid string, metricSourceType autoscalingv2.MetricSourceType, metricName v1.ResourceName) (replicaCount int32, utilization int64, err error) {

	options := metav1.ListOptions{}
	assemblysMetrics, err := c.rioClient.Autoscalingv1().Assemblysmetrics(metav1.NamespaceAll).List(hpaid, options)
	if err != nil {
		glog.Errorf("Error getting assemblys with metrics: %v", err)
		return
	}
	if len(assemblysMetrics.Items) == 0 {
		return 0, 0, fmt.Errorf("no assemblys returned by hpa while calculating replica count")
	}

	newUsageRatio, _, metricsLength := metricsclient.GetMetricUtilizationRatio(*assemblysMetrics, targetUtilization, metricSourceType, metricName)
	if err != nil {
		return 0, utilization, err
	}

	return int32(math.Ceil(newUsageRatio * float64(metricsLength))), utilization, nil
}

func (c *ReplicaCalculator) extractMetricsFromAssembly(assemblysWithMetrics *v1.AssemblyList) (metrics v1.MetricsList) {
metrics = make(v1.MetricsList)
	for _, assembly := range assemblysWithMetrics.Items {
		metrics[assembly.Name] = *assembly.Metrics
	}
	return metrics
}


func (c *ReplicaCalculator) GetObjectMetricReplicas(currentReplicas int32, targetUtilization int64, metricName string, namespace string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {
	utilization, timestamp, err = c.metricsClient.GetObjectMetric(metricName, namespace)
	if err != nil {

		return 0, 0, time.Time{}, fmt.Errorf("unable to get metric %s on %s/%s", metricName, namespace, err)
	}

	usageRatio := float64(utilization) / float64(targetUtilization)
	if math.Abs(1.0-usageRatio) <= tolerance {
		return currentReplicas, utilization, timestamp, nil
	}

	return int32(math.Ceil(usageRatio * float64(currentReplicas))), utilization, timestamp, nil
}
