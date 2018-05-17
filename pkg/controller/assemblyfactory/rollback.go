/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	// "fmt"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	deploymentutil "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// TODO: FUTURE_USE
// rollback the deployment to the specified revision. In any case cleanup the rollback spec.
func (dc *AssemblyFactoryController) rollback(d *v1.AssemblyFactory, rsList []*v1.Assembly, podMap map[types.UID]*v1.PodList) error {
	// newRS, allOldRSs, err := dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, true)
	// if err != nil {
	// 	return err
	// }
	//
	// allRSs := append(allOldRSs, newRS)
	// toRevision := &d.Spec.RollbackTo.Revision
	// // If rollback revision is 0, rollback to the last revision
	// if *toRevision == 0 {
	// 	if *toRevision = deploymentutil.LastRevision(allRSs); *toRevision == 0 {
	// 		// If we still can't find the last revision, gives up rollback
	// 		dc.emitRollbackWarningEvent(d, deploymentutil.RollbackRevisionNotFound, "Unable to find last revision.")
	// 		// Gives up rollback
	// 		return dc.updateAssemblyFactoryAndClearRollbackTo(d)
	// 	}
	// }
	// for _, rs := range allRSs {
	// 	v, err := deploymentutil.Revision(rs)
	// 	if err != nil {
	// 		glog.V(4).Infof("Unable to extract revision from deployment's replica set %q: %v", rs.Name, err)
	// 		continue
	// 	}
	// 	if v == *toRevision {
	// 		glog.V(4).Infof("Found replica set %q with desired revision %d", rs.Name, v)
	// 		// rollback by copying podTemplate.Spec from the replica set
	// 		// revision number will be incremented during the next getAllAssemblysAndSyncRevision call
	// 		// no-op if the the spec matches current deployment's podTemplate.Spec
	// 		performedRollback, err := dc.rollbackToTemplate(d, rs)
	// 		if performedRollback && err == nil {
	// 			dc.emitRollbackNormalEvent(d, fmt.Sprintf("Rolled back deployment %q to revision %d", d.Name, *toRevision))
	// 		}
	// 		return err
	// 	}
	// }
	// dc.emitRollbackWarningEvent(d, deploymentutil.RollbackRevisionNotFound, "Unable to find the revision to rollback to.")
	// // Gives up rollback
	// return dc.updateAssemblyFactoryAndClearRollbackTo(d)
	return nil
}

// rollbackToTemplate compares the templates of the provided deployment and replica set and
// updates the deployment with the replica set template in case they are different. It also
// cleans up the rollback spec so subsequent requeues of the deployment won't end up in here.
func (dc *AssemblyFactoryController) rollbackToTemplate(d *v1.AssemblyFactory, rs *v1.Assembly) (bool, error) {
	// performedRollback := false
	// isEqual, err := deploymentutil.EqualIgnoreHash(&d.Spec.Template, &rs.Spec.Template)
	// if err != nil {
	// 	return false, err
	// }
	// if !isEqual {
	// 	glog.V(4).Infof("Rolling back deployment %q to template spec %+v", d.Name, rs.Spec.Template.Spec)
	// 	deploymentutil.SetFromAssemblyTemplate(d, rs.Spec.Template)
	// 	// set RS (the old RS we'll rolling back to) annotations back to the deployment;
	// 	// otherwise, the deployment's current annotations (should be the same as current new RS) will be copied to the RS after the rollback.
	// 	//
	// 	// For example,
	// 	// A AssemblyFactory has old RS1 with annotation {change-cause:create}, and new RS2 {change-cause:edit}.
	// 	// Note that both annotations are copied from AssemblyFactory, and the AssemblyFactory should be annotated {change-cause:edit} as well.
	// 	// Now, rollback AssemblyFactory to RS1, we should update AssemblyFactory's pod-template and also copy annotation from RS1.
	// 	// AssemblyFactory is now annotated {change-cause:create}, and we have new RS1 {change-cause:create}, old RS2 {change-cause:edit}.
	// 	//
	// 	// If we don't copy the annotations back from RS to deployment on rollback, the AssemblyFactory will stay as {change-cause:edit},
	// 	// and new RS1 becomes {change-cause:edit} (copied from deployment after rollback), old RS2 {change-cause:edit}, which is not correct.
	// 	deploymentutil.SetAssemblyFactoryAnnotationsTo(d, rs)
	// 	performedRollback = true
	// } else {
	// 	glog.V(4).Infof("Rolling back to a revision that contains the same template as current deployment %q, skipping rollback...", d.Name)
	// 	eventMsg := fmt.Sprintf("The rollback revision contains the same template as current deployment %q", d.Name)
	// 	dc.emitRollbackWarningEvent(d, deploymentutil.RollbackTemplateUnchanged, eventMsg)
	// }
	//
	// return performedRollback, dc.updateAssemblyFactoryAndClearRollbackTo(d)
	return false, nil
}

func (dc *AssemblyFactoryController) emitRollbackWarningEvent(d *v1.AssemblyFactory, reason, message string) {
	dc.eventRecorder.Eventf(d, nil, v1.EventTypeWarning, reason, message)
}

func (dc *AssemblyFactoryController) emitRollbackNormalEvent(d *v1.AssemblyFactory, message string) {
	dc.eventRecorder.Eventf(d, nil, v1.EventTypeNormal, deploymentutil.RollbackDone, message)
}

// updateAssemblyFactoryAndClearRollbackTo sets .spec.rollbackTo to nil and update the input deployment
// It is assumed that the caller will have updated the deployment template appropriately (in case
// we want to rollback).
func (dc *AssemblyFactoryController) updateAssemblyFactoryAndClearRollbackTo(d *v1.AssemblyFactory) error {
	glog.V(4).Infof("Cleans up rollbackTo of deployment %q", d.Name)
	// d.Spec.RollbackTo = nil
	_, err := dc.client.Core().AssemblyFactorys().Update(d)
	return err
}
