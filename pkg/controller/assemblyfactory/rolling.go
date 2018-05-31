/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// rolloutRolling implements the logic for rolling a new replica set.
func (dc *AssemblyFactoryController) rolloutRolling(assembly *v1.Assembly) error {

	glog.Infof("initializing rolling update %s/%s", assembly.Account, assembly.Name)

	newassembly := assembly.MakeNew(assembly.Name, "NodeDownRecreate", "")
	if !assembly.IsConditionTrue(v1.RolloutInProgress) {
		var err error
		if newassembly, err = dc.client.CoreV1().Assemblys().Create(newassembly); err != nil {
			return err
		}
		cond := &v1.AssemblyCondition{
			ConditionType: v1.RollingUpdateInProgress,
			Status:        v1.ConditionTrue,
			Reason:        "ComputeReleaseForRollingUpdate",
			Message:       fmt.Sprintf("%s (%s) alternative new assembly create for this assembly", assembly.Name, assembly.ProvisionerType()),
		}
		if err := dc.updateAssemblyStatus(assembly, cond); err != nil {
			return err
		}
	}

	if err := dc.syncRolloutAssemblyStatus(assembly, newassembly); err != nil {
		return err
	}

	newassembly.Status.Phase = v1.AssemblyPending
	newassembly.Status.Reason = "EvictionMigrate"
	newassembly.Status.Message = "Initialte deploy process"
	if _, err := dc.client.CoreV1().Assemblys().Update(newassembly); err != nil {
		return err
	}

	return
}

// jobForScaleDownRollUpdate scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) jobForScaleDownRollUpdate(assembly *v1.Assembly) error {
	_, err := dc.client.JobV1().Jobs().Create(assembly.NewAssemblyJob(jv1.ActionReleaseCompute))
	return err
}

func (dc *AssemblyFactoryController) IsAssemblyInProgress(assembly *v1.Assembly) bool {
	// have implement
	return assembly.IsConditionTrue(v1.RollingUpdateInProgress)
}

// syncRolloutAssemblyStatus scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) syncRolloutAssemblyStatus(oldassembly *v1.Assembly, newassembly *v1.Assembly) error {
	volumes, err := dc.client.CoreV1().Volumes().ListByAssembly(oldassembly.Id)
	if err != nil {
		return err
	}
	// change owner referes from old assembly to new one
	for _, volume := range volumes.Items {
		owners := make([]metav1.OwnerReference, 0)
		for _, owner := range volume.GetOwnerReferences() {
			if oldassembly.Id == owner.UID {
				owner.UID = newassembly.Id
			}
			owners = append(owners, owner)
		}
		volume.OwnerReferences = owners
		if _, err := dc.client.CoreV1().Volumes().Update(&volume); err != nil {
			return err
		}
	}

	oldassembly.DeletedAt = metav1.Now().Rfc3339Copy().String()
	if _, err := dc.client.CoreV1().Assemblys().Update(oldassembly); err != nil {
		return err
	}

	return nil
}

// TODO: FUTURE_USE
// func (dc *AssemblyFactoryController) reconcileNewAssembly(allRSs []*v1.Assembly, newRS *v1.Assembly, deployment *v1.AssemblyFactory) (bool, error) {
// 	if *(newRS.Spec.Replicas) == *(deployment.Spec.Replicas) {
// 		// Scaling not required.
// 		return false, nil
// 	}
// 	if *(newRS.Spec.Replicas) > *(deployment.Spec.Replicas) {
// 		// Scale down.
// 		scaled, _, err := dc.scaleAssemblyAndRecordEvent(newRS, *(deployment.Spec.Replicas), deployment)
// 		return scaled, err
// 	}
// 	newReplicasCount, err := deploymentutil.NewRSNewReplicas(deployment, allRSs, newRS)
// 	if err != nil {
// 		return false, err
// 	}
// 	scaled, _, err := dc.scaleAssemblyAndRecordEvent(newRS, newReplicasCount, deployment)
// 	return scaled, err
// }
//
// func (dc *AssemblyFactoryController) reconcileOldAssemblys(allRSs []*v1.Assembly, oldRSs []*v1.Assembly, newRS *v1.Assembly, deployment *v1.AssemblyFactory) (bool, error) {
// 	oldPodsCount := deploymentutil.GetReplicaCountForAssemblys(oldRSs)
// 	if oldPodsCount == 0 {
// 		// Can't scale down further
// 		return false, nil
// 	}
//
// 	allPodsCount := deploymentutil.GetReplicaCountForAssemblys(allRSs)
// 	glog.V(4).Infof("New replica set %s/%s has %d available pods.", newRS.Namespace, newRS.Name, newRS.Status.AvailableReplicas)
// 	maxUnavailable := deploymentutil.MaxUnavailable(*deployment)
//
// 	// Check if we can scale down. We can scale down in the following 2 cases:
// 	// * Some old replica sets have unhealthy replicas, we could safely scale down those unhealthy replicas since that won't further
// 	//  increase unavailability.
// 	// * New replica set has scaled up and it's replicas becomes ready, then we can scale down old replica sets in a further step.
// 	//
// 	// maxScaledDown := allPodsCount - minAvailable - newAssemblyPodsUnavailable
// 	// take into account not only maxUnavailable and any surge pods that have been created, but also unavailable pods from
// 	// the newRS, so that the unavailable pods from the newRS would not make us scale down old replica sets in a further
// 	// step(that will increase unavailability).
// 	//
// 	// Concrete example:
// 	//
// 	// * 10 replicas
// 	// * 2 maxUnavailable (absolute number, not percent)
// 	// * 3 maxSurge (absolute number, not percent)
// 	//
// 	// case 1:
// 	// * AssemblyFactory is updated, newRS is created with 3 replicas, oldRS is scaled down to 8, and newRS is scaled up to 5.
// 	// * The new replica set pods crashloop and never become available.
// 	// * allPodsCount is 13. minAvailable is 8. newRSPodsUnavailable is 5.
// 	// * A node fails and causes one of the oldRS pods to become unavailable. However, 13 - 8 - 5 = 0, so the oldRS won't be scaled down.
// 	// * The user notices the crashloop and does kubectl rollout undo to rollback.
// 	// * newRSPodsUnavailable is 1, since we rolled back to the good replica set, so maxScaledDown = 13 - 8 - 1 = 4. 4 of the crashlooping pods will be scaled down.
// 	// * The total number of pods will then be 9 and the newRS can be scaled up to 10.
// 	//
// 	// case 2:
// 	// Same example, but pushing a new pod template instead of rolling back (aka "roll over"):
// 	// * The new replica set created must start with 0 replicas because allPodsCount is already at 13.
// 	// * However, newRSPodsUnavailable would also be 0, so the 2 old replica sets could be scaled down by 5 (13 - 8 - 0), which would then
// 	// allow the new replica set to be scaled up by 5.
// 	minAvailable := *(deployment.Spec.Replicas) - maxUnavailable
// 	newRSUnavailablePodCount := *(newRS.Spec.Replicas) - newRS.Status.AvailableReplicas
// 	maxScaledDown := allPodsCount - minAvailable - newRSUnavailablePodCount
// 	if maxScaledDown <= 0 {
// 		return false, nil
// 	}
//
// 	// Clean up unhealthy replicas first, otherwise unhealthy replicas will block deployment
// 	// and cause timeout. See https://github.com/kubernetes/kubernetes/issues/16737
// 	oldRSs, cleanupCount, err := dc.cleanupUnhealthyReplicas(oldRSs, deployment, maxScaledDown)
// 	if err != nil {
// 		return false, nil
// 	}
// 	glog.V(4).Infof("Cleaned up unhealthy replicas from old RSes by %d", cleanupCount)
//
// 	// Scale down old replica sets, need check maxUnavailable to ensure we can scale down
// 	allRSs = append(oldRSs, newRS)
// 	scaledDownCount, err := dc.scaleDownOldAssemblysForRollingUpdate(allRSs, oldRSs, deployment)
// 	if err != nil {
// 		return false, nil
// 	}
// 	glog.V(4).Infof("Scaled down old RSes of deployment %s by %d", deployment.Name, scaledDownCount)
//
// 	totalScaledDown := cleanupCount + scaledDownCount
// 	return totalScaledDown > 0, nil
// }
//
// // cleanupUnhealthyReplicas will scale down old replica sets with unhealthy replicas, so that all unhealthy replicas will be deleted.
// func (dc *AssemblyFactoryController) cleanupUnhealthyReplicas(oldRSs []*v1.Assembly, deployment *v1.AssemblyFactory, maxCleanupCount int32) ([]*v1.Assembly, int32, error) {
// 	sort.Sort(controller.AssemblysByCreationTimestamp(oldRSs))
// 	// Safely scale down all old replica sets with unhealthy replicas. Replica set will sort the pods in the order
// 	// such that not-ready < ready, unscheduled < scheduled, and pending < running. This ensures that unhealthy replicas will
// 	// been deleted first and won't increase unavailability.
// 	totalScaledDown := int32(0)
// 	for i, targetRS := range oldRSs {
// 		if totalScaledDown >= maxCleanupCount {
// 			break
// 		}
// 		if *(targetRS.Spec.Replicas) == 0 {
// 			// cannot scale down this replica set.
// 			continue
// 		}
// 		glog.V(4).Infof("Found %d available pods in old RS %s/%s", targetRS.Status.AvailableReplicas, targetRS.Namespace, targetRS.Name)
// 		if *(targetRS.Spec.Replicas) == targetRS.Status.AvailableReplicas {
// 			// no unhealthy replicas found, no scaling required.
// 			continue
// 		}
//
// 		scaledDownCount := int32(integer.IntMin(int(maxCleanupCount-totalScaledDown), int(*(targetRS.Spec.Replicas)-targetRS.Status.AvailableReplicas)))
// 		newReplicasCount := *(targetRS.Spec.Replicas) - scaledDownCount
// 		if newReplicasCount > *(targetRS.Spec.Replicas) {
// 			return nil, 0, fmt.Errorf("when cleaning up unhealthy replicas, got invalid request to scale down %s/%s %d -> %d", targetRS.Namespace, targetRS.Name, *(targetRS.Spec.Replicas), newReplicasCount)
// 		}
// 		_, updatedOldRS, err := dc.scaleAssemblyAndRecordEvent(targetRS, newReplicasCount, deployment)
// 		if err != nil {
// 			return nil, totalScaledDown, err
// 		}
// 		totalScaledDown += scaledDownCount
// 		oldRSs[i] = updatedOldRS
// 	}
// 	return oldRSs, totalScaledDown, nil
// }
//
// // scaleDownOldAssemblysForRollingUpdate scales down old replica sets when deployment strategy is "RollingUpdate".
// // Need check maxUnavailable to ensure availability
// func (dc *AssemblyFactoryController) scaleDownOldAssemblysForRollingUpdate(allRSs []*v1.Assembly, oldRSs []*v1.Assembly, deployment *v1.AssemblyFactory) (int32, error) {
// 	maxUnavailable := deploymentutil.MaxUnavailable(*deployment)
//
// 	// Check if we can scale down.
// 	minAvailable := *(deployment.Spec.Replicas) - maxUnavailable
// 	// Find the number of available pods.
// 	availablePodCount := deploymentutil.GetAvailableReplicaCountForAssemblys(allRSs)
// 	if availablePodCount <= minAvailable {
// 		// Cannot scale down.
// 		return 0, nil
// 	}
// 	glog.V(4).Infof("Found %d available pods in deployment %s, scaling down old RSes", availablePodCount, deployment.Name)
//
// 	sort.Sort(controller.AssemblysByCreationTimestamp(oldRSs))
//
// 	totalScaledDown := int32(0)
// 	totalScaleDownCount := availablePodCount - minAvailable
// 	for _, targetRS := range oldRSs {
// 		if totalScaledDown >= totalScaleDownCount {
// 			// No further scaling required.
// 			break
// 		}
// 		if *(targetRS.Spec.Replicas) == 0 {
// 			// cannot scale down this Assembly.
// 			continue
// 		}
// 		// Scale down.
// 		scaleDownCount := int32(integer.IntMin(int(*(targetRS.Spec.Replicas)), int(totalScaleDownCount-totalScaledDown)))
// 		newReplicasCount := *(targetRS.Spec.Replicas) - scaleDownCount
// 		if newReplicasCount > *(targetRS.Spec.Replicas) {
// 			return 0, fmt.Errorf("when scaling down old RS, got invalid request to scale down %s/%s %d -> %d", targetRS.Namespace, targetRS.Name, *(targetRS.Spec.Replicas), newReplicasCount)
// 		}
// 		_, _, err := dc.scaleAssemblyAndRecordEvent(targetRS, newReplicasCount, deployment)
// 		if err != nil {
// 			return totalScaledDown, err
// 		}
//
// 		totalScaledDown += scaleDownCount
// 	}
//
// 	return totalScaledDown, nil
// }
