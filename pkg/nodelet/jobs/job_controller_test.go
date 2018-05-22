/* Copyright (c) 2018 Rio Advancement Inc. */

package jobs

import (
	"fmt"
	"testing"
	"time"

	// corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	// clientfake "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t         *testing.T
	client    *fake.Clientset
	jobLister []*v1.Job
	nodeId    string
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	f.nodeId = "nod12345"
	return f
}

func alwaysReady() bool { return true }

type fakeResource struct {
	uuid        string
	name        string
	api_version string
	kind        string
}

type fakeAssemblyWorker struct {
}

type fakeServiceWorker struct {
	count int
}

func (f *fixture) listJobs() []*v1.Job {
	namespace := "test-namespace"
	jobName := "test-job"
	// assemblyNamePrefix := "test-assembly"
	userAccount := "info@rioos.sh"

	return []*v1.Job{
		// Test
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName + "1",
				Namespace: namespace,
				Account:   userAccount,
				SelfLink:  "api/v1/" + "/jobs/" + jobName,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Assembly",
						Name:       "testAssembly-1",
						APIVersion: "v1",
					},
				},
			},
			Spec: &v1.Spec{
				Group:  v1.AssemblyJob,
				Action: v1.ActionDeploy,
				NodeID: f.nodeId,
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName + "2",
				Namespace: namespace,
				SelfLink:  "api/v1/" + "/jobs/" + jobName,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Service",
						Name:       "test-service",
						APIVersion: "v1",
					},
				},
			},
			Spec: &v1.Spec{
				Group:  v1.ServiceJob,
				Action: v1.ActionDeploy,
				NodeID: f.nodeId,
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
	}
}

func (f *fixture) newController() (*JobController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	jobInformer := informerFactory.Job().V1().Jobs(metav1.ListOptions{NodeID: f.nodeId})
	controller := NewJobController(
		testClient,
		jobInformer,
		nil, //event recorder interface
		types.NodeName("testNode"),
		map[v1.JobGroupType]JobInterface{
			v1.AssemblyJob: fakeAssemblyWorker{},
			v1.ServiceJob:  fakeAssemblyWorker{},
		},
		f.nodeId,
		"127.0.0.1",
	)
	controller.jobListerSynced = alwaysReady
	controller.eventRecorder = record.NewFakeRecorder(100)
	for _, js := range f.jobLister {
		informerFactory.Job().V1().Jobs().Informer().GetIndexer().Add(js)
	}
	f.client.ClearActions() // ignore any client calls made in init()
	return jobController, f.client, informerFactory
}

func (fa *fakeAssemblyWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	fmt.Printf("fake assembly job worker starts")
}

func (fa *fakeAssemblyWorker) SetJob(job nodetypes.JobUpdate) {
	fmt.Printf("serve jobs update")
}

func (fa *fakeServiceWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	fmt.Printf("fake service job worker starts")
}

func (fa *fakeServiceWorker) SetJob(job nodetypes.JobUpdate) {
	fmt.Printf("serve jobs update")
}

func TestJobHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = listJobs()
	jobName := "test-job" + "1"
	userAccount := "info@rioos.sh"

	controller, _, _ := f.newController()
	done := make(chan struct{})
	controller.Run(done, tc.nodeId, "127.0.0.1")
	// err := controller.syncJob(userAccount + "/" + jobName)
	// if err != nil {
	// 	t.Fatalf("Error while call syncjob, Err:%#v", err)
	// }
	time.Sleep(10 * time.Second)
	close(done)

}
