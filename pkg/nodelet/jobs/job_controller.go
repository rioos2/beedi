/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
 ""
)

type JobController struct {
  aranClient clientset.Interface
  // To allow injection of syncAssembly for testing.
  syncHandler func(updates <-chan JobUpdate)

  config *config.JobConfig

  recorder record.EventRecorder,

  jobWorkers map[v1.JobGroupType]JobInterface
  // job Controllers that need to be synced
  queue <-chan JobUpdate
}


func NewJobController(
apiClient clientset.Interface,
recorder record.EventRecorder,
nodeName types.NodeName,
jobWorkers map[v1.JobGroupType]JobInterface
) *JobController {


  jc := &JobController{
    aranClient: aranClient,
    recorder:  recorder,
    queue: acfg.Channel(nodetypes.ApiserverSource)
    jobWorkers: jobWorkers,
  }
    jc.config = makeJobSourceConfig(aranClient, jc.recorder, nodeName)

return jc
}

func (jc *JobController) Run(done <-chan struct{}) {
  for groupName, worker := range jobWorkers {
    glog.V(4).Infof("starting job worker %v", groupName)
    go worker.Run(done)
    glog.V(4).Infof("started job worker %v", groupName)
  }

  go wait.Until(func() { jc.listen(jc.config.Updates()) }, 0, wait.NeverStop)

}


func (jc *JobController) listen(listenChannel <-chan JobUpdate) {
	for updates := range listenChannel {
		glog.V(4).Infof("storage pool manager listener receives an storage update")
		jc.Merge("", updates)
	}
}


// makeAssemblySourceConfig creates a config.JobConfig from the given
// NodeletConfiguration or returns an error.
func makeJobSourceConfig(apiClient clientset.Interface, rec record.EventRecorder, nodeName types.NodeName) *jobs.JobConfig {
	// source of ApiserverSource configuration
	acfg := config.NewJobConfig(JobConfigNotificationIncremental, rec)
	glog.Infof("Watching apiserver")
	config.NewSourceApiserver(apiClient, nodeName, acfg.Channel(nodetypes.ApiserverSource))

	return acfg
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
	switch jc.mode {
	case JobConfigNotificationIncremental:
		if len(removes.Jobs) > 0 {
			s.updates <- *removes
		}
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
