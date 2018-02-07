/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/pkg/controller"
	// "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
)

// rolloutRecreate implements the logic for recreating a replica set.
func (dc *AssemblyFactoryController) rolloutRecreate(assembly *v1.Assembly) error {
	// // Don't create a new RS if not already existed, so that we avoid scaling up before scaling down.
	// newRS, oldRSs, err := dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, false)
	// if err != nil {
	// 	return err
	// }
	// allRSs := append(oldRSs, newRS)
	// activeOldRSs := controller.FilterActiveAssemblys(oldRSs)
	//
	// // scale down old replica sets.
	// scaledDown, err := dc.scaleDownOldAssemblysForRecreate(assembly)
	// if err != nil {
	// 	return err
	// }
	// if scaledDown {
	// 	// Update AssemblyFactoryStatus.
	// 	return dc.syncRolloutStatus(allRSs, newRS, d)
	// }
	//
	// // Do not process a deployment when it has old pods running.
	// if oldPodsRunning(newRS, oldRSs, podMap) {
	// 	return dc.syncRolloutStatus(allRSs, newRS, d)
	// }
	//
	// // If we need to create a new RS, create it now.
	// if newRS == nil {
	// 	newRS, oldRSs, err = dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, true)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	allRSs = append(oldRSs, newRS)
	// }

	// scale up new replica set.
	if _, err := dc.scaleDownOldAssemblysForRecreate(assembly); err != nil {
		return err
	}
	assembly.Status.Phase = v1.AssemblyInitializing
	// assembly.Status.Reasons =
	// Sync deployment status.
	return dc.syncRolloutAssemblyStatus(assembly)
}

// scaleDownOldAssemblysForRecreate scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) scaleDownOldAssemblysForRecreate(assembly *v1.Assembly) (bool, error) {
	scaled := false
	err := dc.jobForScaleDownRecreate(assembly)
	if err != nil {
		return false, err
	}
	scaled = true
	return scaled, nil
}

// scaleDownOldAssemblysForRecreate scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) jobForScaleDownRecreate(assembly *v1.Assembly) error {
	newJob := assembly.NewAssemblyJob(jv1.AssemblyJob, jv1.ActionDelete)
	_, err := dc.client.JobV1().Jobs().Create(newJob)
	return err
}

// // oldPodsRunning returns whether there are old pods running or any of the old Assemblys thinks that it runs pods.
// func oldPodsRunning(newRS *v1.Assembly, oldRSs []*v1.Assembly, podMap map[types.UID]*v1.PodList) bool {
// 	if oldPods := util.GetActualReplicaCountForAssemblys(oldRSs); oldPods > 0 {
// 		return true
// 	}
// 	for rsUID, podList := range podMap {
// 		// If the pods belong to the new Assembly, ignore.
// 		if newRS != nil && newRS.UID == rsUID {
// 			continue
// 		}
// 		if len(podList.Items) > 0 {
// 			return true
// 		}
// 	}
// 	return false
// }
//
// // scaleUpNewAssemblyForRecreate scales up new replica set when deployment strategy is "Recreate".
// func (dc *AssemblyFactoryController) scaleUpNewAssemblyForRecreate(newRS *v1.Assembly, deployment *v1.AssemblyFactory) (bool, error) {
// 	scaled, _, err := dc.scaleAssemblyAndRecordEvent(newRS, *(deployment.Spec.Replicas), deployment)
// 	return scaled, err
// }
