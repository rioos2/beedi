/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	"fmt"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	joblisters "gitlab.com/rioos/beedi/pkg/client/listers/job/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/config"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"

	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type JobController struct {
	aranClient clientset.Interface
	// To allow injection of syncAssembly for testing.
	syncHandler func(updates <-chan nodetypes.JobUpdate)

	config *config.JobConfig

	recorder record.EventRecorder

	jobWorkers map[v1.JobGroupType]JobInterface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewJobController(
	aranClient clientset.Interface,
	recorder record.EventRecorder,
	jobLister joblisters.JobLister,
	nodeName types.NodeName,
	jobWorkers map[v1.JobGroupType]JobInterface,
) *JobController {

	jc := &JobController{
		aranClient: aranClient,
		recorder:   recorder,
		jobWorkers: jobWorkers,
	}
	jc.config = makeJobSourceConfig(aranClient, jc.recorder, nodeName)
	// jc.queue = jc.config.Channel(nodetypes.ApiserverSource)
	return jc
}

func (jc *JobController) Run(done <-chan struct{}) {
	for groupName, worker := range jc.jobWorkers {
		glog.V(4).Infof("starting job worker %v", groupName)
		go worker.Run(done)
		glog.V(4).Infof("started job worker %v", groupName)
	}

	go wait.Until(func() { jc.listen(jc.config.Updates()) }, 0, wait.NeverStop)

}

func (jc *JobController) listen(listenChannel <-chan nodetypes.JobUpdate) {
	for updates := range listenChannel {
		glog.V(4).Infof("storage pool manager listener receives an storage update")
		if err := jc.Merge(updates); err != nil {
			glog.V(4).Infof("error to deliver jobs to channels:  %v", err)
		}
	}
}

// makeAssemblySourceConfig creates a config.JobConfig from the given
// NodeletConfiguration or returns an error.
func makeJobSourceConfig(apiClient clientset.Interface, rec record.EventRecorder, nodeName types.NodeName) *config.JobConfig {
	// source of ApiserverSource configuration
	jcfg := config.NewJobConfig(rec)
	glog.Infof("Watching apiserver")
	config.NewSourceApiserver(apiClient, string(nodeName), jcfg.Channel(nodetypes.ApiserverSource))

	return jcfg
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
		if worker, err := jc.getWorker(opGroup); err != nil {
			return err
		} else {
			worker.SetJob(&updates)
		}
	return nil
}
