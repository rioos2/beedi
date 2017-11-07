// Copyright (c) 2017 RioCorp Inc.

package workers

import (
	"fmt"	
)


// DeploymentWorker is execute the deploymnt job
type DeploymentWorker struct {
	
	
}

func NewDeploymentWorker() *DeploymentWorker {
	deploymentWorker := &DeploymentWorker{}
	return deploymentWorker
}


//Deploy method is actually create a VM/container  
func (dj *DeploymentWorker) Create() error {

}

//it is convert ASSEMBLY data to particular provider(libvirt, docker, rocket...) data using JOB and ASSEMBLY type
func (dj *DeploymentWorker) convert() {

}

func (dj *DeploymentWorker) setStatus() error {

}