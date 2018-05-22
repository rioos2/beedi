/* Copyright (c) 2018 Rio Advancement Inc. */

package jobs

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	jobinformers "gitlab.com/rioos/beedi/pkg/client/informers/job/v1"
	joblisters "gitlab.com/rioos/beedi/pkg/client/listers/job/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation/field"

	controller "gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/nodelet/config"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

type JobController struct {
	aranClient clientset.Interface

	config *config.JobConfig

	jobInformer jobinformers.JobInformer

	recorder record.EventRecorder

	nodeID string

	nodeIP string

	jobLock sync.RWMutex
	// map of source name to job uid to job reference
	jobs map[string]*v1.Job

	jobWorkers map[v1.JobGroupType]JobInterface
	// job Controllers that need to be synced
	queue workqueue.RateLimitingInterface

	syncHandler     func(afKey string) error
	jobLister       joblisters.JobLister
	jobListerSynced cache.InformerSyncedMap
}

func NewJobController(
	aranClient clientset.Interface,
	jobInformer jobinformers.JobInformer,
	recorder record.EventRecorder,
	nodeName types.NodeName,
	jobWorkers map[v1.JobGroupType]JobInterface,
	nodeID string,
	nodeIP string,
) *JobController {

	glog.V(4).Infof("initializing  job controller for the node %s/%s ", nodeID, nodeIP)
	jc := &JobController{
		aranClient:  aranClient,
		recorder:    recorder,
		jobWorkers:  jobWorkers,
		nodeID:      nodeID,
		nodeIP:      nodeIP,
		jobs:        make(map[string]*v1.Job),
		queue:       workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(2*time.Second, 1*time.Minute), "job-controller"),
		jobInformer: jobInformer,
	}

	jobInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    jc.enqueueJob,
		UpdateFunc: jc.updateJob,
		DeleteFunc: jc.enqueueJob,
	})

	jc.jobLister = jobInformer.Lister()
	jc.jobListerSynced = map[string]cache.InformerSynced{
		"job": jobInformer.Informer().HasSynced,
	}
	jc.syncHandler = jc.syncJob

	return jc
}

func (jc *JobController) Run(done <-chan struct{}) {
	for groupName, worker := range jc.jobWorkers {
		glog.V(4).Infof("starting job worker %v for the node %s ", groupName, jc.nodeID)
		go worker.Run(done, jc.nodeID, jc.nodeIP)
		glog.V(4).Infof("started job worker %v", groupName)
		// wait 3 seconds between one worker to another
		// time.Sleep(3 * time.Second)
	}

	if !cache.WaitForCacheSyncMap("job-controller", done, jc.jobListerSynced) {
		return
	}
	for i := 0; i < len(jc.jobWorkers); i++ {
		go wait.Until(jc.worker, time.Second, done)
	}
}

func (as *JobController) updateJob(old, cur interface{}) {
	as.enqueueJob(cur)
}

func (as *JobController) enqueueJob(obj interface{}) {
	key, err := controller.OriginKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}

	as.queue.Add(key)
}

func (as *JobController) worker() {
	for as.processNextWorkItem() {
	}
}

func (as *JobController) processNextWorkItem() bool {
	key, quit := as.queue.Get()
	if quit {
		return false
	}
	defer as.queue.Done(key)
	err := as.syncHandler(key.(string))
	if err == nil {
		as.queue.Forget(key)
		return true
	}
	utilruntime.HandleError(fmt.Errorf("Failed to sync assembly (%s) err: %v", key, err))
	as.queue.AddRateLimited(key)

	return true
}

func (as *JobController) syncJob(key string) error {
	startTime := time.Now()
	defer func() {
		glog.V(4).Infof("Finished syncing assembly %q (%v)", key, time.Now().Sub(startTime))
	}()

	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}

	job, err := as.jobLister.Jobs(namespace).Get(name)

	if errors.IsNotFound(err) {
		glog.V(4).Infof("Job (%s/%s) has been deleted", name, namespace)
		return nil
	}

	for _, jobUpdate := range as.merge(job) {
		if err := as.Merge(*jobUpdate); err != nil {
			return err
		}
	}

	return nil
}

func (s *JobController) merge(change interface{}) map[v1.JobGroupType]*nodetypes.JobUpdate {
	s.jobLock.Lock()
	defer s.jobLock.Unlock()
	allGroup := make(map[v1.JobGroupType]*nodetypes.JobUpdate, len(v1.NodeletSupportedGroups))
	type jobList []*v1.Job
	allJobs := make(map[v1.JobGroupType]jobList, 0)
	unknownJobs := []*v1.Job{}

	jobs := s.jobs
	if jobs == nil {
		jobs = make(map[string]*v1.Job)
	}

	add := func(ref *v1.Job) {
		var ok bool
		for _, group := range v1.NodeletSupportedGroups {
			if ref.Spec.Group == group {
				ok = true
				allJobs[group] = append(allJobs[group], ref)
			}
		}
		if !ok {
			unknownJobs = append(unknownJobs, ref)
		}
	}

	// updateJobFunc is the local function which updates the job cache *oldJobs* with new jobs *newJobs*.
	// After updated, new job will be stored in the job cache *jobs*.
	// Notice that *jobs* and *oldJobs* could be the same cache.
	updateJobsFunc := func(newJobs []*v1.Job, oldJobs, jobs map[string]*v1.Job) {

		filtered := s.filterInvalidJobs(newJobs)
		for _, ref := range filtered {
			if existing, found := oldJobs[ref.Id]; found {
				jobs[ref.Id] = existing
				needUpdate := checkAndUpdateJob(existing, ref)
				if !needUpdate {
					fmt.Printf("already process on worker skip schedule job (%s) \n", ref.Id)
					continue
				}
				add(ref)
			} else {
				glog.V(4).Infof("Schedule job (%s) process on worker (%v) \n", ref.Id, ref.Spec.Group)
				recordJobFirstSeenTime(ref)
				jobs[ref.Id] = ref
				add(ref)
			}

		}
	}

	if job, ok := change.(*v1.Job); ok {
		updateJobsFunc([]*v1.Job{job}, jobs, jobs)
	}

	s.jobs = jobs

	if len(unknownJobs) > 0 {
		glog.V(4).Infof("received %d unknown jobs : %#v", len(unknownJobs), unknownJobs)
	}

	for group, jobs := range allJobs {
		allGroup[group] = &nodetypes.JobUpdate{Op: group, Jobs: copyJobs(jobs), Source: "shared-informer"}
	}

	return allGroup
}

// checkAndUpdateJob updates existing, and:
// * if any changes in spec or status
func checkAndUpdateJob(existing, ref *v1.Job) (needUpdate bool) {
	if !(reflect.DeepEqual(existing.Spec, ref.Spec) && reflect.DeepEqual(existing.Status, ref.Status)) { //
		existing.Spec = ref.Spec
		existing.Status = ref.Status
		needUpdate = true
		return
	}
	needUpdate = false
	return
}

func (s *JobController) filterInvalidJobs(jobs []*v1.Job) (filtered []*v1.Job) {
	names := sets.String{}
	for i, job := range jobs {
		ref, _ := job.Ref()
		glog.Infof("validating Job[%d] (%s) for %s ", i+1, job.Id, ref)
		var errlist field.ErrorList

		if job.Spec == nil || len(string(ref)) == 0 {
			glog.Warningf("Deprecation:RIO_OS > Missing kind for JOB (%s).", job.Id)
			glog.Warningf("Job (%s) doesn't have parent reference uid. Can't process Job.", job.Name)
			continue
		}
		if !s.isValidNodeJob(job) {
			glog.V(4).Infof("Job doesn't belongs this node (%s) received (%s) jobs ", s.nodeID, job.Name)
			// Job Not belongs this node , This may fix when jobs/watch for specific node
			continue
		}

		name := string(job.Id)
		if names.Has(name) {
			// TODO: when validation becomes versioned, this gets a bit
			// more complicated.
			errlist = append(errlist, field.Duplicate(field.NewPath("metadata", "name"), job.Name))
			continue
		} else {
			names.Insert(name)
		}

		filtered = append(filtered, job)
	}
	return
}

func copyJobs(sourceJobs []*v1.Job) []*v1.Job {
	jobs := []*v1.Job{}
	for _, source := range sourceJobs {
		// Use a deep copy here just in case
		job, err := api.Scheme.Copy(source)
		if err != nil {
			glog.Errorf("unable to copy job: %v", err)
		}
		jobs = append(jobs, job.(*v1.Job))
	}
	return jobs
}

func (jc *JobController) getWorker(jtype v1.JobGroupType) (JobInterface, error) {
	if worker, found := jc.jobWorkers[jtype]; found {
		return worker, nil
	}
	return nil, fmt.Errorf("failed to get job worker (%v): work not registered ", jtype)
}

// Merge normalizes a set of incoming changes from different sources into a map of all Jobs
// and ensures that redundant changes are filtered out, and then pushes zero or more minimal
// updates onto the update channel.  Ensures that updates are delivered in order.
func (jc *JobController) Merge(updates nodetypes.JobUpdate) error {
	opGroup := updates.Op
	glog.V(4).Infof("merge job for group channel:  %v", opGroup)
	if worker, err := jc.getWorker(opGroup); err != nil {
		glog.V(4).Infof("error to deliver jobs to channels:  %v", err)
		return err
	} else {
		glog.V(4).Infof("merge job for group channel:  %v", opGroup)
		worker.SyncJobs(updates)
	}
	return nil
}

// recordJobFirstSeenTime records the first seen time of this job.
func recordJobFirstSeenTime(job *v1.Job) {
	glog.V(4).Infof("Receiving a new job %q for Group: %v", job.Id, job.Spec.Group)
}

// Merge normalizes a set of incoming changes from different sources into a map of all Jobs
// and ensures that redundant changes are filtered out, and then pushes zero or more minimal
// updates onto the update channel.  Ensures that updates are delivered in order.
func (jc *JobController) ReSync(updates nodetypes.JobUpdate) error {
	opGroup := updates.Op
	glog.V(4).Infof("Resync job for group channel:  %v", opGroup)
	worker, err := jc.getWorker(opGroup)
	if err != nil {
		glog.V(4).Infof("error to deliver jobs to channels:  %v", err)
		return err
	}
	return worker.ReSyncJobs(updates)
}

func (jc *JobController) isValidNodeJob(job *v1.Job) bool {
	return jc.nodeID == job.NodeID()
}
