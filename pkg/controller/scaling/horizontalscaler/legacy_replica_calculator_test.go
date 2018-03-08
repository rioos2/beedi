// Copyright (c) 2018 Rio Advancement Inc.

package horizontalscaler

/*
import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/pkg/controller/horizontalscaler/metrics"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"

	heapster "gitlab.com/rioos/beedi/rio.io/heapster/metrics/api/v1/types"
	metricsapi "gitlab.com/rioos/beedi/rio.io/metrics/pkg/apis/metrics/v1alpha1"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type legacyReplicaCalcTestCase struct {
	currentReplicas  int32
	expectedReplicas int32
	expectedError    error

	timestamp time.Time

	resource *resourceInfo
	metric   *metricInfo

	assemblyReadiness []v1.ConditionStatus
}

func (tc *legacyReplicaCalcTestCase) prepareTestClient(t *testing.T) *fake.Clientset {

	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("list", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		obj := &v1.AssemblyList{}
		for i := 0; i < int(tc.currentReplicas); i++ {
			assemblyReadiness := v1.ConditionTrue
			if tc.assemblyReadiness != nil {
				assemblyReadiness = tc.assemblyReadiness[i]
			}
			assemblyName := fmt.Sprintf("%s-%d", assemblyNamePrefix, i)
			assembly := v1.Assembly{
				Status: v1.AssemblyStatus{
					Phase: v1.AssemblyRunning,
					Conditions: []v1.AssemblyCondition{
						{
							Type:   v1.AssemblyReady,
							Status: assemblyReadiness,
						},
					},
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      assemblyName,
					Namespace: testNamespace,
					Labels: map[string]string{
						"name": assemblyNamePrefix,
					},
				},
				Spec: v1.AssemblySpec{
					Containers: []v1.Container{{}, {}},
				},
			}

			if tc.resource != nil && i < len(tc.resource.requests) {
				assembly.Spec.Containers[0].Resources = v1.ResourceRequirements{
					Requests: v1.ResourceList{
						tc.resource.name: tc.resource.requests[i],
					},
				}
				assembly.Spec.Containers[1].Resources = v1.ResourceRequirements{
					Requests: v1.ResourceList{
						tc.resource.name: tc.resource.requests[i],
					},
				}
			}
			obj.Items = append(obj.Items, assembly)
		}
		return true, obj, nil
	})

	fakeClient.AddProxyReactor("services", func(action core.Action) (handled bool, ret restclient.ResponseWrapper, err error) {
		var heapsterRawMemResponse []byte

		if tc.resource != nil {
			metrics := metricsapi.AssemblyMetricsList{}
			for i, resValue := range tc.resource.levels {
				assemblyName := fmt.Sprintf("%s-%d", assemblyNamePrefix, i)
				if len(tc.resource.assemblyNames) > i {
					assemblyName = tc.resource.assemblyNames[i]
				}
				assemblyMetric := metricsapi.AssemblyMetrics{
					ObjectMeta: metav1.ObjectMeta{
						Name:      assemblyName,
						Namespace: testNamespace,
					},
					Timestamp:  metav1.Time{Time: tc.timestamp},
					Containers: make([]metricsapi.ContainerMetrics, numContainersPerAssembly),
				}

				for i := 0; i < numContainersPerAssembly; i++ {
					assemblyMetric.Containers[i] = metricsapi.ContainerMetrics{
						Name: fmt.Sprintf("container%v", i),
						Usage: clientv1.ResourceList{
							clientv1.ResourceName(tc.resource.name): *resource.NewMilliQuantity(
								int64(resValue),
								resource.DecimalSI),
						},
					}
				}
				metrics.Items = append(metrics.Items, assemblyMetric)
			}
			heapsterRawMemResponse, _ = json.Marshal(&metrics)
		} else {
			// only return the assemblys that we actually asked for
			proxyAction := action.(core.ProxyGetAction)
			pathParts := strings.Split(proxyAction.GetPath(), "/")
			// pathParts should look like [ api, v1, model, namespaces, $NS, assembly-list, $PODS, metrics, $METRIC... ]
			if len(pathParts) < 9 {
				return true, nil, fmt.Errorf("invalid heapster path %q", proxyAction.GetPath())
			}

			assemblyNames := strings.Split(pathParts[7], ",")
			assemblyPresent := make([]bool, len(tc.metric.levels))
			for _, name := range assemblyNames {
				if len(name) <= len(assemblyNamePrefix)+1 {
					return true, nil, fmt.Errorf("unknown assembly %q", name)
				}
				num, err := strconv.Atoi(name[len(assemblyNamePrefix)+1:])
				if err != nil {
					return true, nil, fmt.Errorf("unknown assembly %q", name)
				}
				assemblyPresent[num] = true
			}

			timestamp := tc.timestamp
			metrics := heapster.MetricResultList{}
			for i, level := range tc.metric.levels {
				if !assemblyPresent[i] {
					continue
				}

				floatVal := float64(tc.metric.levels[i]) / 1000.0
				metric := heapster.MetricResult{
					Metrics:         []heapster.MetricPoint{{Timestamp: timestamp, Value: uint64(level), FloatValue: &floatVal}},
					LatestTimestamp: timestamp,
				}
				metrics.Items = append(metrics.Items, metric)
			}
			heapsterRawMemResponse, _ = json.Marshal(&metrics)
		}

		return true, newFakeResponseWrapper(heapsterRawMemResponse), nil
	})

	return fakeClient
}

func (tc *legacyReplicaCalcTestCase) runTest(t *testing.T) {
	testClient := tc.prepareTestClient(t)
	metricsClient := metrics.NewHeapsterMetricsClient(testClient, metrics.DefaultHeapsterNamespace, metrics.DefaultHeapsterScheme, metrics.DefaultHeapsterService, metrics.DefaultHeapsterPort)

	replicaCalc := &ReplicaCalculator{
		metricsClient: metricsClient,
		assemblysGetter:    testClient.Core(),
	}

	selector, err := metav1.LabelSelectorAsSelector(&metav1.LabelSelector{
		MatchLabels: map[string]string{"name": assemblyNamePrefix},
	})
	if err != nil {
		require.Nil(t, err, "something went horribly wrong...")
	}

	if tc.resource != nil {
		outReplicas, outUtilization, outRawValue, outTimestamp, err := replicaCalc.GetResourceReplicas(tc.currentReplicas, tc.resource.targetUtilization, tc.resource.name, testNamespace, selector)

		if tc.expectedError != nil {
			require.Error(t, err, "there should be an error calculating the replica count")
			assert.Contains(t, err.Error(), tc.expectedError.Error(), "the error message should have contained the expected error message")
			return
		}
		require.NoError(t, err, "there should not have been an error calculating the replica count")
		assert.Equal(t, tc.expectedReplicas, outReplicas, "replicas should be as expected")
		assert.Equal(t, tc.resource.expectedUtilization, outUtilization, "utilization should be as expected")
		assert.Equal(t, tc.resource.expectedValue, outRawValue, "raw value should be as expected")
		assert.True(t, tc.timestamp.Equal(outTimestamp), "timestamp should be as expected")

	} else {
		outReplicas, outUtilization, outTimestamp, err := replicaCalc.GetMetricReplicas(tc.currentReplicas, tc.metric.targetUtilization, tc.metric.name, testNamespace, selector)

		if tc.expectedError != nil {
			require.Error(t, err, "there should be an error calculating the replica count")
			assert.Contains(t, err.Error(), tc.expectedError.Error(), "the error message should have contained the expected error message")
			return
		}
		require.NoError(t, err, "there should not have been an error calculating the replica count")
		assert.Equal(t, tc.expectedReplicas, outReplicas, "replicas should be as expected")
		assert.Equal(t, tc.metric.expectedUtilization, outUtilization, "utilization should be as expected")
		assert.True(t, tc.timestamp.Equal(outTimestamp), "timestamp should be as expected")
	}
}

func LegacyTestReplicaCalcDisjointResourcesMetrics(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas: 1,
		expectedError:   fmt.Errorf("no metrics returned matched known assemblys"),
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0")},
			levels:   []int64{100},
			assemblyNames: []string{"an-older-assembly-name"},

			targetUtilization: 100,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleUp(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 5,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{300, 500, 700},

			targetUtilization:   30,
			expectedUtilization: 50,
			expectedValue:       numContainersPerAssembly * 500,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleUpUnreadyLessScale(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 4,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionTrue},
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{300, 500, 700},

			targetUtilization:   30,
			expectedUtilization: 60,
			expectedValue:       numContainersPerAssembly * 600,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleUpUnreadyNoScale(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 3,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionFalse, v1.ConditionFalse},
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{400, 500, 700},

			targetUtilization:   30,
			expectedUtilization: 40,
			expectedValue:       numContainersPerAssembly * 400,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleUpCM(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 4,
		metric: &metricInfo{
			name:                "qps",
			levels:              []int64{20000, 10000, 30000},
			targetUtilization:   15000,
			expectedUtilization: 20000,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleUpCMUnreadyLessScale(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 4,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionTrue, v1.ConditionFalse},
		metric: &metricInfo{
			name:                "qps",
			levels:              []int64{50000, 10000, 30000},
			targetUtilization:   15000,
			expectedUtilization: 30000,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleUpCMUnreadyNoScaleWouldScaleDown(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 3,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionFalse},
		metric: &metricInfo{
			name:                "qps",
			levels:              []int64{50000, 15000, 30000},
			targetUtilization:   15000,
			expectedUtilization: 15000,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleDown(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  5,
		expectedReplicas: 3,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{100, 300, 500, 250, 250},

			targetUtilization:   50,
			expectedUtilization: 28,
			expectedValue:       numContainersPerAssembly * 280,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleDownCM(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  5,
		expectedReplicas: 3,
		metric: &metricInfo{
			name:                "qps",
			levels:              []int64{12000, 12000, 12000, 12000, 12000},
			targetUtilization:   20000,
			expectedUtilization: 12000,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcScaleDownIgnoresUnreadyAssemblys(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  5,
		expectedReplicas: 2,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionTrue, v1.ConditionTrue, v1.ConditionFalse, v1.ConditionFalse},
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{100, 300, 500, 250, 250},

			targetUtilization:   50,
			expectedUtilization: 30,
			expectedValue:       numContainersPerAssembly * 300,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcTolerance(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 3,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
			levels:   []int64{1010, 1030, 1020},

			targetUtilization:   100,
			expectedUtilization: 102,
			expectedValue:       numContainersPerAssembly * 1020,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcToleranceCM(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 3,
		metric: &metricInfo{
			name:                "qps",
			levels:              []int64{20000, 21000, 21000},
			targetUtilization:   20000,
			expectedUtilization: 20666,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcSuperfluousMetrics(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  4,
		expectedReplicas: 24,
		resource: &resourceInfo{
			name:                v1.ResourceCPU,
			requests:            []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:              []int64{4000, 9500, 3000, 7000, 3200, 2000},
			targetUtilization:   100,
			expectedUtilization: 587,
			expectedValue:       numContainersPerAssembly * 5875,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetrics(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  4,
		expectedReplicas: 3,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{400, 95},

			targetUtilization:   100,
			expectedUtilization: 24,
			expectedValue:       495, // numContainersPerAssembly * 247, for sufficiently large values of 247
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcEmptyMetrics(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas: 4,
		expectedError:   fmt.Errorf("unable to get metrics for resource cpu: no metrics returned from heapster"),
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{},

			targetUtilization: 100,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcEmptyCPURequest(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas: 1,
		expectedError:   fmt.Errorf("missing request for"),
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{},
			levels:   []int64{200},

			targetUtilization: 100,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetricsNoChangeEq(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  2,
		expectedReplicas: 2,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{1000},

			targetUtilization:   100,
			expectedUtilization: 100,
			expectedValue:       numContainersPerAssembly * 1000,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetricsNoChangeGt(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  2,
		expectedReplicas: 2,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{1900},

			targetUtilization:   100,
			expectedUtilization: 190,
			expectedValue:       numContainersPerAssembly * 1900,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetricsNoChangeLt(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  2,
		expectedReplicas: 2,
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{600},

			targetUtilization:   100,
			expectedUtilization: 60,
			expectedValue:       numContainersPerAssembly * 600,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetricsUnreadyNoChange(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 3,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionTrue},
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{100, 450},

			targetUtilization:   50,
			expectedUtilization: 45,
			expectedValue:       numContainersPerAssembly * 450,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetricsUnreadyScaleUp(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  3,
		expectedReplicas: 4,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionTrue},
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{100, 2000},

			targetUtilization:   50,
			expectedUtilization: 200,
			expectedValue:       numContainersPerAssembly * 2000,
		},
	}
	tc.runTest(t)
}

func LegacyTestReplicaCalcMissingMetricsUnreadyScaleDown(t *testing.T) {
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  4,
		expectedReplicas: 3,
		assemblyReadiness:     []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionTrue, v1.ConditionTrue},
		resource: &resourceInfo{
			name:     v1.ResourceCPU,
			requests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
			levels:   []int64{100, 100, 100},

			targetUtilization:   50,
			expectedUtilization: 10,
			expectedValue:       numContainersPerAssembly * 100,
		},
	}
	tc.runTest(t)
}

// TestComputedToleranceAlgImplementation is a regression test which
// back-calculates a minimal percentage for downscaling based on a small percentage
// increase in assembly utilization which is calibrated against the tolerance value.
func LegacyTestReplicaCalcComputedToleranceAlgImplementation(t *testing.T) {

	startAssemblys := int32(10)
	// 150 mCPU per assembly.
	totalUsedCPUOfAllAssemblys := int64(startAssemblys * 150)
	// Each assembly starts out asking for 2X what is really needed.
	// This means we will have a 50% ratio of used/requested
	totalRequestedCPUOfAllAssemblys := int32(2 * totalUsedCPUOfAllAssemblys)
	requestedToUsed := float64(totalRequestedCPUOfAllAssemblys / int32(totalUsedCPUOfAllAssemblys))
	// Spread the amount we ask over 10 assemblys.  We can add some jitter later in reportedLevels.
	perAssemblyRequested := totalRequestedCPUOfAllAssemblys / startAssemblys

	// Force a minimal scaling event by satisfying  (tolerance < 1 - resourcesUsedRatio).
	target := math.Abs(1/(requestedToUsed*(1-tolerance))) + .01
	finalCpuPercentTarget := int32(target * 100)
	resourcesUsedRatio := float64(totalUsedCPUOfAllAssemblys) / float64(float64(totalRequestedCPUOfAllAssemblys)*target)

	// i.e. .60 * 20 -> scaled down expectation.
	finalAssemblys := int32(math.Ceil(resourcesUsedRatio * float64(startAssemblys)))

	// To breach tolerance we will create a utilization ratio difference of tolerance to usageRatioToleranceValue)
	tc := legacyReplicaCalcTestCase{
		currentReplicas:  startAssemblys,
		expectedReplicas: finalAssemblys,
		resource: &resourceInfo{
			name: v1.ResourceCPU,
			levels: []int64{
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
				totalUsedCPUOfAllAssemblys / 10,
			},
			requests: []resource.Quantity{
				resource.MustParse(fmt.Sprint(perAssemblyRequested+100) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested-100) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested+10) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested-10) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested+2) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested-2) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested+1) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested-1) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested) + "m"),
				resource.MustParse(fmt.Sprint(perAssemblyRequested) + "m"),
			},

			targetUtilization:   finalCpuPercentTarget,
			expectedUtilization: int32(totalUsedCPUOfAllAssemblys*100) / totalRequestedCPUOfAllAssemblys,
			expectedValue:       numContainersPerAssembly * totalUsedCPUOfAllAssemblys / 10,
		},
	}

	tc.runTest(t)

	// Reuse the data structure above, now testing "unscaling".
	// Now, we test that no scaling happens if we are in a very close margin to the tolerance
	target = math.Abs(1/(requestedToUsed*(1-tolerance))) + .004
	finalCpuPercentTarget = int32(target * 100)
	tc.resource.targetUtilization = finalCpuPercentTarget
	tc.currentReplicas = startAssemblys
	tc.expectedReplicas = startAssemblys
	tc.runTest(t)
}
*/
// TODO: add more tests
