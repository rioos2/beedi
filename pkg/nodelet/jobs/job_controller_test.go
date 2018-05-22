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
	// core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	// clientfake "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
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
	count int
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
						UID:        "test1002",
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
				Account:   userAccount,
				SelfLink:  "api/v1/" + "/jobs/" + jobName,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Service",
						Name:       "test-service",
						UID:        "test1002",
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

func (f *fixture) listFailureJobs() []*v1.Job {
	namespace := "test-namespace"
	jobName := "test-job"
	// assemblyNamePrefix := "test-assembly"
	userAccount := "info@rioos.sh"

	return []*v1.Job{
		// Test without owner reference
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
			Id: "JOB101",
			Spec: &v1.Spec{
				Group:  v1.AssemblyJob,
				Action: v1.ActionDeploy,
				NodeID: f.nodeId,
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
		// Test with empty node id
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName + "3",
				Namespace: namespace,
				Account:   userAccount,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Assembly",
						Name:       "testAssembly-1",
						APIVersion: "v1",
					},
				},
			},
			Id: "JOB101",
			Spec: &v1.Spec{
				Group:  v1.AssemblyJob,
				Action: v1.ActionDeploy,
				NodeID: "",
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
		// Test without group
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName + "2",
				Namespace: namespace,
				Account:   userAccount,
				SelfLink:  "api/v1/" + "/jobs/" + jobName,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Service",
						Name:       "test-service",
						UID:        "test1002",
						APIVersion: "v1",
					},
				},
			},
			Spec: &v1.Spec{
				Action: v1.ActionDeploy,
				NodeID: f.nodeId,
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
	}
}

func (f *fixture) newController(jobWorkers map[v1.JobGroupType]JobInterface) (*JobController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	jobInformer := informerFactory.Job().V1().Jobs(metav1.ListOptions{NodeId: f.nodeId})
	controller := NewJobController(
		f.client,
		jobInformer,
		nil, //event recorder interface
		types.NodeName("testNode"),
		jobWorkers,
		f.nodeId,
		"127.0.0.1",
	)
	controller.jobListerSynced = map[string]cache.InformerSynced{
		"job": alwaysReady,
	}
	controller.recorder = record.NewFakeRecorder(100)
	fakeWatch := watch.NewFake()
	f.client.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))
	f.client.AddReactor("list", "jobs", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		obj := &v1.JobList{Items: make([]v1.Job, 0)}
		for _, js := range f.jobLister {
			obj.Items = append(obj.Items, *js)
		}
		return true, obj, nil
	})

	f.client.ClearActions() // ignore any client calls made in init()
	return controller, f.client, informerFactory
}

func (fa *fakeAssemblyWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	fmt.Printf("\nfake assembly job worker starts")
}

func (fa *fakeAssemblyWorker) SyncJobs(job nodetypes.JobUpdate) {
	fa.count += len(job.Jobs)
	fmt.Printf("\nserve jobs update ")
}

func (fa *fakeAssemblyWorker) ReSyncJobs(job nodetypes.JobUpdate) error {
	fmt.Printf("\nserve resync jobs update")
	return nil
}

func (fa *fakeServiceWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	fmt.Printf("\nfake service job worker starts")
}

func (fa *fakeServiceWorker) SyncJobs(job nodetypes.JobUpdate) {
	fa.count += len(job.Jobs)
	fmt.Printf("\nserve jobs update ")
}

func (fa *fakeServiceWorker) ReSyncJobs(job nodetypes.JobUpdate) error {
	fmt.Printf("\nserve resync jobs update")
	return nil
}

func TestJobHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = f.listJobs()
	// jobName := "test-job" + "1"
	// userAccount := "info@rioos.sh"
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)
	if asmWorker.count <= 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 1, asmWorker.count)
	}

	if serviceWorker.count <= 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 1, serviceWorker.count)
	}

	close(done)

}

func TestJobEmptyNamespaceHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = f.listJobs()
	for _, job := range f.jobLister {
		job.Namespace = ""
	}
	// jobName := "test-job" + "1"
	// userAccount := "info@rioos.sh"
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)
	if asmWorker.count != 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 0, asmWorker.count)
	}

	if serviceWorker.count != 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 0, serviceWorker.count)
	}

	close(done)

}

func TestJobDataInvalidHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = f.listFailureJobs()
	// jobName := "test-job" + "1"
	// userAccount := "info@rioos.sh"
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)
	if asmWorker.count != 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 0, asmWorker.count)
	}

	if serviceWorker.count != 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 0, serviceWorker.count)
	}

	close(done)

}

func TestLargeVolumeJobsHandling(t *testing.T) {
	f := newFixture(t)
	jobs2 := f.listJobs()
	expectedCount := 500
	// jobName := "test-job" + "1"
	// userAccount := "info@rioos.sh"
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
	}
	jobs := make([]*v1.Job, 0)
	for i := 0; i < expectedCount; i++ {
		jobasm := v1.Job{}
		jobsv := v1.Job{}

		jobasm = *jobs2[0]
		jobsv = *jobs2[1]
		jobasm.Id = fmt.Sprintf("%s-%d", jobasm.Id, i)
		jobsv.Id = fmt.Sprintf("%s-%d", jobsv.Id, i)
		jobasm.Name = fmt.Sprintf("%s-%d", jobasm.Name, i)
		jobsv.Name = fmt.Sprintf("%s-%d", jobsv.Name, i)
		jobs = append(jobs, &jobasm)
		jobs = append(jobs, &jobsv)
	}
	f.jobLister = jobs
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)
	if asmWorker.count != expectedCount {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", expectedCount, asmWorker.count)
	}

	if serviceWorker.count != expectedCount {
		t.Fatalf("Error sync service job: expected count %d, got %d", expectedCount, serviceWorker.count)
	}
	close(done)
}
