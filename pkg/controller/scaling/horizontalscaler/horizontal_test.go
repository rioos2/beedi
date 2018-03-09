// Copyright (c) 2018 Rio Advancement Inc.

package horizontalscaler

import (
	"encoding/json"
	"fmt"
	// "math"
	"sync"
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/api"
	autoscalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	clientfake "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/scaling/metrics"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	metricsfake "gitlab.com/rioos/beedi/rio.io/metrics/pkg/client/clientset_generated/clientset/fake"
	cmfake "gitlab.com/rioos/beedi/rio.io/metrics/pkg/client/custom_metrics/fake"
	//
	cmapi "gitlab.com/rioos/beedi/rio.io/metrics/pkg/apis/custom_metrics/v1alpha1"
	metricsapi "gitlab.com/rioos/beedi/rio.io/metrics/pkg/apis/metrics/v1alpha1"
	//
	"github.com/stretchr/testify/assert"
	//
	// _ "gitlab.com/rioos/beedi/pkg/apis/autoscaling/install"
	// _ "gitlab.com/rioos/beedi/pkg/apis/extensions/install"
)

var statusOk = []autoscalingv1.HorizontalScalerCondition{
	{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededRescale"},
	{Type: autoscalingv1.ScalingActive, Status: v1.ConditionTrue, Reason: "ValidMetricFound"},
	{Type: autoscalingv1.ScalingLimited, Status: v1.ConditionFalse, Reason: "DesiredWithinRange"},
}

// statusOkWithOverrides returns the "ok" status with the given conditions as overridden
func statusOkWithOverrides(overrides ...autoscalingv1.HorizontalScalerCondition) []autoscalingv1.HorizontalScalerCondition {
	resv2 := make([]autoscalingv1.HorizontalScalerCondition, len(statusOk))
	copy(resv2, statusOk)
	for _, override := range overrides {
		// resv2 = setConditionInList(resv2, override.Type, override.Status, override.Reason, override.Message)
	}

	// copy to a v1 slice
	resv1 := make([]autoscalingv1.HorizontalScalerCondition, len(resv2))
	for i, cond := range resv2 {
		resv1[i] = autoscalingv1.HorizontalScalerCondition{
			// Type:   autoscalingv1.HorizontalAssemblyAutoscalerConditionType(cond.Type),
			Status: cond.Status,
			Reason: cond.Reason,
		}
	}

	return resv1
}

func alwaysReady() bool { return true }

type fakeResource struct {
	name        string
	api_version string
	kind        string
}

type testCase struct {
	sync.Mutex
	minReplicas     int32
	maxReplicas     int32
	initialReplicas int32
	desiredReplicas int32

	// CPU target utilization as a percentage of the requested resources.
	CPUTarget                 int32
	CPUCurrent                int32
	verifyCPUCurrent          bool
	reportedLevels            []uint64
	reportedCPURequests       []resource.Quantity
	reportedAssemblyReadiness []v1.ConditionStatus
	scaleUpdated              bool
	statusUpdated             bool
	eventCreated              bool
	verifyEvents              bool
	useMetricsApi             bool
	metricsTarget             []autoscalingv1.MetricSpec
	expectedConditions        []autoscalingv1.HorizontalScalerCondition
	// Channel with names of HPA objects which we have reconciled.
	processed chan string

	// Target resource information.
	resource *fakeResource

	// Last scale time
	lastScaleTime *metav1.Time

	// override the test clients
	testClient        *fake.Clientset
	testMetricsClient *metricsfake.Clientset
	testCMClient      *cmfake.FakeCustomMetricsClient
}

// Needs to be called under a lock.
func (tc *testCase) computeCPUCurrent() {
	if len(tc.reportedLevels) != len(tc.reportedCPURequests) || len(tc.reportedLevels) == 0 {
		return
	}
	reported := 0
	for _, r := range tc.reportedLevels {
		reported += int(r)
	}
	requested := 0
	for _, req := range tc.reportedCPURequests {
		requested += int(req.MilliValue())
	}
	tc.CPUCurrent = int32(100 * reported / requested)
}

func init() {
	// set this high so we don't accidentally run into it when testing
	scaleUpLimitFactor = 8
}

func (tc *testCase) prepareTestClient(t *testing.T) (*fake.Clientset, *metricsfake.Clientset, *cmfake.FakeCustomMetricsClient) {
	namespace := "test-namespace"
	hpaName := "test-hpa"
	assemblyNamePrefix := "test-assembly"
	// TODO: also test with TargetSelector
	selector := map[string]string{"name": assemblyNamePrefix}

	tc.Lock()

	tc.scaleUpdated = false
	tc.statusUpdated = false
	tc.eventCreated = false
	tc.processed = make(chan string, 100)
	if tc.CPUCurrent == 0 {
		tc.computeCPUCurrent()
	}

	// TODO(madhusudancs): HPA only supports resources in extensions/v1beta1 right now. Add
	// tests for "v1" replicationcontrollers when HPA adds support for cross-group scale.
	if tc.resource == nil {
		tc.resource = &fakeResource{
			name:        "test-rc",
			api_version: "extensions/v1beta1",
			kind:        "replicationcontrollers",
		}
	}
	tc.Unlock()

	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("list", "horizontalscalers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := &autoscalingv1.HorizontalScalingList{
			Items: []autoscalingv1.HorizontalScaler{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      hpaName,
						Namespace: namespace,
						SelfLink:  "experimental/v1/namespaces/" + namespace + "/horizontalscalers/" + hpaName,
					},
					Spec: autoscalingv1.HorizontalScalerSpec{
						ScaleTargetRef: tc.resource.name,
						MinReplicas:    &tc.minReplicas,
						MaxReplicas:    tc.maxReplicas,
					},
					Status: autoscalingv1.HorizontalScalerStatus{
						CurrentReplicas: tc.initialReplicas,
						DesiredReplicas: tc.initialReplicas,
						LastScaleTime:   tc.lastScaleTime,
					},
				},
			},
		}

		if tc.CPUTarget > 0 {
			obj.Items[0].Spec.Metrics = []autoscalingv1.MetricSpec{
				{
					Type: autoscalingv1.ResourceMetricSourceType,
					Resource: &autoscalingv1.ResourceMetricSource{
						Name: v1.ResourceCPU,
						TargetAverageUtilization: tc.CPUTarget,
					},
				},
			}
		}
		if len(tc.metricsTarget) > 0 {
			obj.Items[0].Spec.Metrics = append(obj.Items[0].Spec.Metrics, tc.metricsTarget...)
		}

		if len(obj.Items[0].Spec.Metrics) == 0 {
			// manually add in the defaulting logic
			obj.Items[0].Spec.Metrics = []autoscalingv1.MetricSpec{
				{
					Type: autoscalingv1.ResourceMetricSourceType,
					Resource: &autoscalingv1.ResourceMetricSource{
						Name: v1.ResourceCPU,
					},
				},
			}
		}

		// and... convert to autoscaling v1 to return the right type
		// objv1, err := UnsafeConvertToVersionVia(obj, autoscalingv1.SchemeGroupVersion)
		// if err != nil {
		// 	return true, nil, err
		// }

		return true, nil, nil
	})

	fakeClient.AddReactor("get", "replicationcontrollers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := &extensions.Scale{
			ObjectMeta: metav1.ObjectMeta{
				Name:      tc.resource.name,
				Namespace: namespace,
			},
			Spec: extensions.ScaleSpec{
				Replicas: tc.initialReplicas,
			},
			Status: extensions.ScaleStatus{
				Replicas: tc.initialReplicas,
				Selector: selector,
			},
		}
		return true, obj, nil
	})

	fakeClient.AddReactor("get", "deployments", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := &extensions.Scale{
			ObjectMeta: metav1.ObjectMeta{
				Name:      tc.resource.name,
				Namespace: namespace,
			},
			Spec: extensions.ScaleSpec{
				Replicas: tc.initialReplicas,
			},
			Status: extensions.ScaleStatus{
				Replicas: tc.initialReplicas,
				Selector: selector,
			},
		}
		return true, obj, nil
	})

	fakeClient.AddReactor("get", "replicasets", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := &extensions.Scale{
			ObjectMeta: metav1.ObjectMeta{
				Name:      tc.resource.name,
				Namespace: namespace,
			},
			Spec: extensions.ScaleSpec{
				Replicas: tc.initialReplicas,
			},
			Status: extensions.ScaleStatus{
				Replicas: tc.initialReplicas,
				Selector: selector,
			},
		}
		return true, obj, nil
	})

	fakeClient.AddReactor("list", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := &v1.AssemblyList{}
		for i := 0; i < len(tc.reportedCPURequests); i++ {
			assemblyReadiness := v1.ConditionTrue
			if tc.reportedAssemblyReadiness != nil {
				assemblyReadiness = tc.reportedAssemblyReadiness[i]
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
					Namespace: namespace,
					Labels: map[string]string{
						"name": assemblyNamePrefix,
					},
				},
				Spec: v1.AssemblySpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU: tc.reportedCPURequests[i],
								},
							},
						},
					},
				},
			}
			obj.Items = append(obj.Items, assembly)
		}
		return true, obj, nil
	})

	fakeClient.AddReactor("update", "replicationcontrollers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := action.(core.UpdateAction).GetObject().(*extensions.Scale)
		replicas := action.(core.UpdateAction).GetObject().(*extensions.Scale).Spec.Replicas
		assert.Equal(t, tc.desiredReplicas, replicas, "the replica count of the RC should be as expected")
		tc.scaleUpdated = true
		return true, obj, nil
	})

	fakeClient.AddReactor("update", "deployments", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := action.(core.UpdateAction).GetObject().(*extensions.Scale)
		replicas := action.(core.UpdateAction).GetObject().(*extensions.Scale).Spec.Replicas
		assert.Equal(t, tc.desiredReplicas, replicas, "the replica count of the deployment should be as expected")
		tc.scaleUpdated = true
		return true, obj, nil
	})

	fakeClient.AddReactor("update", "replicasets", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := action.(core.UpdateAction).GetObject().(*extensions.Scale)
		replicas := action.(core.UpdateAction).GetObject().(*extensions.Scale).Spec.Replicas
		assert.Equal(t, tc.desiredReplicas, replicas, "the replica count of the replicaset should be as expected")
		tc.scaleUpdated = true
		return true, obj, nil
	})

	fakeClient.AddReactor("update", "horizontalscalers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := action.(core.UpdateAction).GetObject().(*autoscalingv1.HorizontalScaler)
		assert.Equal(t, namespace, obj.Namespace, "the HPA namespace should be as expected")
		assert.Equal(t, hpaName, obj.Name, "the HPA name should be as expected")
		assert.Equal(t, tc.desiredReplicas, obj.Status.DesiredReplicas, "the desired replica count reported in the object status should be as expected")
		if tc.verifyCPUCurrent {
			assert.NotNil(t, obj.Status.CurrentReplicas, "the reported CPU utilization percentage should be non-nil")
			assert.Equal(t, tc.CPUCurrent, obj.Status.CurrentReplicas, "the report CPU utilization percentage should be as expected")
		}
		var actualConditions []autoscalingv1.HorizontalScalerCondition
		if err := json.Unmarshal([]byte(obj.ObjectMeta.Annotations["rio.io/scaling"]), &actualConditions); err != nil {
			return true, nil, err
		}
		// TODO: it's ok not to sort these becaues statusOk
		// contains all the conditions, so we'll never be appending.
		// Default to statusOk when missing any specific conditions
		if tc.expectedConditions == nil {
			tc.expectedConditions = statusOkWithOverrides()
		}
		// clear the message so that we can easily compare
		for i := range actualConditions {
			actualConditions[i].Message = ""
			actualConditions[i].LastTransitionTime = metav1.Time{}
		}
		assert.Equal(t, tc.expectedConditions, actualConditions, "the status conditions should have been as expected")
		tc.statusUpdated = true
		// Every time we reconcile HPA object we are updating status.
		tc.processed <- obj.Name
		return true, obj, nil
	})

	fakeWatch := watch.NewFake()
	fakeClient.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))

	fakeMetricsClient := &metricsfake.Clientset{}
	fakeMetricsClient.AddReactor("list", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		metrics := &metricsapi.AssemblyMetricsList{}
		for i, cpu := range tc.reportedLevels {
			// NB: the list reactor actually does label selector filtering for us,
			// so we have to make sure our results match the label selector
			assemblyMetric := metricsapi.AssemblyMetrics{
				ObjectMeta: metav1.ObjectMeta{
					Name:      fmt.Sprintf("%s-%d", assemblyNamePrefix, i),
					Namespace: namespace,
					Labels:    selector,
				},
				Timestamp: metav1.Time{Time: time.Now()},
				Containers: []metricsapi.ContainerMetrics{
					{
						Name: "container",
						Usage: clientv1.ResourceList{
							clientv1.ResourceCPU: *resource.NewMilliQuantity(
								int64(cpu),
								resource.DecimalSI),
							clientv1.ResourceMemory: *resource.NewQuantity(
								int64(1024*1024),
								resource.BinarySI),
						},
					},
				},
			}
			metrics.Items = append(metrics.Items, assemblyMetric)
		}

		return true, metrics, nil
	})

	fakeCMClient := &cmfake.FakeCustomMetricsClient{}
	fakeCMClient.AddReactor("get", "*", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		getForAction, wasGetFor := action.(cmfake.GetForAction)
		if !wasGetFor {
			return true, nil, fmt.Errorf("expected a get-for action, got %v instead", action)
		}

		if getForAction.GetName() == "*" {
			metrics := &cmapi.MetricValueList{}

			// multiple objects
			assert.Equal(t, "assemblys", getForAction.GetResource().Resource, "the type of object that we requested multiple metrics for should have been assemblys")
			assert.Equal(t, "qps", getForAction.GetMetricName(), "the metric name requested should have been qps, as specified in the metric spec")

			for i, level := range tc.reportedLevels {
				assemblyMetric := cmapi.MetricValue{
					DescribedObject: clientv1.ObjectReference{
						Kind:      "Assembly",
						Name:      fmt.Sprintf("%s-%d", assemblyNamePrefix, i),
						Namespace: namespace,
					},
					Timestamp:  metav1.Time{Time: time.Now()},
					MetricName: "qps",
					Value:      *resource.NewMilliQuantity(int64(level), resource.DecimalSI),
				}
				metrics.Items = append(metrics.Items, assemblyMetric)
			}

			return true, metrics, nil
		} else {
			name := getForAction.GetName()
			mapper := api.Registry.RESTMapper()
			metrics := &cmapi.MetricValueList{}
			var matchedTarget *autoscalingv1.MetricSpec
			for i, target := range tc.metricsTarget {
				if target.Type == autoscalingv1.ObjectMetricSourceType {
					gk := schema.FromAPIVersionAndKind("v1", "Assembly").GroupKind()
					mapping, err := mapper.RESTMapping(gk)
					if err != nil {
						t.Logf("unable to get mapping for %s: %v", gk.String(), err)
						continue
					}
					groupResource := schema.GroupResource{Group: mapping.GroupVersionKind.Group, Resource: mapping.Resource}

					if getForAction.GetResource().Resource == groupResource.String() {
						matchedTarget = &tc.metricsTarget[i]
					}
				}
			}
			assert.NotNil(t, matchedTarget, "this request should have matched one of the metric specs")
			assert.Equal(t, "qps", getForAction.GetMetricName(), "the metric name requested should have been qps, as specified in the metric spec")

			metrics.Items = []cmapi.MetricValue{
				{
					DescribedObject: clientv1.ObjectReference{
						Kind:       "Assembly",
						APIVersion: "v1",
						Name:       name,
					},
					Timestamp:  metav1.Time{Time: time.Now()},
					MetricName: "qps",
					Value:      *resource.NewMilliQuantity(int64(tc.reportedLevels[0]), resource.DecimalSI),
				},
			}

			return true, metrics, nil
		}
	})

	return fakeClient, fakeMetricsClient, fakeCMClient
}

func (tc *testCase) verifyResults(t *testing.T) {
	tc.Lock()
	defer tc.Unlock()

	assert.Equal(t, tc.initialReplicas != tc.desiredReplicas, tc.scaleUpdated, "the scale should only be updated if we expected a change in replicas")
	assert.True(t, tc.statusUpdated, "the status should have been updated")
	if tc.verifyEvents {
		assert.Equal(t, tc.initialReplicas != tc.desiredReplicas, tc.eventCreated, "an event should have been created only if we expected a change in replicas")
	}
}

func (tc *testCase) setupController(t *testing.T) (*HorizontalScalerController, informers.SharedInformerFactory) {
	testClient, testMetricsClient, testCMClient := tc.prepareTestClient(t)
	if tc.testClient != nil {
		testClient = tc.testClient
	}
	if tc.testMetricsClient != nil {
		testMetricsClient = tc.testMetricsClient
	}
	if tc.testCMClient != nil {
		testCMClient = tc.testCMClient
	}
	metricsClient := metrics.NewRESTMetricsClient(
		testMetricsClient.MetricsV1alpha1(),
		testCMClient,
	)

	eventClient := &clientfake.Clientset{}
	eventClient.AddReactor("create", "events", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := action.(core.CreateAction).GetObject().(*clientv1.Event)
		if tc.verifyEvents {
			switch obj.Reason {
			case "SuccessfulRescale":
				assert.Equal(t, fmt.Sprintf("New size: %d; reason: cpu resource utilization (percentage of request) above target", tc.desiredReplicas), obj.Message)
			case "DesiredReplicasComputed":
				assert.Equal(t, fmt.Sprintf(
					"Computed the desired num of replicas: %d (avgCPUutil: %d, current replicas: %d)",
					tc.desiredReplicas,
					(int64(tc.reportedLevels[0])*100)/tc.reportedCPURequests[0].MilliValue(), tc.initialReplicas), obj.Message)
			default:
				assert.False(t, true, fmt.Sprintf("Unexpected event: %s / %s", obj.Reason, obj.Message))
			}
		}
		tc.eventCreated = true
		return true, obj, nil
	})

	replicaCalc := &ReplicaCalculator{
		metricsClient:   metricsClient,
		assemblysGetter: testClient.Core(),
	}

	informerFactory := informers.NewSharedInformerFactory(testClient, controller.NoResyncPeriodFunc())
	defaultUpscaleForbiddenWindow := 3 * time.Minute
	defaultDownscaleForbiddenWindow := 5 * time.Minute

	hpaController := NewHorizontalScalerController(
		testClient.Core().Events(""),
		testClient.Extensions().Autoscalingv1(),
		informerFactory.Autoscaling().V1().HorizontalScalers(),
		controller.NoResyncPeriodFunc(),
		testClient,
	)
	hpaController.hsListerSynced = alwaysReady

	return hpaController, informerFactory
}

func (tc *testCase) runTestWithController(t *testing.T, hpaController *HorizontalScalerController, informerFactory informers.SharedInformerFactory) {
	stop := make(chan struct{})
	defer close(stop)
	informerFactory.Start(stop)
	go hpaController.Run(stop)

	tc.Lock()
	if tc.verifyEvents {
		tc.Unlock()
		// We need to wait for events to be broadcasted (sleep for longer than record.sleepDuration).
		time.Sleep(2 * time.Second)
	} else {
		tc.Unlock()
	}
	// Wait for HPA to be processed.
	<-tc.processed
	tc.verifyResults(t)
}

func (tc *testCase) runTest(t *testing.T) {
	hpaController, informerFactory := tc.setupController(t)
	tc.runTestWithController(t, hpaController, informerFactory)
}

func TestScaleUp(t *testing.T) {
	tc := testCase{
		minReplicas:         2,
		maxReplicas:         6,
		initialReplicas:     3,
		desiredReplicas:     5,
		CPUTarget:           30,
		verifyCPUCurrent:    true,
		reportedLevels:      []uint64{300, 500, 700},
		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
		useMetricsApi:       true,
	}
	tc.runTest(t)
}

// func TestScaleUpUnreadyLessScale(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:          2,
// 		maxReplicas:          6,
// 		initialReplicas:      3,
// 		desiredReplicas:      4,
// 		CPUTarget:            30,
// 		CPUCurrent:           60,
// 		verifyCPUCurrent:     true,
// 		reportedLevels:       []uint64{300, 500, 700},
// 		reportedCPURequests:  []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		reportedAssemblyReadiness: []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionTrue},
// 		useMetricsApi:        true,
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpUnreadyNoScale(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:          2,
// 		maxReplicas:          6,
// 		initialReplicas:      3,
// 		desiredReplicas:      3,
// 		CPUTarget:            30,
// 		CPUCurrent:           40,
// 		verifyCPUCurrent:     true,
// 		reportedLevels:       []uint64{400, 500, 700},
// 		reportedCPURequests:  []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		reportedAssemblyReadiness: []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionFalse, v1.ConditionFalse},
// 		useMetricsApi:        true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpDeployment(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     3,
// 		desiredReplicas:     5,
// 		CPUTarget:           30,
// 		verifyCPUCurrent:    true,
// 		reportedLevels:      []uint64{300, 500, 700},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 		resource: &fakeResource{
// 			name:       "test-dep",
// 			api_version: "extensions/v1beta1",
// 			kind:       "deployments",
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpReplicaSet(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     3,
// 		desiredReplicas:     5,
// 		CPUTarget:           30,
// 		verifyCPUCurrent:    true,
// 		reportedLevels:      []uint64{300, 500, 700},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 		resource: &fakeResource{
// 			name:       "test-replicaset",
// 			api_version: "extensions/v1beta1",
// 			kind:       "replicasets",
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpCM(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 3,
// 		desiredReplicas: 4,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.AssemblysMetricSourceType,
// 				Assemblys: &autoscalingv2.AssemblysMetricSource{
// 					MetricName:         "qps",
// 					TargetAverageValue: resource.MustParse("15.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:      []uint64{20000, 10000, 30000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpCMUnreadyLessScale(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 3,
// 		desiredReplicas: 4,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.AssemblysMetricSourceType,
// 				Assemblys: &autoscalingv2.AssemblysMetricSource{
// 					MetricName:         "qps",
// 					TargetAverageValue: resource.MustParse("15.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:       []uint64{50000, 10000, 30000},
// 		reportedAssemblyReadiness: []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionTrue, v1.ConditionFalse},
// 		reportedCPURequests:  []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpCMUnreadyNoScaleWouldScaleDown(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 3,
// 		desiredReplicas: 3,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.AssemblysMetricSourceType,
// 				Assemblys: &autoscalingv2.AssemblysMetricSource{
// 					MetricName:         "qps",
// 					TargetAverageValue: resource.MustParse("15.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:       []uint64{50000, 15000, 30000},
// 		reportedAssemblyReadiness: []v1.ConditionStatus{v1.ConditionFalse, v1.ConditionTrue, v1.ConditionFalse},
// 		reportedCPURequests:  []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleUpCMObject(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 3,
// 		desiredReplicas: 4,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.ObjectMetricSourceType,
// 				Object: &autoscalingv2.ObjectMetricSource{
// 					Target: autoscalingv2.CrossVersionObjectReference{
// 						APIVersion: "extensions/v1beta1",
// 						Kind:       "Deployment",
// 						Name:       "some-deployment",
// 					},
// 					MetricName:  "qps",
// 					TargetValue: resource.MustParse("15.0"),
// 				},
// 			},
// 		},
// 		reportedLevels: []uint64{20000},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleDown(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     5,
// 		desiredReplicas:     3,
// 		CPUTarget:           50,
// 		verifyCPUCurrent:    true,
// 		reportedLevels:      []uint64{100, 300, 500, 250, 250},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleDownCM(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 5,
// 		desiredReplicas: 3,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.AssemblysMetricSourceType,
// 				Assemblys: &autoscalingv2.AssemblysMetricSource{
// 					MetricName:         "qps",
// 					TargetAverageValue: resource.MustParse("20.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:      []uint64{12000, 12000, 12000, 12000, 12000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleDownCMObject(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 5,
// 		desiredReplicas: 3,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.ObjectMetricSourceType,
// 				Object: &autoscalingv2.ObjectMetricSource{
// 					Target: autoscalingv2.CrossVersionObjectReference{
// 						APIVersion: "extensions/v1beta1",
// 						Kind:       "Deployment",
// 						Name:       "some-deployment",
// 					},
// 					MetricName:  "qps",
// 					TargetValue: resource.MustParse("20.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:      []uint64{12000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleDownIgnoresUnreadyAssemblys(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:          2,
// 		maxReplicas:          6,
// 		initialReplicas:      5,
// 		desiredReplicas:      2,
// 		CPUTarget:            50,
// 		CPUCurrent:           30,
// 		verifyCPUCurrent:     true,
// 		reportedLevels:       []uint64{100, 300, 500, 250, 250},
// 		reportedCPURequests:  []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:        true,
// 		reportedAssemblyReadiness: []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionTrue, v1.ConditionTrue, v1.ConditionFalse, v1.ConditionFalse},
// 	}
// 	tc.runTest(t)
// }
//
// func TestTolerance(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     3,
// 		desiredReplicas:     3,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{1010, 1030, 1020},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestToleranceCM(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     1,
// 		maxReplicas:     5,
// 		initialReplicas: 3,
// 		desiredReplicas: 3,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.AssemblysMetricSourceType,
// 				Assemblys: &autoscalingv2.AssemblysMetricSource{
// 					MetricName:         "qps",
// 					TargetAverageValue: resource.MustParse("20.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:      []uint64{20000, 20001, 21000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestToleranceCMObject(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     1,
// 		maxReplicas:     5,
// 		initialReplicas: 3,
// 		desiredReplicas: 3,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: autoscalingv2.ObjectMetricSourceType,
// 				Object: &autoscalingv2.ObjectMetricSource{
// 					Target: autoscalingv2.CrossVersionObjectReference{
// 						APIVersion: "extensions/v1beta1",
// 						Kind:       "Deployment",
// 						Name:       "some-deployment",
// 					},
// 					MetricName:  "qps",
// 					TargetValue: resource.MustParse("20.0"),
// 				},
// 			},
// 		},
// 		reportedLevels:      []uint64{20050},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestMinReplicas(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         5,
// 		initialReplicas:     3,
// 		desiredReplicas:     2,
// 		CPUTarget:           90,
// 		reportedLevels:      []uint64{10, 95, 10},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.ScalingLimited,
// 			Status: v1.ConditionTrue,
// 			Reason: "TooFewReplicas",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestZeroReplicas(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         3,
// 		maxReplicas:         5,
// 		initialReplicas:     0,
// 		desiredReplicas:     0,
// 		CPUTarget:           90,
// 		reportedLevels:      []uint64{},
// 		reportedCPURequests: []resource.Quantity{},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededGetScale"},
// 			{Type: autoscalingv1.ScalingActive, Status: v1.ConditionFalse, Reason: "ScalingDisabled"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestTooFewReplicas(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         3,
// 		maxReplicas:         5,
// 		initialReplicas:     2,
// 		desiredReplicas:     3,
// 		CPUTarget:           90,
// 		reportedLevels:      []uint64{},
// 		reportedCPURequests: []resource.Quantity{},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededRescale"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestTooManyReplicas(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         3,
// 		maxReplicas:         5,
// 		initialReplicas:     10,
// 		desiredReplicas:     5,
// 		CPUTarget:           90,
// 		reportedLevels:      []uint64{},
// 		reportedCPURequests: []resource.Quantity{},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededRescale"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestMaxReplicas(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         5,
// 		initialReplicas:     3,
// 		desiredReplicas:     5,
// 		CPUTarget:           90,
// 		reportedLevels:      []uint64{8000, 9500, 1000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.ScalingLimited,
// 			Status: v1.ConditionTrue,
// 			Reason: "TooManyReplicas",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestSuperfluousMetrics(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     4,
// 		desiredReplicas:     6,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{4000, 9500, 3000, 7000, 3200, 2000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.ScalingLimited,
// 			Status: v1.ConditionTrue,
// 			Reason: "TooManyReplicas",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestMissingMetrics(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     4,
// 		desiredReplicas:     3,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{400, 95},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 	}
// 	tc.runTest(t)
// }
//
// func TestEmptyMetrics(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     4,
// 		desiredReplicas:     4,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededGetScale"},
// 			{Type: autoscalingv1.ScalingActive, Status: v1.ConditionFalse, Reason: "FailedGetResourceMetric"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestEmptyCPURequest(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     1,
// 		maxReplicas:     5,
// 		initialReplicas: 1,
// 		desiredReplicas: 1,
// 		CPUTarget:       100,
// 		reportedLevels:  []uint64{200},
// 		useMetricsApi:   true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededGetScale"},
// 			{Type: autoscalingv1.ScalingActive, Status: v1.ConditionFalse, Reason: "FailedGetResourceMetric"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestEventCreated(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     1,
// 		desiredReplicas:     2,
// 		CPUTarget:           50,
// 		reportedLevels:      []uint64{200},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.2")},
// 		verifyEvents:        true,
// 		useMetricsApi:       true,
// 	}
// 	tc.runTest(t)
// }
//
// func TestEventNotCreated(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     2,
// 		desiredReplicas:     2,
// 		CPUTarget:           50,
// 		reportedLevels:      []uint64{200, 200},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.4"), resource.MustParse("0.4")},
// 		verifyEvents:        true,
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestMissingReports(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     4,
// 		desiredReplicas:     2,
// 		CPUTarget:           50,
// 		reportedLevels:      []uint64{200},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.2")},
// 		useMetricsApi:       true,
// 	}
// 	tc.runTest(t)
// }
//
// func TestUpscaleCap(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         100,
// 		initialReplicas:     3,
// 		desiredReplicas:     24,
// 		CPUTarget:           10,
// 		reportedLevels:      []uint64{100, 200, 300},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.ScalingLimited,
// 			Status: v1.ConditionTrue,
// 			Reason: "ScaleUpLimit",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestConditionInvalidSelectorMissing(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         100,
// 		initialReplicas:     3,
// 		desiredReplicas:     3,
// 		CPUTarget:           10,
// 		reportedLevels:      []uint64{100, 200, 300},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{
// 				Type:   autoscalingv1.AbleToScale,
// 				Status: v1.ConditionTrue,
// 				Reason: "SucceededGetScale",
// 			},
// 			{
// 				Type:   autoscalingv1.ScalingActive,
// 				Status: v1.ConditionFalse,
// 				Reason: "InvalidSelector",
// 			},
// 		},
// 	}
//
// 	testClient, _, _ := tc.prepareTestClient(t)
// 	tc.testClient = testClient
//
// 	testClient.PrependReactor("get", "replicationcontrollers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 		obj := &extensions.Scale{
// 			ObjectMeta: metav1.ObjectMeta{
// 				Name: tc.resource.name,
// 			},
// 			Spec: extensions.ScaleSpec{
// 				Replicas: tc.initialReplicas,
// 			},
// 			Status: extensions.ScaleStatus{
// 				Replicas: tc.initialReplicas,
// 			},
// 		}
// 		return true, obj, nil
// 	})
//
// 	tc.runTest(t)
// }
//
// func TestConditionInvalidSelectorUnparsable(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         100,
// 		initialReplicas:     3,
// 		desiredReplicas:     3,
// 		CPUTarget:           10,
// 		reportedLevels:      []uint64{100, 200, 300},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{
// 				Type:   autoscalingv1.AbleToScale,
// 				Status: v1.ConditionTrue,
// 				Reason: "SucceededGetScale",
// 			},
// 			{
// 				Type:   autoscalingv1.ScalingActive,
// 				Status: v1.ConditionFalse,
// 				Reason: "InvalidSelector",
// 			},
// 		},
// 	}
//
// 	testClient, _, _ := tc.prepareTestClient(t)
// 	tc.testClient = testClient
//
// 	testClient.PrependReactor("get", "replicationcontrollers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 		obj := &extensions.Scale{
// 			ObjectMeta: metav1.ObjectMeta{
// 				Name: tc.resource.name,
// 			},
// 			Spec: extensions.ScaleSpec{
// 				Replicas: tc.initialReplicas,
// 			},
// 			Status: extensions.ScaleStatus{
// 				Replicas:       tc.initialReplicas,
// 				TargetSelector: "cheddar cheese",
// 			},
// 		}
// 		return true, obj, nil
// 	})
//
// 	tc.runTest(t)
// }
//
// func TestConditionFailedGetMetrics(t *testing.T) {
// 	metricsTargets := map[string][]autoscalingv2.MetricSpec{
// 		"FailedGetResourceMetric": nil,
// 		"FailedGetAssemblysMetric": {
// 			{
// 				Type: autoscalingv2.AssemblysMetricSourceType,
// 				Assemblys: &autoscalingv2.AssemblysMetricSource{
// 					MetricName:         "qps",
// 					TargetAverageValue: resource.MustParse("15.0"),
// 				},
// 			},
// 		},
// 		"FailedGetObjectMetric": {
// 			{
// 				Type: autoscalingv2.ObjectMetricSourceType,
// 				Object: &autoscalingv2.ObjectMetricSource{
// 					Target: autoscalingv2.CrossVersionObjectReference{
// 						APIVersion: "extensions/v1beta1",
// 						Kind:       "Deployment",
// 						Name:       "some-deployment",
// 					},
// 					MetricName:  "qps",
// 					TargetValue: resource.MustParse("15.0"),
// 				},
// 			},
// 		},
// 	}
//
// 	for reason, specs := range metricsTargets {
// 		tc := testCase{
// 			minReplicas:         1,
// 			maxReplicas:         100,
// 			initialReplicas:     3,
// 			desiredReplicas:     3,
// 			CPUTarget:           10,
// 			reportedLevels:      []uint64{100, 200, 300},
// 			reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 			useMetricsApi:       true,
// 		}
// 		_, testMetricsClient, testCMClient := tc.prepareTestClient(t)
// 		tc.testMetricsClient = testMetricsClient
// 		tc.testCMClient = testCMClient
//
// 		testMetricsClient.PrependReactor("list", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 			return true, &metricsapi.AssemblyMetricsList{}, fmt.Errorf("something went wrong!")
// 		})
// 		testCMClient.PrependReactor("get", "*", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 			return true, &cmapi.MetricValueList{}, fmt.Errorf("something went wrong!")
// 		})
//
// 		tc.expectedConditions = []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededGetScale"},
// 			{Type: autoscalingv1.ScalingActive, Status: v1.ConditionFalse, Reason: reason},
// 		}
// 		if specs != nil {
// 			tc.CPUTarget = 0
// 		} else {
// 			tc.CPUTarget = 10
// 		}
// 		tc.metricsTarget = specs
// 		tc.runTest(t)
// 	}
// }
//
// func TestConditionInvalidSourceType(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:     2,
// 		maxReplicas:     6,
// 		initialReplicas: 3,
// 		desiredReplicas: 3,
// 		CPUTarget:       0,
// 		metricsTarget: []autoscalingv2.MetricSpec{
// 			{
// 				Type: "CheddarCheese",
// 			},
// 		},
// 		reportedLevels: []uint64{20000},
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{
// 				Type:   autoscalingv1.AbleToScale,
// 				Status: v1.ConditionTrue,
// 				Reason: "SucceededGetScale",
// 			},
// 			{
// 				Type:   autoscalingv1.ScalingActive,
// 				Status: v1.ConditionFalse,
// 				Reason: "InvalidMetricSourceType",
// 			},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestConditionFailedGetScale(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         100,
// 		initialReplicas:     3,
// 		desiredReplicas:     3,
// 		CPUTarget:           10,
// 		reportedLevels:      []uint64{100, 200, 300},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{
// 				Type:   autoscalingv1.AbleToScale,
// 				Status: v1.ConditionFalse,
// 				Reason: "FailedGetScale",
// 			},
// 		},
// 	}
//
// 	testClient, _, _ := tc.prepareTestClient(t)
// 	tc.testClient = testClient
//
// 	testClient.PrependReactor("get", "replicationcontrollers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 		return true, &extensions.Scale{}, fmt.Errorf("something went wrong!")
// 	})
//
// 	tc.runTest(t)
// }
//
// func TestConditionFailedUpdateScale(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     3,
// 		desiredReplicas:     3,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{150, 150, 150},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionFalse,
// 			Reason: "FailedUpdateScale",
// 		}),
// 	}
//
// 	testClient, _, _ := tc.prepareTestClient(t)
// 	tc.testClient = testClient
//
// 	testClient.PrependReactor("update", "replicationcontrollers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 		return true, &extensions.Scale{}, fmt.Errorf("something went wrong!")
// 	})
//
// 	tc.runTest(t)
// }
//
// func TestBackoffUpscale(t *testing.T) {
// 	time := metav1.Time{Time: time.Now()}
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     3,
// 		desiredReplicas:     3,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{150, 150, 150},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		lastScaleTime:       &time,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}, autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionFalse,
// 			Reason: "BackoffBoth",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// func TestBackoffDownscale(t *testing.T) {
// 	time := metav1.Time{Time: time.Now().Add(-4 * time.Minute)}
// 	tc := testCase{
// 		minReplicas:         1,
// 		maxReplicas:         5,
// 		initialReplicas:     4,
// 		desiredReplicas:     4,
// 		CPUTarget:           100,
// 		reportedLevels:      []uint64{50, 50, 50},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.1"), resource.MustParse("0.1"), resource.MustParse("0.1")},
// 		useMetricsApi:       true,
// 		lastScaleTime:       &time,
// 		expectedConditions: statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionTrue,
// 			Reason: "ReadyForNewScale",
// 		}, autoscalingv2.HorizontalScalerCondition{
// 			Type:   autoscalingv2.AbleToScale,
// 			Status: v1.ConditionFalse,
// 			Reason: "BackoffDownscale",
// 		}),
// 	}
// 	tc.runTest(t)
// }
//
// // TestComputedToleranceAlgImplementation is a regression test which
// // back-calculates a minimal percentage for downscaling based on a small percentage
// // increase in assembly utilization which is calibrated against the tolerance value.
// func TestComputedToleranceAlgImplementation(t *testing.T) {
//
// 	startAssemblys := int32(10)
// 	// 150 mCPU per assembly.
// 	totalUsedCPUOfAllAssemblys := uint64(startAssemblys * 150)
// 	// Each assembly starts out asking for 2X what is really needed.
// 	// This means we will have a 50% ratio of used/requested
// 	totalRequestedCPUOfAllAssemblys := int32(2 * totalUsedCPUOfAllAssemblys)
// 	requestedToUsed := float64(totalRequestedCPUOfAllAssemblys / int32(totalUsedCPUOfAllAssemblys))
// 	// Spread the amount we ask over 10 assemblys.  We can add some jitter later in reportedLevels.
// 	perAssemblyRequested := totalRequestedCPUOfAllAssemblys / startAssemblys
//
// 	// Force a minimal scaling event by satisfying  (tolerance < 1 - resourcesUsedRatio).
// 	target := math.Abs(1/(requestedToUsed*(1-tolerance))) + .01
// 	finalCpuPercentTarget := int32(target * 100)
// 	resourcesUsedRatio := float64(totalUsedCPUOfAllAssemblys) / float64(float64(totalRequestedCPUOfAllAssemblys)*target)
//
// 	// i.e. .60 * 20 -> scaled down expectation.
// 	finalAssemblys := int32(math.Ceil(resourcesUsedRatio * float64(startAssemblys)))
//
// 	// To breach tolerance we will create a utilization ratio difference of tolerance to usageRatioToleranceValue)
// 	tc := testCase{
// 		minReplicas:     0,
// 		maxReplicas:     1000,
// 		initialReplicas: startAssemblys,
// 		desiredReplicas: finalAssemblys,
// 		CPUTarget:       finalCpuPercentTarget,
// 		reportedLevels: []uint64{
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 			totalUsedCPUOfAllAssemblys / 10,
// 		},
// 		reportedCPURequests: []resource.Quantity{
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested+100) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested-100) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested+10) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested-10) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested+2) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested-2) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested+1) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested-1) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested) + "m"),
// 			resource.MustParse(fmt.Sprint(perAssemblyRequested) + "m"),
// 		},
// 		useMetricsApi: true,
// 	}
//
// 	tc.runTest(t)
//
// 	// Reuse the data structure above, now testing "unscaling".
// 	// Now, we test that no scaling happens if we are in a very close margin to the tolerance
// 	target = math.Abs(1/(requestedToUsed*(1-tolerance))) + .004
// 	finalCpuPercentTarget = int32(target * 100)
// 	tc.CPUTarget = finalCpuPercentTarget
// 	tc.initialReplicas = startAssemblys
// 	tc.desiredReplicas = startAssemblys
// 	tc.expectedConditions = statusOkWithOverrides(autoscalingv2.HorizontalScalerCondition{
// 		Type:   autoscalingv2.AbleToScale,
// 		Status: v1.ConditionTrue,
// 		Reason: "ReadyForNewScale",
// 	})
// 	tc.runTest(t)
// }
//
// func TestScaleUpRCImmediately(t *testing.T) {
// 	time := metav1.Time{Time: time.Now()}
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         6,
// 		initialReplicas:     1,
// 		desiredReplicas:     2,
// 		verifyCPUCurrent:    false,
// 		reportedLevels:      []uint64{0, 0, 0, 0},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		useMetricsApi:       true,
// 		lastScaleTime:       &time,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededRescale"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestScaleDownRCImmediately(t *testing.T) {
// 	time := metav1.Time{Time: time.Now()}
// 	tc := testCase{
// 		minReplicas:         2,
// 		maxReplicas:         5,
// 		initialReplicas:     6,
// 		desiredReplicas:     5,
// 		CPUTarget:           50,
// 		reportedLevels:      []uint64{8000, 9500, 1000},
// 		reportedCPURequests: []resource.Quantity{resource.MustParse("0.9"), resource.MustParse("1.0"), resource.MustParse("1.1")},
// 		useMetricsApi:       true,
// 		lastScaleTime:       &time,
// 		expectedConditions: []autoscalingv1.HorizontalScalerCondition{
// 			{Type: autoscalingv1.AbleToScale, Status: v1.ConditionTrue, Reason: "SucceededRescale"},
// 		},
// 	}
// 	tc.runTest(t)
// }
//
// func TestAvoidUncessaryUpdates(t *testing.T) {
// 	tc := testCase{
// 		minReplicas:          2,
// 		maxReplicas:          6,
// 		initialReplicas:      3,
// 		desiredReplicas:      3,
// 		CPUTarget:            30,
// 		CPUCurrent:           40,
// 		verifyCPUCurrent:     true,
// 		reportedLevels:       []uint64{400, 500, 700},
// 		reportedCPURequests:  []resource.Quantity{resource.MustParse("1.0"), resource.MustParse("1.0"), resource.MustParse("1.0")},
// 		reportedAssemblyReadiness: []v1.ConditionStatus{v1.ConditionTrue, v1.ConditionFalse, v1.ConditionFalse},
// 		useMetricsApi:        true,
// 	}
// 	testClient, _, _ := tc.prepareTestClient(t)
// 	tc.testClient = testClient
// 	var savedHPA *autoscalingv1.HorizontalAssemblyAutoscaler
// 	testClient.PrependReactor("list", "horizontalscalers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 		tc.Lock()
// 		defer tc.Unlock()
//
// 		if savedHPA != nil {
// 			// fake out the verification logic and mark that we're done processing
// 			go func() {
// 				// wait a tick and then mark that we're finished (otherwise, we have no
// 				// way to indicate that we're finished, because the function decides not to do anything)
// 				time.Sleep(1 * time.Second)
// 				tc.statusUpdated = true
// 				tc.processed <- "test-hpa"
// 			}()
// 			return true, &autoscalingv1.HorizontalScalingList{
// 				Items: []autoscalingv1.HorizontalAssemblyAutoscaler{*savedHPA},
// 			}, nil
// 		}
//
// 		// fallthrough
// 		return false, nil, nil
// 	})
// 	testClient.PrependReactor("update", "horizontalscalers", func(action core.Action) (handled bool, ret runtime.Object, err error) {
// 		tc.Lock()
// 		defer tc.Unlock()
//
// 		if savedHPA == nil {
// 			// save the HPA and return it
// 			savedHPA = action.(core.UpdateAction).GetObject().(*autoscalingv1.HorizontalAssemblyAutoscaler)
// 			return true, savedHPA, nil
// 		}
//
// 		assert.Fail(t, "should not have attempted to update the HPA when nothing changed")
// 		// mark that we've processed this HPA
// 		tc.processed <- ""
// 		return true, nil, fmt.Errorf("unexpected call")
// 	})
//
// 	controller, informerFactory := tc.setupController(t)
//
// 	// fake an initial processing loop to populate savedHPA
// 	initialHPAs, err := testClient.Autoscaling().HorizontalScalers("test-namespace").List(metav1.ListOptions{})
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}
// 	if err := controller.reconcileAutoscaler(&initialHPAs.Items[0]); err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}
//
// 	// actually run the test
// 	tc.runTestWithController(t, controller, informerFactory)
// }
