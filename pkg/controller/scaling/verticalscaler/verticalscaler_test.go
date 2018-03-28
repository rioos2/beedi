// Copyright (c) 2018 Rio Advancement Inc.

package horizontalscaler

import (
	// "encoding/json"
	"fmt"
	"sync"
	"testing"
 "strconv"
 "time"
	// "gitlab.com/rioos/beedi/pkg/api"
	autoscalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	// "gitlab.com/rioos/beedi/pkg/controller/scaling/metrics"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	//
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	//
	"github.com/stretchr/testify/assert"
)

func alwaysReady() bool { return true }

type fakeResource struct {
	name        string
	api_version string
	kind        string
}

type testCase struct {
	sync.Mutex
	minResource     v2.VerticalScalerResource
	maxResource     v2.VerticalScalerResource
	initialResource v2.VerticalScalerResource
	desiredResource v2.VerticalScalerResource

	// CPU target utilization as a percentage of the requested resources.
	CPUTarget                 int32
	CPUCurrent                int32
	verifyCPUCurrent          bool
	reportedLevels            map[string]string
	reportedCPURequests       []resource.Quantity
	reportedAssemblyReadiness []v1.ConditionStatus
	scaleUpdated              bool
	statusUpdated             bool
	eventCreated              bool
	verifyEvents              bool
	useMetricsApi             bool
	metricsTarget             []autoscalingv1.MetricSpec
	// expectedConditions        []autoscalingv1.HorizontalScalerCondition
	// Channel with names of HPA objects which we have reconciled.
	processed chan string

	// Target resource information.
	resource *fakeResource

	// Last scale time
	lastScaleTime string

	// override the test clients
	testClient        *fake.Clientset
	// testMetricsClient *metricsfake.Clientset
	// testCMClient      *cmfake.FakeCustomMetricsClient
}

// Needs to be called under a lock.
func (tc *testCase) computeCPUCurrent() {
	if len(tc.reportedLevels) != len(tc.reportedCPURequests) || len(tc.reportedLevels) == 0 {
		return
	}
	reported := 0
	for _, r := range tc.reportedLevels {
		rep, _ := strconv.Atoi(r)
		reported += rep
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

func (tc *testCase) prepareTestClient(t *testing.T) (*fake.Clientset/*, *metricsfake.Clientset, */  /**cmfake.FakeCustomMetricsClient*/) {
	namespace := "test-namespace"
	vsName := "test-vs"
	assemblyNamePrefix := "test-assembly"
	// TODO: also test with TargetSelector
	// selector := map[string]string{"name": assemblyNamePrefix}

	tc.Lock()

	tc.scaleUpdated = false
	tc.statusUpdated = false
	tc.eventCreated = false
	tc.processed = make(chan string, 1)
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
	fakeClient.AddReactor("list", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {

		tc.Lock()
		defer tc.Unlock()

		obj := &v1.AssemblyList{}
		i:=0
		for k,_ := range tc.reportedLevels {
			assemblyReadiness := v1.ConditionTrue
			if tc.reportedAssemblyReadiness != nil {
				assemblyReadiness = tc.reportedAssemblyReadiness[i]
			}
			assemblyName := fmt.Sprintf("%s-%d", assemblyNamePrefix, i)
			assembly := v1.Assembly{

				Id: string(k),
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyRunning,
					Conditions: []v1.AssemblyCondition{
						{
							ConditionType:   v1.AssemblyReady,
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
					OwnerReferences: []metav1.OwnerReference{
						{
							Kind:       "AssemblyFactory",
							Name:       "testAssembly-fac",
							UID:        "asf1001",
							APIVersion: string("v1"),
						},
					},
				},
				Spec: &v1.AssemblySpec{
					AssemblyFactory: &v1.AssemblyFactory{
						Resources: map[string]string{"cpu":"1","storage_type":"hdd","compute_type":"cpu","private_ipv4":"true","storage":"3GiB","memory":"3GiB",},
					},
				},
			}
			obj.Items = append(obj.Items, assembly)
			i++
		}

		return true, obj, nil
	})


	fakeClient.AddReactor("update", "verticalscaling", func(action core.Action) (handled bool, ret runtime.Object, err error) {

		tc.Lock()

		defer tc.Unlock()

		obj := action.(core.UpdateAction).GetObject().(*autoscalingv1.VerticalScaler)
		assert.Equal(t, namespace, obj.Namespace, "the VS namespace should be as expected")
		assert.Equal(t, vsName, obj.Name, "the VS name should be as expected")
		assert.Equal(t, tc.desiredResource, obj.Status.DesiredResource, "the desired resource count reported in the object status should be as expected")

		/*if tc.verifyCPUCurrent {
			assert.NotNil(t, obj.Status.CurrentResource, "the reported CPU utilization percentage should be non-nil")
			assert.Equal(t, tc.CPUCurrent, obj.Status.CurrentResource, "the report CPU utilization percentage should be as expected")
		}*/
		/*var actualConditions []autoscalingv1.HorizontalScalerCondition
		// if err := json.Unmarshal([]byte(obj.ObjectMeta.Annotations["rio.io/scaling"]), &actualConditions); err != nil {
		// 	return true, nil, err
		// }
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
		*/
		tc.statusUpdated = true
		tc.scaleUpdated = true

		// // Every time we reconcile HPA object we are updating status.

		tc.processed <- obj.Name
		return true, obj, nil
	})

	fakeClient.AddReactor("get", "verticalscaling", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := &v1.AssemblyFactory{}
		actions := fakeClient.Actions()
		if actions[0].GetSubresource() == "scale" {
			tc.scaleUpdated = true
		}

		return true, obj, nil
	})


	fakeWatch := watch.NewFake()

	fakeClient.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))

	fakeClient.AddReactor("list", "horizontalscaling", func(action core.Action) (handled bool, ret runtime.Object, err error) {

		tc.Lock()
		defer tc.Unlock()

		metrics := &v2.ScalingMetricList{}
			assemblyMetric := v2.ScalingMetric{Metrics: tc.reportedLevels}
			metrics.Items = append(metrics.Items, assemblyMetric)

		return true, metrics, nil
	})

	return fakeClient
}

func (tc *testCase) verifyResults(t *testing.T) {
	tc.Lock()
	defer tc.Unlock()

	assert.Equal(t, tc.initialResource != tc.desiredResource, tc.scaleUpdated, "the scale should only be updated if we expected a change in replicas")
	// assert.True(t, tc.statusUpdated, "the status should have been updated")
	if tc.verifyEvents {
		assert.Equal(t, tc.initialResource != tc.desiredResource, tc.eventCreated, "an event should have been created only if we expected a change in replicas")
	}
	// t.Fatal("verify events")
}
func (tc *testCase) getScaleData(t *testing.T) ( *autoscalingv1.VerticalScalerList){
	namespace := "test-namespace"
	vsName := "test-vs"
	return &autoscalingv1.VerticalScalerList{
		Items: []autoscalingv1.VerticalScaler{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      vsName,
					Namespace: namespace,
					SelfLink:  "experimental/v1/namespaces/" + namespace + "/verticalscalers/" + vsName,
					OwnerReferences: []metav1.OwnerReference{
						{
							Kind:       "AssemblyFactory",
							Name:       "testAssembly-fac",
							UID:        "asf1001",
							APIVersion: string("v1"),
						},
					},
				},
					TypeMeta: metav1.TypeMeta{
						APIVersion: "v1",
						Kind: "VerticalScaling",
					},
				Id: string("vs1234"),
				Spec: autoscalingv1.VerticalScalerSpec{
					ScaleTargetRef: tc.resource.name,
					MinResource:         v2.VerticalScalerResource {
						CPU : 1,
					},
					MaxResource:         v2.VerticalScalerResource {
						CPU : 3,
					},
					Metrics: []autoscalingv1.MetricSpec{
						{
							Type:   "Resource",
							Object: &autoscalingv1.ObjectMetricSource{},
							Resource: &autoscalingv1.ResourceMetricSource{
								Name:           "cpu",
								MinTargetValue: "40",
								MaxTargetValue: "55",
								MetricTimeSpec: autoscalingv1.MetricTimeSpec{
									ScaleUpBy:         "1",
									ScaleDownBy:       "1",
								},
							},
						},
				},
			},
				Status: autoscalingv1.VerticalScalerStatus{
					CurrentResource: v2.VerticalScalerResource {
						CPU : 1,
					},
					DesiredResource: v2.VerticalScalerResource {
						CPU : 1,
					},
					LastScaleTime:   tc.lastScaleTime,
				},
			},
	},
	}
}

func (tc *testCase) setupController(t *testing.T) (*VerticalScalerController, informers.SharedInformerFactory) {
	testClient := tc.prepareTestClient(t)

	if tc.testClient != nil {
		testClient = tc.testClient
	}else if testClient!= nil{
		tc.testClient =testClient
	}

	// eventClient := &clientfake.Clientset{}

	testClient.AddReactor("create", "events", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := action.(core.CreateAction).GetObject().(*clientv1.Event)
		if tc.verifyEvents {
			lev, _ := strconv.ParseInt(tc.reportedLevels["asm11"], 10, 64)
			switch obj.Reason {
			case "SuccessfulRescale":
				assert.Equal(t, fmt.Sprintf("New size: %d; reason: cpu resource above target", tc.desiredResource), obj.Message)
			case "DesiredResourceComputed":
				assert.Equal(t, fmt.Sprintf(
					"Computed the desired num of replicas: %d (avgCPUutil: %d, current replicas: %d)",
					tc.desiredResource,
					(lev*100)/tc.reportedCPURequests[0].MilliValue(), tc.initialResource), obj.Message)
			default:
				assert.False(t, true, fmt.Sprintf("Unexpected event: %s / %s", obj.Reason, obj.Message))
			}
		}
		tc.eventCreated = true

		return true, obj, nil
	})

	informerFactory := informers.NewSharedInformerFactory(testClient, controller.NoResyncPeriodFunc())

	vsController := NewVerticalScalerController(
		testClient.Core(),
		testClient.Autoscalingv1(),
		informerFactory.Autoscaling().V1().VerticalScalers(),
		controller.NoResyncPeriodFunc(),
		testClient,
	)

	vsController.vsListerSynced = alwaysReady

	return vsController, informerFactory
}

func (tc *testCase) runTestWithController(t *testing.T, vsController *VerticalScalerController, informerFactory informers.SharedInformerFactory) {
	stop := make(chan struct{})
	defer close(stop)

		metric:= tc.getScaleData(t)

		_ = vsController.reconcileAutoscaler(&metric.Items[0])

	/*informerFactory.Start(stop)//
	go hpaController.Run(stop)//*/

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
	vsController, informerFactory := tc.setupController(t)
	tc.runTestWithController(t, vsController, informerFactory)
}

func TestScaleUp(t *testing.T) {
	tc := &testCase{
		minResource:         v2.VerticalScalerResource {
			CPU : 1,
		},
		maxResource:         v2.VerticalScalerResource {
			CPU : 3,
		},
		initialResource:         v2.VerticalScalerResource {
			CPU : 1,
		},
		desiredResource:         v2.VerticalScalerResource {
			CPU : 3,
		},
		CPUTarget:           60,
		verifyCPUCurrent:    true,
		verifyEvents:					true,
		reportedLevels:      map[string]string{"asm11":"120"},
		reportedCPURequests: []resource.Quantity{resource.MustParse("1.0")},
		useMetricsApi:       true,
	}
	tc.runTest(t)
}
