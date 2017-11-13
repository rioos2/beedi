/*
Copyright 2014 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package config


import (
	// "math/rand"
	// "reflect"
	// "sort"
	// "strconv"
	// "testing"
	// "time"
 //
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	// clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	// "gitlab.com/rioos/beedi/pkg/api"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "gitlab.com/rioos/beedi/pkg/securitycontext"
)

const (
	TestSource = "test"
)
/*
func expectEmptyChannel(t *testing.T, ch <-chan interface{}) {
	select {
	case update := <-ch:
		t.Errorf("Expected no update in channel, Got %v", update)
	default:
	}
}

type sortedJobs []*v1.Job

func (s sortedJobs) Len() int {
	return len(s)
}
func (s sortedJobs) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
func (s sortedJobs) Less(i, j int) bool {
	return s[i].Namespace < s[j].Namespace
}

func CreateValidJob(name, namespace string) *v1.Job {
	return &v1.Job{
		ObjectMeta: metav1.ObjectMeta{
			UID:       types.UID(name + namespace), // for the purpose of testing, this is unique enough
			Name:      name,
			Namespace: namespace,
		},
		Spec: v1.JobSpec{
			RestartPolicy: v1.RestartPolicyAlways,
			DNSPolicy:     v1.DNSClusterFirst,
			Containers: []v1.Container{
				{
					Name:                     "ctr",
					Image:                    "image",
					ImagePullPolicy:          "IfNotPresent",
					SecurityContext:          securitycontext.ValidSecurityContextWithContainerDefaults(),
					TerminationMessagePolicy: v1.TerminationMessageReadFile,
				},
			},
		},
	}
}
*/
func CreateJobUpdate(op v1.JobGroupType, source string, jobs ...*v1.Job) nodetypes.JobUpdate {
	return nodetypes.JobUpdate{Jobs: jobs, Op: op, Source: source}
}
/*

func createJobConfigTester(mode JobConfigNotificationMode) (chan<- interface{}, <-chan nodetypes.JobUpdate, *JobConfig) {
	eventBroadcaster := record.NewBroadcaster()
	config := NewJobConfig(mode, eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "nodelet"}))
	channel := config.Channel(TestSource)
	ch := config.Updates()
	return channel, ch, config
}

func expectJobUpdate(t *testing.T, ch <-chan nodetypes.JobUpdate, expected ...nodetypes.JobUpdate) {
	for i := range expected {
		update := <-ch
		sort.Sort(sortedJobs(update.Jobs))
		sort.Sort(sortedJobs(expected[i].Jobs))
		// Make copies of the expected/actual update to compare all fields
		// except for "Jobs", which are compared separately below.
		expectedCopy, updateCopy := expected[i], update
		expectedCopy.Jobs, updateCopy.Jobs = nil, nil
		if !apiequality.Semantic.DeepEqual(expectedCopy, updateCopy) {
			t.Fatalf("Expected %#v, Got %#v", expectedCopy, updateCopy)
		}

		if len(expected[i].Jobs) != len(update.Jobs) {
			t.Fatalf("Expected %#v, Got %#v", expected[i], update)
		}
		// Compare jobs one by one. This is necessary because we don't want to
		// compare local annotations.
		for j := range expected[i].Jobs {
			if jobsDifferSemantically(expected[i].Jobs[j], update.Jobs[j]) || !reflect.DeepEqual(expected[i].Jobs[j].Status, update.Jobs[j].Status) {
				t.Fatalf("Expected %#v, Got %#v", expected[i].Jobs[j], update.Jobs[j])
			}
		}
	}
	expectNoJobUpdate(t, ch)
}

func expectNoJobUpdate(t *testing.T, ch <-chan nodetypes.JobUpdate) {
	select {
	case update := <-ch:
		t.Errorf("Expected no update in channel, Got %#v", update)
	default:
	}
}

func TestNewJobAdded(t *testing.T) {
	channel, ch, config := createJobConfigTester(JobConfigNotificationIncremental)

	// see an update
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new")))

	config.Sync()
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, nodetypes.AllSource, CreateValidJob("foo", "new")))
}

func TestNewJobAddedInvalidNamespace(t *testing.T) {
	channel, ch, config := createJobConfigTester(JobConfigNotificationIncremental)

	// see an update
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", ""))
	channel <- jobUpdate
	config.Sync()
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, nodetypes.AllSource))
}

func TestNewJobAddedDefaultNamespace(t *testing.T) {
	channel, ch, config := createJobConfigTester(JobConfigNotificationIncremental)

	// see an update
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "default"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "default")))

	config.Sync()
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, nodetypes.AllSource, CreateValidJob("foo", "default")))
}

func TestNewJobAddedDifferentNamespaces(t *testing.T) {
	channel, ch, config := createJobConfigTester(JobConfigNotificationIncremental)

	// see an update
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "default"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "default")))

	// see an update in another namespace
	jobUpdate = CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new")))

	config.Sync()
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, nodetypes.AllSource, CreateValidJob("foo", "default"), CreateValidJob("foo", "new")))
}

func TestInvalidJobFiltered(t *testing.T) {
	channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

	// see an update
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new")))

	// add an invalid update
	jobUpdate = CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, &v1.Job{ObjectMeta: metav1.ObjectMeta{Name: "foo"}})
	channel <- jobUpdate
	expectNoJobUpdate(t, ch)
}

func TestNewJobAddedSnapshotAndUpdates(t *testing.T) {
	channel, ch, config := createJobConfigTester(JobConfigNotificationSnapshotAndUpdates)

	// see an set
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, TestSource, CreateValidJob("foo", "new")))

	config.Sync()
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, nodetypes.AllSource, CreateValidJob("foo", "new")))

	// container updates are separated as UPDATE
	job := *jobUpdate.Jobs[0]
	job.Spec.Containers = []v1.Container{{Name: "bar", Image: "test", ImagePullPolicy: v1.PullIfNotPresent, TerminationMessagePolicy: v1.TerminationMessageReadFile}}
	channel <- CreateJobUpdate(nodetypes.ADD_POD, TestSource, &job)
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, &job))
}

func TestNewJobAddedSnapshot(t *testing.T) {
	channel, ch, config := createJobConfigTester(JobConfigNotificationSnapshot)

	// see an set
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, TestSource, CreateValidJob("foo", "new")))

	config.Sync()
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, nodetypes.AllSource, CreateValidJob("foo", "new")))

	// container updates are separated as UPDATE
	job := *jobUpdate.Jobs[0]
	job.Spec.Containers = []v1.Container{{Name: "bar", Image: "test", ImagePullPolicy: v1.PullIfNotPresent, TerminationMessagePolicy: v1.TerminationMessageReadFile}}
	channel <- CreateJobUpdate(nodetypes.ADD_POD, TestSource, &job)
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.SET_POD, TestSource, &job))
}

func TestNewJobAddedUpdatedREMOVE_PODd(t *testing.T) {
	channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

	// should register an add
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new")))

	// should ignore ADDs that are identical
	expectNoJobUpdate(t, ch)

	// an nodetypes.ADD_POD should be converted to nodetypes.UPDATE_POD
	job := CreateValidJob("foo", "new")
	job.Spec.Containers = []v1.Container{{Name: "bar", Image: "test", ImagePullPolicy: v1.PullIfNotPresent, TerminationMessagePolicy: v1.TerminationMessageReadFile}}
	jobUpdate = CreateJobUpdate(nodetypes.ADD_POD, TestSource, job)
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, job))

	jobUpdate = CreateJobUpdate(nodetypes.REMOVE_POD, TestSource, CreateValidJob("foo", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.REMOVE_POD, TestSource, job))
}

func TestNewJobAddedDelete(t *testing.T) {
	channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

	// should register an add
	addedJob := CreateValidJob("foo", "new")
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, addedJob)
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, addedJob))

	// mark this job as deleted
	timestamp := metav1.NewTime(time.Now())
	deletedJob := CreateValidJob("foo", "new")
	deletedJob.ObjectMeta.DeletionTimestamp = &timestamp
	jobUpdate = CreateJobUpdate(nodetypes.DELETE_POD, TestSource, deletedJob)
	channel <- jobUpdate
	// the existing job should be gracefully deleted
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.DELETE_POD, TestSource, addedJob))
}

func TestNewJobAddedUpdatedSet(t *testing.T) {
	channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

	// should register an add
	jobUpdate := CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"), CreateValidJob("foo2", "new"), CreateValidJob("foo3", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"), CreateValidJob("foo2", "new"), CreateValidJob("foo3", "new")))

	// should ignore ADDs that are identical
	expectNoJobUpdate(t, ch)

	// should be converted to an nodetypes.ADD_POD, nodetypes.REMOVE_POD, and nodetypes.UPDATE_POD
	job := CreateValidJob("foo2", "new")
	job.Spec.Containers = []v1.Container{{Name: "bar", Image: "test", ImagePullPolicy: v1.PullIfNotPresent, TerminationMessagePolicy: v1.TerminationMessageReadFile}}
	jobUpdate = CreateJobUpdate(nodetypes.SET_POD, TestSource, job, CreateValidJob("foo3", "new"), CreateValidJob("foo4", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch,
		CreateJobUpdate(nodetypes.REMOVE_POD, TestSource, CreateValidJob("foo", "new")),
		CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo4", "new")),
		CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, job))
}

func TestNewJobAddedSetReconciled(t *testing.T) {
	// Create and touch new test jobs, return the new jobs and touched job. We should create new job list
	// before touching to avoid data race.
	newTestJobs := func(touchStatus, touchSpec bool) ([]*v1.Job, *v1.Job) {
		jobs := []*v1.Job{
			CreateValidJob("changeable-job-0", "new"),
			CreateValidJob("constant-job-1", "new"),
			CreateValidJob("constant-job-2", "new"),
		}
		if touchStatus {
			jobs[0].Status = v1.JobStatus{Message: strconv.Itoa(rand.Int())}
		}
		if touchSpec {
			jobs[0].Spec.Containers[0].Name = strconv.Itoa(rand.Int())
		}
		return jobs, jobs[0]
	}
	for _, op := range []nodetypes.JobOperation{
		nodetypes.ADD_POD,
		nodetypes.SET_POD,
	} {
		var jobWithStatusChange *v1.Job
		jobs, _ := newTestJobs(false, false)
		channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

		// Use SET to initialize the config, especially initialize the source set
		channel <- CreateJobUpdate(nodetypes.SET_POD, TestSource, jobs...)
		expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, jobs...))

		// If status is not changed, no reconcile should be triggered
		channel <- CreateJobUpdate(op, TestSource, jobs...)
		expectNoJobUpdate(t, ch)

		// If the job status is changed and not updated, a reconcile should be triggered
		jobs, jobWithStatusChange = newTestJobs(true, false)
		channel <- CreateJobUpdate(op, TestSource, jobs...)
		expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.RECONCILE_POD, TestSource, jobWithStatusChange))

		// If the job status is changed, but the job is also updated, no reconcile should be triggered
		jobs, jobWithStatusChange = newTestJobs(true, true)
		channel <- CreateJobUpdate(op, TestSource, jobs...)
		expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, jobWithStatusChange))
	}
}

func TestInitialEmptySet(t *testing.T) {
	for _, test := range []struct {
		mode JobConfigNotificationMode
		op   nodetypes.JobOperation
	}{
		{JobConfigNotificationIncremental, nodetypes.ADD_POD},
		{JobConfigNotificationSnapshot, nodetypes.SET_POD},
		{JobConfigNotificationSnapshotAndUpdates, nodetypes.SET_POD},
	} {
		channel, ch, _ := createJobConfigTester(test.mode)

		// should register an empty JobUpdate operation
		jobUpdate := CreateJobUpdate(nodetypes.SET_POD, TestSource)
		channel <- jobUpdate
		expectJobUpdate(t, ch, CreateJobUpdate(test.op, TestSource))

		// should ignore following empty sets
		jobUpdate = CreateJobUpdate(nodetypes.SET_POD, TestSource)
		channel <- jobUpdate
		jobUpdate = CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo", "new"))
		channel <- jobUpdate
		expectJobUpdate(t, ch, CreateJobUpdate(test.op, TestSource, CreateValidJob("foo", "new")))
	}
}

func TestJobUpdateAnnotations(t *testing.T) {
	channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

	job := CreateValidJob("foo2", "new")
	job.Annotations = make(map[string]string, 0)
	job.Annotations["rioos.io/blah"] = "blah"

	clone, err := api.Scheme.DeepCopy(job)
	if err != nil {
		t.Fatalf("%v", err)
	}

	jobUpdate := CreateJobUpdate(nodetypes.SET_POD, TestSource, CreateValidJob("foo1", "new"), clone.(*v1.Job), CreateValidJob("foo3", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, CreateValidJob("foo1", "new"), job, CreateValidJob("foo3", "new")))

	job.Annotations["Rioos.io/blah"] = "superblah"
	jobUpdate = CreateJobUpdate(nodetypes.SET_POD, TestSource, CreateValidJob("foo1", "new"), job, CreateValidJob("foo3", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, job))

	job.Annotations["rioos.io/otherblah"] = "doh"
	jobUpdate = CreateJobUpdate(nodetypes.SET_POD, TestSource, CreateValidJob("foo1", "new"), job, CreateValidJob("foo3", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, job))

	delete(job.Annotations, "rioos.io/blah")
	jobUpdate = CreateJobUpdate(nodetypes.SET_POD, TestSource, CreateValidJob("foo1", "new"), job, CreateValidJob("foo3", "new"))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, job))
}

func TestJobUpdateLabels(t *testing.T) {
	channel, ch, _ := createJobConfigTester(JobConfigNotificationIncremental)

	job := CreateValidJob("foo2", "new")
	job.Labels = make(map[string]string, 0)
	job.Labels["key"] = "value"

	clone, err := api.Scheme.DeepCopy(job)
	if err != nil {
		t.Fatalf("%v", err)
	}

	jobUpdate := CreateJobUpdate(nodetypes.SET_POD, TestSource, clone.(*v1.Job))
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.ADD_POD, TestSource, job))

	job.Labels["key"] = "newValue"
	jobUpdate = CreateJobUpdate(nodetypes.SET_POD, TestSource, job)
	channel <- jobUpdate
	expectJobUpdate(t, ch, CreateJobUpdate(nodetypes.UPDATE_POD, TestSource, job))

}
*/
