/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	rioapi "gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/util/config"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation/field"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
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
func NewJobConfig(mode JobConfigNotificationMode, recorder record.EventRecorder) *JobConfig {
	updates := make(chan nodetypes.JobUpdate, 50)
	storage := newJobStorage(updates, mode, recorder)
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
	jobs map[string]map[types.UID]*v1.Job
	mode JobConfigNotificationMode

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
func newJobStorage(updates chan<- nodetypes.JobUpdate, mode JobConfigNotificationMode, recorder record.EventRecorder) *jobStorage {
	return &jobStorage{
		jobs:        make(map[string]map[types.UID]*v1.Job),
		mode:        mode,
		updates:     updates,
		sourcesSeen: sets.String{},
		recorder:    recorder,
	}
}

// Merge normalizes a set of incoming changes from different sources into a map of all Jobs
// and ensures that redundant changes are filtered out, and then pushes zero or more minimal
// updates onto the update channel.  Ensures that updates are delivered in order.
func (jc *JobController) Merge(source string, change interface{}) error {
	s.updateLock.Lock()
	defer s.updateLock.Unlock()
	seenBefore := s.sourcesSeen.Has(source)
	adds, updates, deletes, removes, reconciles := s.merge(source, change)
	firstSet := !seenBefore && s.sourcesSeen.Has(source)
	// deliver update notifications
	update := change.(nodetypes.JobUpdate)
	if len(updates.Jobs) > 0 {
		s.updates <- *update
	}

	switch jc.mode {
	case JobConfigNotificationIncremental:

		if len(adds.Jobs) > 0 {
			s.updates <- *adds
		}
		if len(updates.Jobs) > 0 {
			s.updates <- *updates
		}
		if len(deletes.Jobs) > 0 {
			s.updates <- *deletes
		}
		if firstSet && len(adds.Jobs) == 0 && len(updates.Jobs) == 0 && len(deletes.Jobs) == 0 {
			// Send an empty update when first seeing the source and there are
			// no ADD or UPDATE or DELETE jobs from the source. This signals nodelet that
			// the source is ready.
			s.updates <- *adds
		}
		// Only add reconcile support here, because nodelet doesn't support Snapshot update now.
		if len(reconciles.Jobs) > 0 {
			s.updates <- *reconciles
		}

	case JobConfigNotificationSnapshotAndUpdates:
		if len(removes.Jobs) > 0 || len(adds.Jobs) > 0 || firstSet {
			s.updates <- JobUpdate{Jobs: s.MergedState().([]*v1.Job), Op: SET, Source: source}
		}
		if len(updates.Jobs) > 0 {
			s.updates <- *updates
		}
		if len(deletes.Jobs) > 0 {
			s.updates <- *deletes
		}

	case JobConfigNotificationSnapshot:
		if len(updates.Jobs) > 0 || len(deletes.Jobs) > 0 || len(adds.Jobs) > 0 || len(removes.Jobs) > 0 || firstSet {
			s.updates <- JobUpdate{Jobs: s.MergedState().([]*v1.Job), Op: SET, Source: source}
		}

	case JobConfigNotificationUnknown:
		fallthrough
	default:
		panic(fmt.Sprintf("unsupported JobConfigNotificationMode: %#v", s.mode))
	}

	return nil
}

func (s *jobStorage) merge(source string, change interface{}) (adds, updates, deletes, removes, reconciles *nodetypes.JobUpdate) {
	s.jobLock.Lock()
	defer s.jobLock.Unlock()

	addJobs := []*v1.Job{}
	updateJobs := []*v1.Job{}

	jobs := s.jobs[source]
	if jobs == nil {
		jobs = make(map[types.UID]*v1.Job)
	}

	// updateJobFunc is the local function which updates the job cache *oldJobs* with new jobs *newJobs*.
	// After updated, new job will be stored in the job cache *jobs*.
	// Notice that *jobs* and *oldJobs* could be the same cache.
	updateJobsFunc := func(newJobs []*v1.Job, oldJobs, jobs map[types.UID]*v1.Job) {
		filtered := filterInvalidJobs(newJobs, source, s.recorder)
		for _, ref := range filtered {
			if existing, found := oldJobs[ref.UID]; found {
				jobs[ref.Id] = existing
				needUpdate := checkAndUpdateJob(existing, ref)
				if needUpdate {
					updateJobs = append(updateJobs, existing)
				}
				continue
			}
			recordJobFirstSeenTime(ref)
			jobs[ref.Id] = ref
			addJobs = append(addJobs, ref)
		}
	}

	update := change.(nodetypes.JobUpdate)

	updateJobsFunc(update.Jobs, jobs, jobs)

	s.jobs[source] = jobs

	adds = &nodetypes.JobUpdate{Op: nodetypes.ADD, Jobs: copyJobs(addJobs), Source: source}
	updates = &nodetypes.JobUpdate{Op: nodetypes.UPDATE, Jobs: copyJobs(updateJobs), Source: source}

	all = append(all, adds...)
	all = append(all, updates...)
	return all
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
		/** RioOS  we dont need conversion **/
		// if errs := validation.ValidateJob(internalJob); len(errs) != 0 {
		// 	errlist = append(errlist, errs...)
		// 	// If validation fails, don't trust it any further -
		// 	// even Name could be bad.
		// } else {
		name := string(job.Id)
		if names.Has(name) {
			// TODO: when validation becomes versioned, this gets a bit
			// more complicated.
			errlist = append(errlist, field.Duplicate(field.NewPath("metadata", "name"), job.Name))
		} else {
			names.Insert(name)
		}

		filtered = append(filtered, job)
	}
	return
}

// recordJobFirstSeenTime records the first seen time of this job.
func recordJobFirstSeenTime(job *v1.Job) {
	glog.V(4).Infof("Receiving a new job %q", format.Job(job))
}

// checkAndUpdateJob updates existing, and:
// * if any changes in spec or status
func checkAndUpdateJob(existing, ref *v1.Job) (needUpdate bool) {
	if !(reflect.DeepEqual(existing.Spec, ref.Spec) && reflect.DeepEqual(existing.Status, ref.Status)) { //
		  existing.Spec = ref.Spec
			existing.Status = ref.Status
			needUpdate = true
	}
	return
}

// Sync sends a copy of the current state through the update channel.
func (s *jobStorage) Sync() {
	s.updateLock.Lock()
	defer s.updateLock.Unlock()
	s.updates <- nodetypes.JobUpdate{Jobs: s.MergedState().([]*v1.Job), Op: SET, Source: nodetypes.AllSource}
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
