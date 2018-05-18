/* Copyright (c) 2018 Rio Advancement Inc. */

package jobs

import (
	"fmt"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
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

	nodeID string

	nodeIP string

	jobWorkers map[v1.JobGroupType]JobInterface
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewJobController(
	aranClient clientset.Interface,
	recorder record.EventRecorder,
	nodeName types.NodeName,
	jobWorkers map[v1.JobGroupType]JobInterface,
	nodeID string,
	nodeIP string,
) *JobController {

	glog.V(4).Infof("initializing  job controller for the node %s/%s ", nodeID, nodeIP)
	jc := &JobController{
		aranClient: aranClient,
		recorder:   recorder,
		jobWorkers: jobWorkers,
		nodeID:     nodeID,
		nodeIP:     nodeIP,
	}
	jc.config = makeJobSourceConfig(aranClient, jc.recorder, nodeID)
	return jc
}

func (jc *JobController) Run(done <-chan struct{}) {
	go wait.Until(func() { jc.listen(jc.config.Updates()) }, 0, wait.NeverStop)

	for groupName, worker := range jc.jobWorkers {
		glog.V(4).Infof("starting job worker %v for the node %s ", groupName, jc.nodeID)
		go worker.Run(done, jc.nodeID, jc.nodeIP)
		glog.V(4).Infof("started job worker %v", groupName)
		// wait 3 seconds between one worker to another
		// time.Sleep(3 * time.Second)
	}

}

func (jc *JobController) listen(listenChannel <-chan nodetypes.JobUpdate) {
	glog.V(4).Infof("nodelet job controller listener ...... ")
	for updates := range listenChannel {
		glog.V(4).Infof("nodelet job controller listener receives an jobs update")
		if err := jc.Merge(updates); err != nil {
			glog.V(4).Infof("error to deliver jobs to channels:  %v", err)
		}
	}
}

// makeAssemblySourceConfig creates a config.JobConfig from the given
// NodeletConfiguration or returns an error.
func makeJobSourceConfig(apiClient clientset.Interface, rec record.EventRecorder, nodeId string) *config.JobConfig {
	// source of ApiserverSource configuration
	jcfg := config.NewJobConfig(rec)
	glog.Infof("Watching apiserver")
	config.NewSourceApiserver(apiClient, nodeId, jcfg.Channel(nodetypes.ApiserverSource))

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
