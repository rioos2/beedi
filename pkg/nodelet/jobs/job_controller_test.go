/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	"fmt"
	"testing"
  "time"


  // corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
  nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
  core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
  "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
  // "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
  // clientfake "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t             *testing.T
	client        *fake.Clientset
	jobLister     []*v1.Job
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}


func alwaysReady() bool { return true }

type fakeResource struct {
  uuid      string
	name       string
	api_version string
	kind       string
}


type fakeAssemblyWorker struct {

}

type fakeServiceWorker struct {

}

type testCase struct {
	// sync.Mutex
  jobGroup v1.JobGroupType
  jobAction v1.ActionType
  nodeId  string

	processed chan string
	// Target resource information.
	resource *fakeResource

	// Last scale time
	lastScaleTime *metav1.Time

	// override the test clients
	testClient        *fake.Clientset
}


func (tc *testCase) prepareTestClient(t *testing.T) (*fake.Clientset) {
	namespace := "test-namespace"
	jobName := "test-job"
	// assemblyNamePrefix := "test-assembly"
  // userAccount := "info@riocorp.io"
	// TODO: also test with TargetSelector
	// selector := map[string]string{"name": assemblyNamePrefix}

	// tc.Lock()

	// TODO(madhusudancs): HPA only supports resources in extensions/v1beta1 right now. Add
	// tests for "v1" replicationcontrollers when HPA adds support for cross-group scale.
	if tc.resource == nil {
		tc.resource = &fakeResource{
			name:       namespace,
			api_version: "v1",
			kind:       "Assembly",
      uuid:       "asm1001",
		}
	}
	// tc.Unlock()

	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("list", "jobs", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		// tc.Lock()
		// defer tc.Unlock()

		obj := &v1.JobList{
			Items: []v1.Job{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      jobName,
						Namespace: namespace,
						SelfLink:  "api/v1/" + "/jobs/" + jobName,
            OwnerReferences: []metav1.OwnerReference{
              {
                Kind:       tc.resource.kind,
                Name:       tc.resource.name,
                // UUID:       tc.uuid,
                APIVersion: tc.resource.api_version,
              },
            },
					},
					Spec: &v1.Spec{
						Group: v1.AssemblyJob,
            Action: v1.ActionDeploy,
            NodeID:     tc.nodeId,
					},
					Status: &v1.JobStatus{
            Phase: v1.JobPending,
					},
				},
        {
          ObjectMeta: metav1.ObjectMeta{
            Name:      jobName,
            Namespace: namespace,
            SelfLink:  "api/v1/" + "/jobs/" + jobName,
            OwnerReferences: []metav1.OwnerReference{
              {
                Kind:       "Service",
                Name:       "test-service",
                // UUID:       tc.uuid,
                APIVersion: tc.resource.api_version,
              },
            },
          },
          Spec: &v1.Spec{
            Group: v1.ServiceJob,
            Action: v1.ActionDeploy,
            NodeID:  tc.nodeId,
          },
          Status: &v1.JobStatus{
            Phase: v1.JobPending,
          },
        },
			},
		}

		return true, obj, nil
	})

	// fakeWatch := watch.NewFake()
	// fakeClient.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))

	return fakeClient
}


func (tc *testCase) setupController(t *testing.T) *JobController {
	testClient := tc.prepareTestClient(t)
	if tc.testClient != nil {
		testClient = tc.testClient
	}

	// eventClient := &clientfake.Clientset{}
	// eventClient.AddReactor("create", "events", func(action core.Action) (handled bool, ret runtime.Object, err error) {
	// 	tc.Lock()
	// 	defer tc.Unlock()
  //
	// 	obj := action.(core.CreateAction).GetObject().(*clientv1.Event)
	// 	if tc.verifyEvents {
	// 		switch obj.Reason {
	// 		case "SuccessfulRescale":
	// 			assert.Equal(t, fmt.Sprintf("New size: %d; reason: cpu resource utilization (percentage of request) above target", tc.desiredReplicas), obj.Message)
	// 		case "DesiredReplicasComputed":
	// 			assert.Equal(t, fmt.Sprintf(
	// 				"Computed the desired num of replicas: %d (avgCPUutil: %d, current replicas: %d)",
	// 				tc.desiredReplicas,
	// 				(int64(tc.reportedLevels[0])*100)/tc.reportedCPURequests[0].MilliValue(), tc.initialReplicas), obj.Message)
	// 		default:
	// 			assert.False(t, true, fmt.Sprintf("Unexpected event: %s / %s", obj.Reason, obj.Message))
	// 		}
	// 	}
	// 	tc.eventCreated = true
	// 	return true, obj, nil
	// })

	jobController := NewJobController(
		testClient,
		nil, //event recorder interface
		types.NodeName("testNode"),
		map[v1.JobGroupType]JobInterface{
      v1.AssemblyJob: fakeAssemblyWorker{},
      v1.ServiceJob: fakeAssemblyWorker{},
    },
		"nod12345",
		"127.0.0.1",
	)

	return jobController
}


func (fa fakeAssemblyWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
  fmt.Printf("fake assembly job worker starts")
}

func (fa fakeAssemblyWorker) SetJob(job nodetypes.JobUpdate) {
  fmt.Printf("serve jobs update")
}

func (fa fakeServiceWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
  fmt.Printf("fake service job worker starts")
}

func (fa fakeServiceWorker) SetJob(job nodetypes.JobUpdate) {
  fmt.Printf("serve jobs update")
}

func TestJobHandling(t *testing.T) {
  tc := &testCase{
    nodeId: "nod12345",
  }
	jobCtrl := tc.setupController(t)
	done := make(chan struct{})
	jobCtrl.Run(done,tc.nodeId, "127.0.0.1")
  time.Sleep(10*time.Second)
  close(done)

}
