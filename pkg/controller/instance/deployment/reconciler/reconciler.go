/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package reconciler implements interfaces that attempt to reconcile the
// desired state of the with the actual state of the world by triggering
// actions.
package reconciler

import (
	// "fmt"
	"time"

	"github.com/golang/glog"
	// "k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/cache"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/statusupdater"
	"gitlab.com/rioos/beedi/pkg/util/goroutinemap/exponentialbackoff"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/record"
	// "gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/operationexecutor"
)

// Reconciler runs a periodic loop to reconcile the desired state of the world with
// the actual state of the world by triggering attach detach operations.
// Note: This is distinct from the Reconciler implemented by the kubelet instance
// manager. This reconciles state for the attach/detach controller. That
// reconciles state for the kubelet instance manager.
type Reconciler interface {
	// Starts running the reconciliation loop which executes periodically, checks
	// if instances that should be attached are attached and instances that should
	// be detached are detached. If not, it will trigger attach/detach
	// operations to rectify.
	Run(stopCh <-chan struct{})
}

// NewReconciler returns a new instance of Reconciler that waits loopPeriod
// between successive executions.
// loopPeriod is the amount of time the reconciler loop waits between
// successive executions.
// maxWaitForUnmountDuration is the max amount of time the reconciler will wait
// for the instance to be safely unmounted, after this it will detach the instance
// anyway (to handle crashed/unavailable nodes). If during this time the instance
// becomes used by a new pod, the detach request will be aborted and the timer
// cleared.
func NewReconciler(
	loopPeriod time.Duration,
	syncDuration time.Duration,
	disableReconciliationSync bool,
	desiredStateOfWorld cache.DesiredStateOfWorld,
	actualStateOfWorld cache.ActualStateOfWorld,
	deployer operationexecutor.OperationExecutor,
	nodeStatusUpdater statusupdater.NodeStatusUpdater,
	recorder record.EventRecorder) Reconciler {
	return &reconciler{
		loopPeriod:                loopPeriod,
		syncDuration:              syncDuration,
		disableReconciliationSync: disableReconciliationSync,
		desiredStateOfWorld:       desiredStateOfWorld,
		actualStateOfWorld:        actualStateOfWorld,
		deployer:                  deployer,
		nodeStatusUpdater:         nodeStatusUpdater,
		timeOfLastSync:            time.Now(),
		recorder:                  recorder,
	}
}

type reconciler struct {
	loopPeriod                time.Duration
	syncDuration              time.Duration
	desiredStateOfWorld       cache.DesiredStateOfWorld
	actualStateOfWorld        cache.ActualStateOfWorld
	deployer                  operationexecutor.OperationExecutor
	nodeStatusUpdater         statusupdater.NodeStatusUpdater
	timeOfLastSync            time.Time
	disableReconciliationSync bool
	recorder                  record.EventRecorder
}

func (rc *reconciler) Run(stopCh <-chan struct{}) {
	wait.Until(rc.reconciliationLoopFunc(), rc.loopPeriod, stopCh)
}

// reconciliationLoopFunc this can be disabled via cli option disableReconciliation.
// It periodically checks whether the attached instances from actual state
// are still attached to the node and update the status if they are not.
func (rc *reconciler) reconciliationLoopFunc() func() {
	return func() {
		glog.V(5).Info("Start reconciling deployment instance still deployed / destroyed.")
		rc.reconcile()

		if rc.disableReconciliationSync {
			glog.V(5).Info("Skipping reconciling attached instances still attached since it is disabled via the command line.")
		} else if rc.syncDuration < time.Second {
			glog.V(5).Info("Skipping reconciling attached instances still attached since it is set to less than one second via the command line.")
		} else if time.Since(rc.timeOfLastSync) > rc.syncDuration {
			glog.V(5).Info("Starting reconciling attached instances still attached")
			rc.sync()
		}
	}
}

func (rc *reconciler) sync() {
	defer rc.updateSyncTime()
	rc.syncStates()
}

func (rc *reconciler) updateSyncTime() {
	rc.timeOfLastSync = time.Now()
}

func (rc *reconciler) syncStates() {
	instancesPerNode := rc.actualStateOfWorld.GetDeployedInstancesPerNode()
	rc.deployer.VerifyInstancesAreDeployed(instancesPerNode, rc.actualStateOfWorld)
}

// isMultiDeployForbidden checks if attaching this instance to multiple nodes is definitely not allowed/possible.
// In its current form, this function can only reliably say for which instances it's definitely forbidden. If it returns
// false, it is not guaranteed that multi-attach is actually supported by the instance type and we must rely on the
// attacher to fail fast in such cases.
// Please see https://github.com/kubernetes/kubernetes/issues/40669 and https://github.com/kubernetes/kubernetes/pull/40148#discussion_r98055047
// func (rc *reconciler) isMultiDeployForbidden(instanceSpec *instance.Spec) bool {
// 	if instanceSpec.Instance != nil {
// 		// Check for instance types which are known to fail slow or cause trouble when trying to multi-attach
// 		if instanceSpec.Instance.AzureDisk != nil ||
// 			instanceSpec.Instance.Cinder != nil {
// 			return true
// 		}
// 	}
//
// 	// Only if this instance is a persistent instance, we have reliable information on wether it's allowed or not to
// 	// multi-attach. We trust in the individual instance implementations to not allow unsupported access modes
// 	if instanceSpec.PersistentInstance != nil {
// 		if len(instanceSpec.PersistentInstance.Spec.AccessModes) == 0 {
// 			// No access mode specified so we don't know for sure. Let the attacher fail if needed
// 			return false
// 		}
//
// 		// check if this instance is allowed to be attached to multiple PODs/nodes, if yes, return false
// 		for _, accessMode := range instanceSpec.PersistentInstance.Spec.AccessModes {
// 			if accessMode == v1.ReadWriteMany || accessMode == v1.ReadOnlyMany {
// 				return false
// 			}
// 		}
// 		return true
// 	}
//
// 	// we don't know if it's supported or not and let the attacher fail later in cases it's not supported
// 	return false
// }

func (rc *reconciler) reconcile() {
	// Destroyes are triggered before attaches so that instances referenced by
	// pods that are rescheduled to a different node are detached first.
	// Ensure instances that should be detached are detached.
	for _, deployedInstance := range rc.actualStateOfWorld.GetDeployedInstances() {
		if !rc.desiredStateOfWorld.InstanceExists(
			deployedInstance.InstanceName, deployedInstance.NodeName) {

			// Don't even try to start an operation if there is already one running
			// This check must be done before we do any other checks, as otherwise the other checks
			// may pass while at the same time the instance leaves the pending state, resulting in
			// double detach attempts
			if rc.deployer.IsOperationPending(deployedInstance.InstanceName, "") {
				glog.V(10).Infof("Operation for instance %q is already running. Can't start destroy for %q", deployedInstance.InstanceName, deployedInstance.NodeName)
				continue
			}

			// Set the detach request time
			elapsedTime, err := rc.actualStateOfWorld.SetDestroyRequestTime(deployedInstance.InstanceName, deployedInstance.NodeName)
			if err != nil {
				glog.Errorf("Cannot trigger detach because it fails to set detach request time with error %v", err)
				continue
			}
			glog.V(10).Infof("%v", elapsedTime)
			// // Check whether timeout has reached the maximum waiting time
			// timeout := elapsedTime > rc.maxWaitForUnmountDuration
			// // Check whether instance is still mounted. Skip detach if it is still mounted unless timeout
			// if deployedInstance.MountedByNode && !timeout {
			// 	glog.V(12).Infof(deployedInstance.GenerateMsgDetailed("Cannot detach instance because it is still mounted", ""))
			// 	continue
			// }

			// Before triggering instance detach, mark instance as detached and update the node status
			// If it fails to update node status, skip detach instance
			err = rc.actualStateOfWorld.RemoveInstanceFromReportAsDeployed(deployedInstance.InstanceName, deployedInstance.NodeName)
			if err != nil {
				glog.V(5).Infof("RemoveInstanceFromReportAsDeployed failed while removing instance %q from node %q with: %v",
					deployedInstance.InstanceName,
					deployedInstance.NodeName,
					err)
			}

			// // Update Node Status to indicate instance is no longer safe to mount.
			// err = rc.nodeStatusUpdater.UpdateNodeStatuses()
			// if err != nil {
			// 	// Skip detaching this instance if unable to update node status
			// 	glog.Errorf(deployedInstance.GenerateErrorDetailed("UpdateNodeStatuses failed while attempting to report instance as attached", err).Error())
			// 	continue
			// }
			timeout := false // based on mounting its working have to find how to use it
			// Trigger detach instance which requires verifing safe to detach step
			// If timeout is true, skip verifySafeToDestroy check
			glog.V(5).Infof(deployedInstance.GenerateMsgDetailed("Starting deployer.DestroyInstance", ""))
			verifySafeToDestroy := !timeout
			err = rc.deployer.DestroyInstance(deployedInstance.DeployedInstance, verifySafeToDestroy, rc.actualStateOfWorld)
			if err == nil {
				// if !timeout {
				glog.Infof(deployedInstance.GenerateMsgDetailed("deployer.DestroyInstance started", ""))
				// } else {
				//	glog.Warningf(deployedInstance.GenerateMsgDetailed("deployer.DestroyInstance started", fmt.Sprintf("This instance is not safe to detach, but maxWaitForUnmountDuration %v expired, force detaching", rc.maxWaitForUnmountDuration)))
				// }
			}
			if err != nil && !exponentialbackoff.IsExponentialBackoff(err) {
				// Ignore exponentialbackoff.IsExponentialBackoff errors, they are expected.
				// Log all other errors.
				glog.Errorf(deployedInstance.GenerateErrorDetailed("deployer.DestroyInstance failed to start", err).Error())
			}
		}
	}

	// Ensure instances that should be attached are attached.
	for _, instanceToDeploy := range rc.desiredStateOfWorld.GetInstancesToDeploy() {
		if rc.actualStateOfWorld.InstanceNodeExists(
			instanceToDeploy.InstanceName, instanceToDeploy.NodeName) {
			// Instance/Node exists, touch it to reset detachRequestedTime
			glog.V(5).Infof(instanceToDeploy.GenerateMsgDetailed("Instance attached--touching", ""))
			rc.actualStateOfWorld.ResetDestroyRequestTime(instanceToDeploy.InstanceName, instanceToDeploy.NodeName)
		} else {
			// Don't even try to start an operation if there is already one running
			if rc.deployer.IsOperationPending(instanceToDeploy.InstanceName, "") {
				glog.V(10).Infof("Operation for instance %q is already running. Can't start attach for %q", instanceToDeploy.InstanceName, instanceToDeploy.NodeName)
				continue
			}

			// if rc.isMultiDeployForbidden(instanceToDeploy.InstanceSpec) {
			// 	nodes := rc.actualStateOfWorld.GetNodesForInstance(instanceToDeploy.InstanceName)
			// 	if len(nodes) > 0 {
			// 		if !instanceToDeploy.MultiDeployErrorReported {
			// 			simpleMsg, detailedMsg := instanceToDeploy.GenerateMsg("Multi-Deploy error", "Instance is already exclusively attached to one node and can't be attached to another")
			// 			for _, assembly := range instanceToDeploy.ScheduledAssemblys {
			// 				rc.recorder.Eventf(assembly, v1.EventTypeWarning, kevents.FailedDeployInstance, simpleMsg)
			// 			}
			// 			instanceToDeploy.MultiDeployErrorReported = true
			// 			glog.Warningf(detailedMsg)
			// 		}
			// 		continue
			// 	}
			// }

			// Instance/Node doesn't exist, spawn a goroutine to attach it
			glog.V(5).Infof(instanceToDeploy.GenerateMsgDetailed("Starting deployer.DeployInstance", ""))

			err := rc.deployer.DeployInstance(instanceToDeploy.InstanceToDeploy, rc.actualStateOfWorld)

			if err == nil {
				glog.Infof(instanceToDeploy.GenerateMsgDetailed("deployer.DeployInstance started", ""))
			}
			if err != nil && !exponentialbackoff.IsExponentialBackoff(err) {
				// Ignore exponentialbackoff.IsExponentialBackoff errors, they are expected.
				// Log all other errors.
				glog.Errorf(instanceToDeploy.GenerateErrorDetailed("deployer.DeployInstance failed to start", err).Error())
			}
		}
	}

	// // Update Node Status
	// err := rc.nodeStatusUpdater.UpdateNodeStatuses()
	// if err != nil {
	// 	glog.Warningf("UpdateNodeStatuses failed with: %v", err)
	// }
}
