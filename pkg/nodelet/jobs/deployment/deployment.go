// Copyright (c) 2017 RioCorp Inc.

package deployment

import (
	"fmt"	
)

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a Deployment job's status.
	statusUpdateRetries = 1
)

// DeploymentJob is responsible for actually launch a VM/container
type DeploymentJob struct {

	// job Controllers that need to be synced
	queue chan<- Jobs
	
}

func NewDeploymentJob() *DeploymentJob {
	queue := make(chan Jobs, 50)
	deploymentJob := &AssemblyConfig{
		queue: queue,		
	}
	return deploymentJob
}


// Run begins watching and syncing.
func (dj *DeploymentJob) Watch(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer acc.queue.ShutDown()

	glog.Infof("Starting Deployment Job")

	defer glog.Infof("Shutting down Deployment Job")
	
    //watch channel and if any data received then send to worker

	<-stopCh
}


func (dj *DeploymentJob) SyncDeploy() {
	//worker.Create()
}
