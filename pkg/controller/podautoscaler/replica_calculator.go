// Copyright (c) 2017 RioCorp Inc.

package podautoscaler

import (
	"fmt"
	"math"
	"time"

	// podutil "gitlab.com/rioos/beedi/pkg/api/v1/pod"
	v1coreclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	metricsclient "gitlab.com/rioos/beedi/pkg/controller/podautoscaler/metrics"
//	autoscaling "k8s.io/api/autoscaling/v2"
	"k8s.io/api/core/v1"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"github.com/golang/glog"
	clientv1 "k8s.io/api/core/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v1"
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
	// metrics, timestamp, err := c.metricsClient.GetResourceMetric(resource, namespace)
	// if err != nil {
	// 	return 0, 0, 0, time.Time{}, fmt.Errorf("unable to get metrics for resource %s: %v", resource, err)
	// }
	return 0, 0, 0, time.Time{}, nil

	// podList, err := c.podsGetter.Pods(namespace).List(metav1.ListOptions{LabelSelector: selector.String()})
	// if err != nil {
	// 	return 0, 0, 0, time.Time{}, fmt.Errorf("unable to get pods while calculating replica count: %v", err)
	// }
	//
	// itemsLen := len(podList.Items)
	// if itemsLen == 0 {
	// 	return 0, 0, 0, time.Time{}, fmt.Errorf("no pods returned by selector while calculating replica count")
	// }
	//
	// requests := make(map[string]int64, itemsLen)
	// readyAssemblyCount := 0
	// unreadyAssemblys := sets.NewString()
	// missingAssemblys := sets.NewString()
	//
	// for _, pod := range podList.Items {
	// 	podSum := int64(0)
	// 	for _, container := range pod.Spec.Containers {
	// 		if containerRequest, ok := container.Resources.Requests[resource]; ok {
	// 			podSum += containerRequest.MilliValue()
	// 		} else {
	// 			return 0, 0, 0, time.Time{}, fmt.Errorf("missing request for %s on container %s in pod %s/%s", resource, container.Name, namespace, pod.Name)
	// 		}
	// 	}
	//
	// 	requests[pod.Name] = podSum
	//
	// 	if pod.Status.Phase != v1.PodRunning || !podutil.IsPodReady(&pod) {
	// 		// save this pod name for later, but pretend it doesn't exist for now
	// 		unreadyAssemblys.Insert(pod.Name)
	// 		delete(metrics, pod.Name)
	// 		continue
	// 	}
	//
	// 	if _, found := metrics[pod.Name]; !found {
	// 		// save this pod name for later, but pretend it doesn't exist for now
	// 		missingAssemblys.Insert(pod.Name)
	// 		continue
	// 	}
	//
	// 	readyAssemblyCount++
	// }
	//
	// if len(metrics) == 0 {
	// 	return 0, 0, 0, time.Time{}, fmt.Errorf("did not receive metrics for any ready pods")
	// }
	//
	// usageRatio, utilization, rawUtilization, err := metricsclient.GetResourceUtilizationRatio(metrics, requests, targetUtilization)
	// if err != nil {
	// 	return 0, 0, 0, time.Time{}, err
	// }
	//
	// rebalanceUnready := len(unreadyAssemblys) > 0 && usageRatio > 1.0
	// if !rebalanceUnready && len(missingAssemblys) == 0 {
	// 	if math.Abs(1.0-usageRatio) <= tolerance {
	// 		// return the current replicas if the change would be too small
	// 		return currentReplicas, utilization, rawUtilization, timestamp, nil
	// 	}
	//
	// 	// if we don't have any unready or missing pods, we can calculate the new replica count now
	// 	return int32(math.Ceil(usageRatio * float64(readyAssemblyCount))), utilization, rawUtilization, timestamp, nil
	// }
	//
	// if len(missingAssemblys) > 0 {
	// 	if usageRatio < 1.0 {
	// 		// on a scale-down, treat missing pods as using 100% of the resource request
	// 		for podName := range missingAssemblys {
	// 			metrics[podName] = requests[podName]
	// 		}
	// 	} else if usageRatio > 1.0 {
	// 		// on a scale-up, treat missing pods as using 0% of the resource request
	// 		for podName := range missingAssemblys {
	// 			metrics[podName] = 0
	// 		}
	// 	}
	// }
	//
	// if rebalanceUnready {
	// 	// on a scale-up, treat unready pods as using 0% of the resource request
	// 	for podName := range unreadyAssemblys {
	// 		metrics[podName] = 0
	// 	}
	// }
	//
	// // re-run the utilization calculation with our new numbers
	// newUsageRatio, _, _, err := metricsclient.GetResourceUtilizationRatio(metrics, requests, targetUtilization)
	// if err != nil {
	// 	return 0, utilization, rawUtilization, time.Time{}, err
	// }
	//
	// if math.Abs(1.0-newUsageRatio) <= tolerance || (usageRatio < 1.0 && newUsageRatio > 1.0) || (usageRatio > 1.0 && newUsageRatio < 1.0) {
	// 	// return the current replicas if the change would be too small,
	// 	// or if the new usage ratio would cause a change in scale direction
	// 	return currentReplicas, utilization, rawUtilization, timestamp, nil
	// }
	//
	// // return the result, where the number of replicas considered is
	// // however many replicas factored into our calculation
	// return int32(math.Ceil(newUsageRatio * float64(len(metrics)))), utilization, rawUtilization, timestamp, nil
}

// GetRawResourceReplicas calculates the desired replica count based on a target resource utilization (as a raw milli-value)
// for pods matching the given selector in the given namespace, and the current replica count
func (c *ReplicaCalculator) GetRawResourceReplicas(currentReplicas int32, targetUtilization int64, resource v1.ResourceName, namespace string, hpaid string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {
	// metrics, timestamp, err := c.metricsClient.GetResourceMetric(resource, namespace)
	// if err != nil {
	// 	return 0, 0, time.Time{}, fmt.Errorf("unable to get metrics for resource %s: %v", resource, err)
	// }

	replicaCount, utilization, err = c.calcPlainMetricReplicas(currentReplicas, targetUtilization, namespace, hpaid, autoscalingv2.ResourceMetricSourceType, resource)
	// return nil
		// return 0, 0, time.Time{}, fmt.Errorf("unable to get metrics for resource")
		return replicaCount, utilization, timestamp, err
		// fmt.Println("%v",metrics)
// return 1, 123213132123, timestamp, err
}

// GetMetricReplicas calculates the desired replica count based on a target metric utilization
// (as a milli-value) for pods matching the given selector in the given namespace, and the
// current replica count
func (c *ReplicaCalculator) GetMetricReplicas(currentReplicas int32, targetUtilization int64, metricName v1.ResourceName, namespace string, hpaid string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {
	// metrics, timestamp, err := c.metricsClient.GetRawMetric(metricName, namespace, selector)
	// if err != nil {
	// 	return 0, 0, time.Time{}, fmt.Errorf("unable to get metric %s: %v", metricName, err)
	// }

	replicaCount, utilization, err = c.calcPlainMetricReplicas(currentReplicas, targetUtilization, namespace, hpaid, autoscalingv2.ObjectMetricSourceType, metricName)
	return replicaCount, utilization, timestamp, err
}

// calcPlainMetricReplicas calculates the desired replicas for plain (i.e. non-utilization percentage) metrics.
// metrics metricsclient.PodMetricsInfo,
func (c *ReplicaCalculator) calcPlainMetricReplicas(currentReplicas int32, targetUtilization int64, namespace string, hpaid string, metricSourceType autoscalingv2.MetricSourceType, metricName v1.ResourceName) (replicaCount int32, utilization int64, err error) {
	// podList, err := c.podsGetter.Pods(namespace).List(metav1.ListOptions{LabelSelector: selector.String()})
	// if err != nil {
	// 	return 0, 0, fmt.Errorf("unable to get pods while calculating replica count: %v", err)
	// }
	assemblysWithMetrics, err := c.rioClient.CoreV1().Assemblys().ListMetrics(hpaid)
	if err != nil {
		glog.Errorf("Error getting assemblys with metrics: %v", err)
		return
	}
	if len(assemblysWithMetrics.Items) == 0 {
		return 0, 0, fmt.Errorf("no assemblys returned by hpa while calculating replica count")
	}

	metrics := c.extractMetricsFromAssembly(assemblysWithMetrics)

	readyAssemblyCount := 0
	unreadyAssemblys := sets.NewString()
	missingAssemblys := sets.NewString()

	for _, assembly := range assemblysWithMetrics.Items {
		// if pod.Status.Phase != v1.PodRunning || !podutil.IsPodReady(&pod) {

		if assembly.Status.Phase != clientv1.AssemblyRunning {
			// save this pod name for later, but pretend it doesn't exist for now
			unreadyAssemblys.Insert(assembly.Name)
			delete(metrics, assembly.Name)
			continue
		}

		if _, found := metrics[assembly.Name]; !found {
			// save this pod name for later, but pretend it doesn't exist for now
			missingAssemblys.Insert(assembly.Name)
			continue
		}

		readyAssemblyCount++
	}

	if len(metrics) == 0 {
		return 0, 0, fmt.Errorf("did not receive metrics for any ready assemblys")
	}

	usageRatio, utilization := metricsclient.GetMetricUtilizationRatio(metrics, targetUtilization, metricSourceType, metricName)

	rebalanceUnready := len(unreadyAssemblys) > 0 && usageRatio > 1.0

	if !rebalanceUnready && len(missingAssemblys) == 0 {
		if math.Abs(1.0-usageRatio) <= tolerance {
			// return the current replicas if the change would be too small
			return currentReplicas, utilization, nil
		}

		// if we don't have any unready or missing pods, we can calculate the new replica count now
		return int32(math.Ceil(usageRatio * float64(readyAssemblyCount))), utilization, nil
	}

	if len(missingAssemblys) > 0 {
		// if usageRatio < 1.0 {
			// on a scale-down, treat missing pods as using 100% of the resource request
			// for assemblyName := range missingAssemblys {
			// 	metrics[assemblyName] = targetUtilization
			// }
		// } else {
			// on a scale-up, treat missing pods as using 0% of the resource request
			for assemblyName := range missingAssemblys {
				metrics[assemblyName] = v1.Metrics{}
			}
		// }
	}

	if rebalanceUnready {
		// on a scale-up, treat unready pods as using 0% of the resource request
		for assemblyName := range unreadyAssemblys {
			metrics[assemblyName] = v1.Metrics{}
		}
	}

	// re-run the utilization calculation with our new numbers
	newUsageRatio, _ := metricsclient.GetMetricUtilizationRatio(metrics, targetUtilization, metricSourceType, metricName)
	if err != nil {
		return 0, utilization, err
	}

	if math.Abs(1.0-newUsageRatio) <= tolerance || (usageRatio < 1.0 && newUsageRatio > 1.0) || (usageRatio > 1.0 && newUsageRatio < 1.0) {
		// return the current replicas if the change would be too small,
		// or if the new usage ratio would cause a change in scale direction
		return currentReplicas, utilization, nil
	}

	// return the result, where the number of replicas considered is
	// however many replicas factored into our calculation
	return int32(math.Ceil(newUsageRatio * float64(len(metrics)))), utilization, nil
}

func (c *ReplicaCalculator) extractMetricsFromAssembly(assemblysWithMetrics *v1.AssemblyList) (metrics v1.MetricsList) {
metrics = make(v1.MetricsList)
	for _, assembly := range assemblysWithMetrics.Items {
		metrics[assembly.Name] = *assembly.Metrics
	}
	return metrics
}

// GetObjectMetricReplicas calculates the desired replica count based on a target metric utilization (as a milli-value)
// for the given object in the given namespace, and the current replica count.
//func (c *ReplicaCalculator) GetObjectMetricReplicas(currentReplicas int32, targetUtilization int64, metricName string, namespace string, objectRef *autoscaling.CrossVersionObjectReference) (replicaCount int32, utilization int64, timestamp time.Time, err error) {
func (c *ReplicaCalculator) GetObjectMetricReplicas(currentReplicas int32, targetUtilization int64, metricName string, namespace string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {
	//utilization, timestamp, err = c.metricsClient.GetObjectMetric(metricName, namespace, objectRef)
	utilization, timestamp, err = c.metricsClient.GetObjectMetric(metricName, namespace)
	if err != nil {
		//return 0, 0, time.Time{}, fmt.Errorf("unable to get metric %s: %v on %s %s/%s", metricName, objectRef.Kind, namespace, objectRef.Name, err)
		return 0, 0, time.Time{}, fmt.Errorf("unable to get metric %s on %s/%s", metricName, namespace, err)
	}

	usageRatio := float64(utilization) / float64(targetUtilization)
	if math.Abs(1.0-usageRatio) <= tolerance {
		// return the current replicas if the change would be too small
		return currentReplicas, utilization, timestamp, nil
	}

	return int32(math.Ceil(usageRatio * float64(currentReplicas))), utilization, timestamp, nil
}
