// Copyright (c) 2018 Rio Advancement Inc.

package horizontalscaler

import (
	"fmt"
	"math"
	"time"
	"strconv"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1coreclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	metricsclient "gitlab.com/rioos/beedi/pkg/controller/scaling/metrics"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	// autoscalingv2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	scalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

type ReplicaCalculator struct {
	metricsClient   metricsclient.MetricsClient
	assemblysGetter v1coreclient.AssemblysGetter
	rioClient       clientset.Interface
}

func NewReplicaCalculator(rioClient clientset.Interface) *ReplicaCalculator {
	return &ReplicaCalculator{
		rioClient: rioClient,
	}
}

func GetMetricsData(metrics *scalingv1.ScalingMetricList) map[string]int64 {
	metricss := make(map[string]int64, 0)

	for _, scalingList := range metrics.Items {
		for assembly, metric := range scalingList.Metrics {
			met_val, _ := strconv.ParseInt(metric, 10, 64)
			metricss[assembly] = met_val
		}
	}
	return metricss
}
func (c *ReplicaCalculator) GetRawResourceReplicas(currentReplicas int32, targetUtilization int64, resource v1.ResourceName, asmfid string) (replicaCount int32, utilization int64, timestamp time.Time, err error) {
	metricss := make(map[string]int64, 0)
	metrics, err := c.rioClient.Autoscalingv1().Assemblysmetrics().List(asmfid)
	if err != nil {
		return 0, 0, time.Time{}, fmt.Errorf("unable to get metrics for resource %s: %v", resource, err)
	}

	metricss = GetMetricsData(metrics)
	timestamp = time.Now()
	replicaCount, utilization, err = c.calcPlainMetricReplicas(metricss, currentReplicas, targetUtilization, asmfid)
	return replicaCount, utilization, timestamp, err
}

// calcPlainMetricReplicas calculates the desired replicas for plain (i.e. non-utilization percentage) metrics.
func (c *ReplicaCalculator) calcPlainMetricReplicas(metrics map[string]int64, currentReplicas int32, targetUtilization int64, asmfid string) (replicaCount int32, utilization int64, err error) {

	assemblyList, err := c.rioClient.CoreV1().Assemblys().List(metav1.ListOptions{})

	if err != nil {
		return 0, 0, fmt.Errorf("unable to get assemblys while calculating replica count: %v", err)
	}
	if len(assemblyList.Items) == 0 {
		return 0, 0, fmt.Errorf("no assemblys returned by selector while calculating replica count")
	}
	assemblysFilter := assemblysFilter(assemblyList, asmfid)

	readyAssemblyCount := 0
	unreadyAssemblys := sets.NewString()
	missingAssemblys := sets.NewString()

	for _, assembly := range assemblysFilter {

		if assembly.Status.Phase != clientv1.AssemblyRunning {
			// save this assembly name for later, but pretend it doesn't exist for now
			unreadyAssemblys.Insert(assembly.Id)
			delete(metrics, assembly.Id)
			continue
		}

		if _, found := metrics[assembly.Id]; !found {
			// save this assembly name for later, but pretend it doesn't exist for now
			missingAssemblys.Insert(assembly.Id)
			continue
		}

		readyAssemblyCount++
	}

	if len(metrics) == 0 {
		return 0, 0, fmt.Errorf("did not receive metrics for any ready assemblys")
	}

	usageRatio, utilization := metricsclient.GetMetricUtilizationRatio(metrics, targetUtilization)
	//0.176, 10 => avg

	rebalanceUnready := len(unreadyAssemblys) > 0 && usageRatio > 1.0 //assembly those are not running

	if !rebalanceUnready && len(missingAssemblys) == 0 {
		if math.Abs(1.0-usageRatio) <= tolerance { //0.1 => tolerance
			// return the current replicas if the change would be too small
			return currentReplicas, utilization, nil
		}

		// if we don't have any unready or missing assemblys, we can calculate the new replica count now
		return int32(math.Ceil(usageRatio * float64(readyAssemblyCount))), utilization, nil
	}

	if len(missingAssemblys) > 0 {
		if usageRatio < 1.0 {
			// on a scale-down, treat missing assemblys as using 100% of the resource request
			for assemblyId := range missingAssemblys {
				metrics[assemblyId] = targetUtilization
			}
		} else {
			// on a scale-up, treat missing assemblys as using 0% of the resource request
			for assemblyId := range missingAssemblys {
				metrics[assemblyId] = 0
			}
		}
	}

	if rebalanceUnready {
		// on a scale-up, treat unready assemblys as using 0% of the resource request
		for assemblyId := range unreadyAssemblys {
			metrics[assemblyId] = 0
		}
	}

	// re-run the utilization calculation with our new numbers
	newUsageRatio, _ := metricsclient.GetMetricUtilizationRatio(metrics, targetUtilization)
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

func assemblysFilter(assemblyList *clientv1.AssemblyList, asmfid string) (assemblyFiltered []clientv1.Assembly) {

	for _, assembly := range assemblyList.Items {
		if assembly.ParentId() == asmfid {
			assemblyFiltered = append(assemblyFiltered, assembly)
		}
	}
	return assemblyFiltered
}
