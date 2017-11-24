/* Copyright (c) 2017 RioCorp Inc. */

package config

import (
	"reflect"
	"sync"
	"fmt"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/util/config"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation/field"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
	ConfigHashAnnotationKey      = "rioos.io/config.common"
	ConfigSourceAnnotationKey    = "rioos.io/config.source"
	ConfigFirstSeenAnnotationKey = "rioos.io/config.seen"
)

// JobConfigNotificationMode describes how changes are sent to the update channel.
type JobConfigNotificationMode int

// JobConfig is a configuration mux that merges many sources of job configuration into a single
// consistent structure, and then delivers incremental change notifications to listeners
// in order.
type JobConfig struct {
	jobs *jobStorage
	mux  *config.Mux

	// the channel of denormalized changes passed to listeners
	updates chan nodetypes.JobUpdate
	// contains the list of all configured sources
	sourcesLock sync.Mutex
	sources     sets.String
}

// NewJobConfig creates an object that can merge many configuration sources into a stream
// of normalized updates to a job configuration.
func NewJobConfig(recorder record.EventRecorder) *JobConfig {
	updates := make(chan nodetypes.JobUpdate, 50)
	storage := newJobStorage(updates, recorder)
	jobConfig := &JobConfig{
		jobs:    storage,
		mux:     config.NewMux(storage),
		updates: updates,
		sources: sets.String{},
	}
	return jobConfig
}

// Channel creates or returns a config source channel.  The channel
// only accepts nodetypes.JobUpdates
func (c *JobConfig) Channel(source string) chan<- interface{} {
	c.sourcesLock.Lock()
	defer c.sourcesLock.Unlock()
	c.sources.Insert(source)
	return c.mux.Channel(source)
}

// SeenAllSources returns true if seenSources contains all sources in the
// config, and also this config has received a SET message from each source.
func (c *JobConfig) SeenAllSources(seenSources sets.String) bool {
	if c.jobs == nil {
		return false
	}
	glog.V(6).Infof("Looking for %v, have seen %v", c.sources.List(), seenSources)
	return seenSources.HasAll(c.sources.List()...) && c.jobs.seenSources(c.sources.List()...)
}

// Updates returns a channel of updates to the configuration, properly denormalized.
func (c *JobConfig) Updates() <-chan nodetypes.JobUpdate {
	return c.updates
}

// Sync requests the full configuration be delivered to the update channel.
func (c *JobConfig) Sync() {
	c.jobs.Sync()
}

// jobStorage manages the current job state at any point in time and ensures updates
// to the channel are delivered in order.  Note that this object is an in-memory source of
// "truth" and on creation contains zero entries.  Once all previously read sources are
// available, then this object should be considered authoritative.
type jobStorage struct {
	jobLock sync.RWMutex
	// map of source name to job uid to job reference
	jobs map[string]map[string]*v1.Job

	// ensures that updates are delivered in strict order
	// on the updates channel
	updateLock sync.Mutex
	updates    chan<- nodetypes.JobUpdate

	// contains the set of all sources that have sent at least one SET
	sourcesSeenLock sync.RWMutex
	sourcesSeen     sets.String

	// the EventRecorder to use
	recorder record.EventRecorder
}

// TODO: JobConfigNotificationMode could be handled by a listener to the updates channel
// in the future, especially with multiple listeners.
// TODO: allow initialization of the current state of the store with snapshotted version.
func newJobStorage(updates chan<- nodetypes.JobUpdate, recorder record.EventRecorder) *jobStorage {
	return &jobStorage{
		jobs:        make(map[string]map[string]*v1.Job),
		updates:     updates,
		sourcesSeen: sets.String{},
		recorder:    recorder,
	}
}

// Merge normalizes a set of incoming changes from different sources into a map of all Jobs
// and ensures that redundant changes are filtered out, and then pushes zero or more minimal
// updates onto the update channel.  Ensures that updates are delivered in order.
func (s *jobStorage) Merge(source string, change interface{}) error {
	s.updateLock.Lock()
	defer s.updateLock.Unlock()
		fmt.Printf("\n\n @@@@@@@@@@@@@@@@@@@@ receives job update jobStorage @@@@@@@")
	glog.V(4).Infof("received records from source %s", source)
	seenBefore := s.sourcesSeen.Has(source)
	allGroup := s.merge(source, change)

	firstSet := !seenBefore && s.sourcesSeen.Has(source)
	// deliver update notifications
	// update := change.(nodetypes.JobUpdate)
	// if len(adds.Jobs) > 0 {
	// 	s.updates <- *adds
	// }

	for _, jobupdate := range allGroup {
		if firstSet && len(jobupdate.Jobs) == 0 {
			// Send an empty update when first seeing the source and there are
			// no ADD or UPDATE or DELETE jobs from the source. This signals nodelet that
			// the source is ready.
			s.updates <- *jobupdate
		}
		// Only add now.
		if len(jobupdate.Jobs) > 0 {
			s.updates <- *jobupdate
		}
	}

	return nil
}

func (s *jobStorage) merge(source string, change interface{}) map[v1.JobGroupType]*nodetypes.JobUpdate {
	s.jobLock.Lock()
	defer s.jobLock.Unlock()
	allGroup := make(map[v1.JobGroupType]*nodetypes.JobUpdate, 0)
	assemblyJobs := []*v1.Job{}
	serviceJobs := []*v1.Job{}
	bakupJobs := []*v1.Job{}
	snapJobs := []*v1.Job{}
	unknownJobs := []*v1.Job{}

	jobs := s.jobs[source]
	if jobs == nil {
		jobs = make(map[string]*v1.Job)
	}

	add := func(ref *v1.Job) {
		switch ref.Spec.Group {
		case v1.AssemblyJob:
			assemblyJobs = append(assemblyJobs, ref)
		case v1.ServiceJob:
			serviceJobs = append(serviceJobs, ref)
		case v1.BackupJob:
			bakupJobs = append(bakupJobs, ref)
		case v1.SnapshotJob:
			snapJobs = append(snapJobs, ref)
		default:
			unknownJobs = append(unknownJobs, ref)
		}
	}

	// updateJobFunc is the local function which updates the job cache *oldJobs* with new jobs *newJobs*.
	// After updated, new job will be stored in the job cache *jobs*.
	// Notice that *jobs* and *oldJobs* could be the same cache.
	updateJobsFunc := func(newJobs []*v1.Job, oldJobs, jobs map[string]*v1.Job) {
		filtered := filterInvalidJobs(newJobs, source, s.recorder)
		for _, ref := range filtered {
			if existing, found := oldJobs[ref.Id]; found {
				jobs[ref.Id] = existing
				needUpdate := checkAndUpdateJob(existing, ref)
				if !needUpdate {
					continue
					fmt.Printf("\n** already process on worker skip schedule job (%s) **\n", ref.Id)
				}
				add(ref)
			}
			recordJobFirstSeenTime(ref)
			jobs[ref.Id] = ref
			add(ref)
		}
	}

	update := change.(nodetypes.JobUpdate)
	if update.Op == v1.UnknownJobs {
		updateJobsFunc(update.Jobs, jobs, jobs)
	} else {
		glog.V(4).Infof("jobs already categorised")
	}

	s.jobs[source] = jobs

	if len(unknownJobs) > 0 {
		glog.V(4).Infof("received %d unknown jobs : %#v", len(unknownJobs), unknownJobs)
	}

	allGroup[v1.AssemblyJob] = &nodetypes.JobUpdate{Op: v1.AssemblyJob, Jobs: copyJobs(assemblyJobs), Source: source}
	allGroup[v1.ServiceJob] = &nodetypes.JobUpdate{Op: v1.ServiceJob, Jobs: copyJobs(serviceJobs), Source: source}
	allGroup[v1.BackupJob] = &nodetypes.JobUpdate{Op: v1.BackupJob, Jobs: copyJobs(bakupJobs), Source: source}
	allGroup[v1.SnapshotJob] = &nodetypes.JobUpdate{Op: v1.SnapshotJob, Jobs: copyJobs(snapJobs), Source: source}

	return allGroup
}

func (s *jobStorage) markSourceSet(source string) {
	s.sourcesSeenLock.Lock()
	defer s.sourcesSeenLock.Unlock()
	s.sourcesSeen.Insert(source)
}

func (s *jobStorage) seenSources(sources ...string) bool {
	s.sourcesSeenLock.RLock()
	defer s.sourcesSeenLock.RUnlock()
	return s.sourcesSeen.HasAll(sources...)
}

func filterInvalidJobs(jobs []*v1.Job, source string, recorder record.EventRecorder) (filtered []*v1.Job) {
	names := sets.String{}
	for i, job := range jobs {
		glog.Infof("validating Job[%d] (%s) from %s : %v", i+1, job.Name /* format.Job(job)*/, source)
		var errlist field.ErrorList

		if job.Spec == nil || len(string(job.Spec.TargetRef)) == 0 {
			glog.V(4).Infof("unable to process job without target reference id")
			continue
		}

		if job.Status.Phase != v1.JobPending {
			glog.V(4).Infof("unable to process job phase %s/ %v ", job.Id, job.Status.Phase)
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

// recordJobFirstSeenTime records the first seen time of this job.
func recordJobFirstSeenTime(job *v1.Job) {
	glog.V(4).Infof("Receiving a new job %q for Group: %v", job.Id, job.Spec.Group)
}

// checkAndUpdateJob updates existing, and:
// * if any changes in spec or status
func checkAndUpdateJob(existing, ref *v1.Job) (needUpdate bool) {
	if !(reflect.DeepEqual(existing.Spec, ref.Spec) && reflect.DeepEqual(existing.Status, ref.Status)) { //
		existing.Spec = ref.Spec
		existing.Status = ref.Status
		needUpdate = true
	}
	needUpdate = false
	return
}

// Sync sends a copy of the current state through the update channel.
func (s *jobStorage) Sync() {
	s.updateLock.Lock()
	defer s.updateLock.Unlock()
	s.updates <- nodetypes.JobUpdate{Jobs: s.MergedState().([]*v1.Job), Op: v1.UnknownJobs, Source: nodetypes.AllSource}
}

// Object implements config.Accessor
func (s *jobStorage) MergedState() interface{} {
	s.jobLock.RLock()
	defer s.jobLock.RUnlock()
	jobs := make([]*v1.Job, 0)
	for _, sourceJobs := range s.jobs {
		for _, jobRef := range sourceJobs {
			job, err := api.Scheme.Copy(jobRef)
			if err != nil {
				glog.Errorf("unable to copy job: %v", err)
			}
			jobs = append(jobs, job.(*v1.Job))
		}
	}
	return jobs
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
