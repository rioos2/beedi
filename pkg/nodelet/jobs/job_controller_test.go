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

const (
	namespace   = "test-namespace"
	jobName     = "test-job"
	userAccount = "info@rioos.sh"
)

type fakeAssemblyWorker struct {
	count int
}

type fakeServiceWorker struct {
	count int
}

type fakeBuildWorker struct {
	count int
}

func remove(s []*v1.Job, name string) []*v1.Job {
	res := make([]*v1.Job, 0)
	for _, j := range s {
		if j.Name != name {
			res = append(res, j)
		}
	}
	return res
}

func get(s []*v1.Job, name string) *v1.Job {
	for _, j := range s {
		if j.Name == name {
			return j
		}
	}
	return nil
}

func (f *fixture) listJobs() []*v1.Job {

	return []*v1.Job{
		// Test
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName + "asm",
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
				Name:      jobName + "svc",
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
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName + "bld",
				Namespace: namespace,
				Account:   userAccount,
				SelfLink:  "api/v1/" + "/jobs/" + jobName,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Build",
						Name:       "test-build",
						UID:        "test1003",
						APIVersion: "v1",
					},
				},
			},
			Spec: &v1.Spec{
				Group:  v1.BuildJob,
				Action: v1.ActionCreate,
				NodeID: f.nodeId,
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
	}
}

func (f *fixture) listFailureJobs() []*v1.Job {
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
	controller := NewJobController(
		f.client,
		informerFactory.Job().V1().Jobs(metav1.ListOptions{NodeId: f.nodeId}),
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
	fmt.Printf("\nserve assembly jobs update")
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
	fmt.Printf("\nserve service jobs update ")
}

func (fa *fakeServiceWorker) ReSyncJobs(job nodetypes.JobUpdate) error {
	fmt.Printf("\nserve resync jobs update")
	return nil
}

func (fa *fakeBuildWorker) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	fmt.Printf("\nfake build job worker starts")
}

func (fa *fakeBuildWorker) SyncJobs(job nodetypes.JobUpdate) {
	fa.count += len(job.Jobs)
	fmt.Printf("\n serve build jobs update ")
}

func (fa *fakeBuildWorker) ReSyncJobs(job nodetypes.JobUpdate) error {
	fmt.Printf("\nserve build resync jobs update")
	return nil
}

func TestJobHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = f.listJobs()
	// jobName := "test-job" + "1"
	// userAccount := "info@rioos.sh"
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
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

	if buildWorker.count <= 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 1, buildWorker.count)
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
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)
	fmt.Printf("\n  assembly: %d, service: %d, build: %d", asmWorker.count, serviceWorker.count, buildWorker.count)
	if asmWorker.count == 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 1, asmWorker.count)
	}

	if serviceWorker.count == 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 1, serviceWorker.count)
	}

	if buildWorker.count == 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 1, buildWorker.count)
	}

	close(done)
}

func TestJobDataInvalidHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = f.listFailureJobs()
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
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

	if buildWorker.count != 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 0, buildWorker.count)
	}

	close(done)

}

func TestLargeVolumeJobsHandling(t *testing.T) {
	f := newFixture(t)
	jobsList := f.listJobs()
	expectedCount := 500
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
	}
	jobs := make([]*v1.Job, 0)
	for i := 0; i < expectedCount; i++ {
		jobasm := v1.Job{}
		jobsv := v1.Job{}
		jobbl := v1.Job{}
		jobasm = *jobsList[0]
		jobsv = *jobsList[1]
		jobbl = *jobsList[2]
		jobasm.Id = fmt.Sprintf("%s-%d", jobasm.Id, i)
		jobsv.Id = fmt.Sprintf("%s-%d", jobsv.Id, i)
		jobbl.Id = fmt.Sprintf("%s-%d", jobbl.Id, i)
		jobasm.Name = fmt.Sprintf("%s-%d", jobasm.Name, i)
		jobsv.Name = fmt.Sprintf("%s-%d", jobsv.Name, i)
		jobbl.Name = fmt.Sprintf("%s-%d", jobbl.Name, i)

		jobs = append(jobs, &jobasm)
		jobs = append(jobs, &jobsv)
		jobs = append(jobs, &jobbl)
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

	if buildWorker.count != expectedCount {
		t.Fatalf("Error sync build job: expected count %d, got %d", expectedCount, buildWorker.count)
	}
	close(done)
}

func TestJobEmptyHandling(t *testing.T) {
	f := newFixture(t)
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)

	if asmWorker.count != 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 1, asmWorker.count)
	}

	if serviceWorker.count != 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 1, serviceWorker.count)
	}

	if buildWorker.count != 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 1, buildWorker.count)
	}

	close(done)
}

func TestJobAssemblyEmptyHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = remove(f.listJobs(), jobName+"asm")
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)

	fmt.Printf("assembly: %d, service: %d, build: %d", asmWorker.count, serviceWorker.count, buildWorker.count)
	if asmWorker.count != 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 1, asmWorker.count)
	}

	if serviceWorker.count == 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 1, serviceWorker.count)
	}

	if buildWorker.count == 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 1, buildWorker.count)
	}

	close(done)
}

func TestJobAssemblyServiceEmptyHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = remove(f.listJobs(), jobName+"asm")
	f.jobLister = remove(f.jobLister, jobName+"svc")
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)

	fmt.Printf("assembly: %d, service: %d, build: %d", asmWorker.count, serviceWorker.count, buildWorker.count)
	if asmWorker.count != 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 1, asmWorker.count)
	}

	if serviceWorker.count != 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 1, serviceWorker.count)
	}

	if buildWorker.count == 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 1, buildWorker.count)
	}

	close(done)
}

func TestJobEmptyNodeIdHandling(t *testing.T) {
	f := newFixture(t)
	f.jobLister = f.listJobs()
	if j := get(f.jobLister, jobName+"svc"); j != nil {
		j.Spec.NodeID = ""
	}
	asmWorker := &fakeAssemblyWorker{}
	serviceWorker := &fakeServiceWorker{}
	buildWorker := &fakeBuildWorker{}
	jobWorkers := map[v1.JobGroupType]JobInterface{
		v1.AssemblyJob: asmWorker,
		v1.ServiceJob:  serviceWorker,
		v1.BuildJob:    buildWorker,
	}
	controller, _, informerFactory := f.newController(jobWorkers)
	done := make(chan struct{})
	informerFactory.Start(done)
	controller.Run(done)
	time.Sleep(1 * time.Second)

	fmt.Printf("assembly: %d, service: %d, build: %d", asmWorker.count, serviceWorker.count, buildWorker.count)
	if asmWorker.count == 0 {
		t.Fatalf("Error sync assembly job: expected count %d, got %d", 1, asmWorker.count)
	}

	if serviceWorker.count != 0 {
		t.Fatalf("Error sync service job: expected count %d, got %d", 1, serviceWorker.count)
	}

	if buildWorker.count == 0 {
		t.Fatalf("Error sync build job: expected count %d, got %d", 1, buildWorker.count)
	}

	close(done)
}
