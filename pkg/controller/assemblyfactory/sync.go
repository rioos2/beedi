/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"fmt"
	// "reflect"
	// "sort"
	// "strconv"
	//
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	clientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	// "gitlab.com/rioos/beedi/pkg/api"
	// "gitlab.com/rioos/beedi/pkg/controller"
	// assemblyutil "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
	// labelsutil "gitlab.com/rioos/beedi/pkg/util/labels"
)

/*
// syncStatusOnly only updates AssemblyFactorys Status and doesn't take any mutating actions.
func (dc *AssemblyFactoryController) syncStatusOnly(d *v1.AssemblyFactory, rsList []*v1.Assembly, podMap map[types.UID]*v1.PodList) error {
	newRS, oldRSs, err := dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, false)
	if err != nil {
		return err
	}

	allRSs := append(oldRSs, newRS)
	return dc.syncAssemblyFactoryStatus(allRSs, newRS, d)
}

// sync is responsible for reconciling deployments on scaling events or when they
// are paused.
func (dc *AssemblyFactoryController) sync(d *v1.AssemblyFactory, rsList []*v1.Assembly, podMap map[types.UID]*v1.PodList) error {
	newRS, oldRSs, err := dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, false)
	if err != nil {
		return err
	}
	if err := dc.scale(d, newRS, oldRSs); err != nil {
		// If we get an error while trying to scale, the deployment will be requeued
		// so we can abort this resync
		return err
	}

	allRSs := append(oldRSs, newRS)
	return dc.syncAssemblyFactoryStatus(allRSs, newRS, d)
}

// // checkPausedConditions checks if the given deployment is paused or not and adds an appropriate condition.
// // These conditions are needed so that we won't accidentally report lack of progress for resumed deployments
// // that were paused for longer than progressDeadlineSeconds.
// func (dc *AssemblyFactoryController) checkPausedConditions(d *v1.AssemblyFactory) error {
// 	if d.Spec.ProgressDeadlineSeconds == nil {
// 		return nil
// 	}
// 	cond := deploymentutil.GetAssemblyFactoryCondition(d.Status, v1.AssemblyFactoryProgressing)
// 	if cond != nil && cond.Reason == deploymentutil.TimedOutReason {
// 		// If we have reported lack of progress, do not overwrite it with a paused condition.
// 		return nil
// 	}
// 	pausedCondExists := cond != nil && cond.Reason == deploymentutil.PausedDeployReason
//
// 	needsUpdate := false
// 	if d.Spec.Paused && !pausedCondExists {
// 		condition := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryProgressing, v1.ConditionUnknown, deploymentutil.PausedDeployReason, "AssemblyFactory is paused")
// 		deploymentutil.SetAssemblyFactoryCondition(&d.Status, *condition)
// 		needsUpdate = true
// 	} else if !d.Spec.Paused && pausedCondExists {
// 		condition := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryProgressing, v1.ConditionUnknown, deploymentutil.ResumedDeployReason, "AssemblyFactory is resumed")
// 		deploymentutil.SetAssemblyFactoryCondition(&d.Status, *condition)
// 		needsUpdate = true
// 	}
//
// 	if !needsUpdate {
// 		return nil
// 	}
//
// 	var err error
// 	d, err = dc.client.Core().AssemblyFactorys(d.Namespace).UpdateStatus(d)
// 	return err
// }

// getAllAssemblysAndSyncRevision returns all the replica sets for the provided deployment (new and all old), with new RS's and deployment's revision updated.
//
// rsList should come from getAssemblysForAssemblyFactory(d).
// podMap should come from getPodMapForAssemblyFactory(d, rsList).
//
// 1. Get all old RSes this deployment targets, and calculate the max revision number among them (maxOldV).
// 2. Get new RS this deployment targets (whose pod template matches deployment's), and update new RS's revision number to (maxOldV + 1),
//    only if its revision number is smaller than (maxOldV + 1). If this step failed, we'll update it in the next deployment sync loop.
// 3. Copy new RS's revision number to deployment (update deployment's revision). If this step failed, we'll update it in the next deployment sync loop.
//
// Note that currently the deployment controller is using caches to avoid querying the server for reads.
// This may lead to stale reads of replica sets, thus incorrect deployment status.
func (dc *AssemblyFactoryController) getAllAssemblysAndSyncRevision(d *v1.AssemblyFactory, rsList []*v1.Assembly, podMap map[types.UID]*v1.PodList, createIfNotExisted bool) (*v1.Assembly, []*v1.Assembly, error) {
	// List the deployment's RSes & Pods and apply pod-template-hash info to deployment's adopted RSes/Pods
	rsList, err := dc.rsAndPodsWithHashKeySynced(d, rsList, podMap)
	if err != nil {
		return nil, nil, fmt.Errorf("error labeling replica sets and pods with pod-template-hash: %v", err)
	}
	_, allOldRSs, err := deploymentutil.FindOldAssemblys(d, rsList)
	if err != nil {
		return nil, nil, err
	}

	// Get new replica set with the updated revision number
	newRS, err := dc.getNewAssembly(d, rsList, allOldRSs, createIfNotExisted)
	if err != nil {
		return nil, nil, err
	}

	return newRS, allOldRSs, nil
}

// rsAndPodsWithHashKeySynced returns the RSes and pods the given deployment
// targets, with pod-template-hash information synced.
//
// rsList should come from getAssemblysForAssemblyFactory(d).
// podMap should come from getPodMapForAssemblyFactory(d, rsList).
func (dc *AssemblyFactoryController) rsAndPodsWithHashKeySynced(d *v1.AssemblyFactory, rsList []*v1.Assembly, podMap map[types.UID]*v1.PodList) ([]*v1.Assembly, error) {
	var syncedRSList []*v1.Assembly
	for _, rs := range rsList {
		// Add pod-template-hash information if it's not in the RS.
		// Otherwise, new RS produced by AssemblyFactory will overlap with pre-existing ones
		// that aren't constrained by the pod-template-hash.
		syncedRS, err := dc.addHashKeyToRSAndPods(rs, podMap[rs.UID], d.Status.CollisionCount)
		if err != nil {
			return nil, err
		}
		syncedRSList = append(syncedRSList, syncedRS)
	}
	return syncedRSList, nil
}

// addHashKeyToRSAndPods adds pod-template-hash information to the given rs, if it's not already there, with the following steps:
// 1. Add hash label to the rs's pod template, and make sure the controller sees this update so that no orphaned pods will be created
// 2. Add hash label to all pods this rs owns, wait until replicaset controller reports rs.Status.FullyLabeledReplicas equal to the desired number of replicas
// 3. Add hash label to the rs's label and selector
func (dc *AssemblyFactoryController) addHashKeyToRSAndPods(rs *v1.Assembly, podList *v1.PodList, collisionCount *int64) (*v1.Assembly, error) {
	// If the rs already has the new hash label in its selector, it's done syncing
	if labelsutil.SelectorHasLabel(rs.Spec.Selector, v1.DefaultAssemblyFactoryUniqueLabelKey) {
		return rs, nil
	}
	hash, err := deploymentutil.GetAssemblyHash(rs, collisionCount)
	if err != nil {
		return nil, err
	}
	// 1. Add hash template label to the rs. This ensures that any newly created pods will have the new label.
	updatedRS, err := deploymentutil.UpdateRSWithRetries(dc.client.Core().Assemblys(rs.Namespace), dc.rsLister, rs.Namespace, rs.Name,
		func(updated *v1.Assembly) error {
			// Precondition: the RS doesn't contain the new hash in its pod template label.
			if updated.Spec.Template.Labels[v1.DefaultAssemblyFactoryUniqueLabelKey] == hash {
				return utilerrors.ErrPreconditionViolated
			}
			updated.Spec.Template.Labels = labelsutil.AddLabel(updated.Spec.Template.Labels, v1.DefaultAssemblyFactoryUniqueLabelKey, hash)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("error updating replica set %s/%s pod template label with template hash: %v", rs.Namespace, rs.Name, err)
	}
	// Make sure rs pod template is updated so that it won't create pods without the new label (orphaned pods).
	if updatedRS.Generation > updatedRS.Status.ObservedGeneration {
		// TODO: Revisit if we really need to wait here as opposed to returning and
		// potentially unblocking this worker (can wait up to 1min before timing out).
		if err = deploymentutil.WaitForAssemblyUpdated(dc.rsLister, updatedRS.Generation, updatedRS.Namespace, updatedRS.Name); err != nil {
			return nil, fmt.Errorf("error waiting for replica set %s/%s to be observed by controller: %v", updatedRS.Namespace, updatedRS.Name, err)
		}
		glog.V(4).Infof("Observed the update of replica set %s/%s's pod template with hash %s.", rs.Namespace, rs.Name, hash)
	}

	// 2. Update all pods managed by the rs to have the new hash label, so they will be correctly adopted.
	if err := deploymentutil.LabelPodsWithHash(podList, dc.client, dc.podLister, rs.Namespace, rs.Name, hash); err != nil {
		return nil, fmt.Errorf("error in adding template hash label %s to pods %+v: %s", hash, podList, err)
	}

	// We need to wait for the replicaset controller to observe the pods being
	// labeled with pod template hash. Because previously we've called
	// WaitForAssemblyUpdated, the replicaset controller should have dropped
	// FullyLabeledReplicas to 0 already, we only need to wait it to increase
	// back to the number of replicas in the spec.
	// TODO: Revisit if we really need to wait here as opposed to returning and
	// potentially unblocking this worker (can wait up to 1min before timing out).
	if err := deploymentutil.WaitForPodsHashPopulated(dc.rsLister, updatedRS.Generation, updatedRS.Namespace, updatedRS.Name); err != nil {
		return nil, fmt.Errorf("Replica set %s/%s: error waiting for replicaset controller to observe pods being labeled with template hash: %v", updatedRS.Namespace, updatedRS.Name, err)
	}

	// 3. Update rs label and selector to include the new hash label
	// Copy the old selector, so that we can scrub out any orphaned pods
	updatedRS, err = deploymentutil.UpdateRSWithRetries(dc.client.Core().Assemblys(rs.Namespace), dc.rsLister, rs.Namespace, rs.Name, func(updated *v1.Assembly) error {
		// Precondition: the RS doesn't contain the new hash in its label and selector.
		if updated.Labels[v1.DefaultAssemblyFactoryUniqueLabelKey] == hash && updated.Spec.Selector.MatchLabels[v1.DefaultAssemblyFactoryUniqueLabelKey] == hash {
			return utilerrors.ErrPreconditionViolated
		}
		updated.Labels = labelsutil.AddLabel(updated.Labels, v1.DefaultAssemblyFactoryUniqueLabelKey, hash)
		updated.Spec.Selector = labelsutil.AddLabelToSelector(updated.Spec.Selector, v1.DefaultAssemblyFactoryUniqueLabelKey, hash)
		return nil
	})
	// If the RS isn't actually updated, that's okay, we'll retry in the
	// next sync loop since its selector isn't updated yet.
	if err != nil {
		return nil, fmt.Errorf("error updating Assembly %s/%s label and selector with template hash: %v", updatedRS.Namespace, updatedRS.Name, err)
	}

	// TODO: look for orphaned pods and label them in the background somewhere else periodically
	return updatedRS, nil
}

// Returns a replica set that matches the intent of the given deployment. Returns nil if the new replica set doesn't exist yet.
// 1. Get existing new RS (the RS that the given deployment targets, whose pod template is the same as deployment's).
// 2. If there's existing new RS, update its revision number if it's smaller than (maxOldRevision + 1), where maxOldRevision is the max revision number among all old RSes.
// 3. If there's no existing new RS and createIfNotExisted is true, create one with appropriate revision number (maxOldRevision + 1) and replicas.
// Note that the pod-template-hash will be added to adopted RSes and pods.
func (dc *AssemblyFactoryController) getNewAssembly(d *v1.AssemblyFactory, rsList, oldRSs []*v1.Assembly, createIfNotExisted bool) (*v1.Assembly, error) {
	existingNewRS, err := deploymentutil.FindNewAssembly(d, rsList)
	if err != nil {
		return nil, err
	}

	// Calculate the max revision number among all old RSes
	maxOldRevision := deploymentutil.MaxRevision(oldRSs)
	// Calculate revision number for this new replica set
	newRevision := strconv.FormatInt(maxOldRevision+1, 10)

	// Latest replica set exists. We need to sync its annotations (includes copying all but
	// annotationsToSkip from the parent deployment, and update revision, desiredReplicas,
	// and maxReplicas) and also update the revision annotation in the deployment with the
	// latest revision.
	if existingNewRS != nil {
		objCopy, err := api.Scheme.Copy(existingNewRS)
		if err != nil {
			return nil, err
		}
		rsCopy := objCopy.(*v1.Assembly)

		// Set existing new replica set's annotation
		annotationsUpdated := deploymentutil.SetNewAssemblyAnnotations(d, rsCopy, newRevision, true)
		minReadySecondsNeedsUpdate := rsCopy.Spec.MinReadySeconds != d.Spec.MinReadySeconds
		if annotationsUpdated || minReadySecondsNeedsUpdate {
			rsCopy.Spec.MinReadySeconds = d.Spec.MinReadySeconds
			return dc.client.Core().Assemblys(rsCopy.ObjectMeta.Namespace).Update(rsCopy)
		}

		// Should use the revision in existingNewRS's annotation, since it set by before
		needsUpdate := deploymentutil.SetAssemblyFactoryRevision(d, rsCopy.Annotations[deploymentutil.RevisionAnnotation])
		// If no other Progressing condition has been recorded and we need to estimate the progress
		// of this deployment then it is likely that old users started caring about progress. In that
		// case we need to take into account the first time we noticed their new replica set.
		cond := deploymentutil.GetAssemblyFactoryCondition(d.Status, v1.AssemblyFactoryProgressing)
		if d.Spec.ProgressDeadlineSeconds != nil && cond == nil {
			msg := fmt.Sprintf("Found new replica set %q", rsCopy.Name)
			condition := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryProgressing, v1.ConditionTrue, deploymentutil.FoundNewRSReason, msg)
			deploymentutil.SetAssemblyFactoryCondition(&d.Status, *condition)
			needsUpdate = true
		}

		if needsUpdate {
			if d, err = dc.client.Core().AssemblyFactorys(d.Namespace).UpdateStatus(d); err != nil {
				return nil, err
			}
		}
		return rsCopy, nil
	}

	if !createIfNotExisted {
		return nil, nil
	}

	// new Assembly does not exist, create one.
	templateCopy, err := api.Scheme.DeepCopy(d.Spec.Template)
	if err != nil {
		return nil, err
	}
	newRSTemplate := templateCopy.(v1.AssemblyTemplateSpec)
	podTemplateSpecHash := fmt.Sprintf("%d", controller.ComputeHash(&newRSTemplate, d.Status.CollisionCount))
	newRSTemplate.Labels = labelsutil.CloneAndAddLabel(d.Spec.Template.Labels, v1.DefaultAssemblyFactoryUniqueLabelKey, podTemplateSpecHash)
	// Add podTemplateHash label to selector.
	newRSSelector := labelsutil.CloneSelectorAndAddLabel(d.Spec.Selector, v1.DefaultAssemblyFactoryUniqueLabelKey, podTemplateSpecHash)

	// Create new Assembly
	newRS := v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			// Make the name deterministic, to ensure idempotence
			Name:            d.Name + "-" + podTemplateSpecHash,
			Namespace:       d.Namespace,
			OwnerReferences: []metav1.OwnerReference{*newControllerRef(d)},
		},
		Spec: v1.AssemblySpec{
			Replicas:        new(int32),
			MinReadySeconds: d.Spec.MinReadySeconds,
			Selector:        newRSSelector,
			Template:        newRSTemplate,
		},
	}
	allRSs := append(oldRSs, &newRS)
	newReplicasCount, err := deploymentutil.NewRSNewReplicas(d, allRSs, &newRS)
	if err != nil {
		return nil, err
	}

	*(newRS.Spec.Replicas) = newReplicasCount
	// Set new replica set's annotation
	deploymentutil.SetNewAssemblyAnnotations(d, &newRS, newRevision, false)
	// Create the new Assembly. If it already exists, then we need to check for possible
	// hash collisions. If there is any other error, we need to report it in the status of
	// the AssemblyFactory.
	alreadyExists := false
	createdRS, err := dc.client.Core().Assemblys(d.Namespace).Create(&newRS)
	switch {
	// We may end up hitting this due to a slow cache or a fast resync of the AssemblyFactory.
	// Fetch a copy of the Assembly. If its AssemblyTemplateSpec is semantically deep equal
	// with the AssemblyTemplateSpec of the AssemblyFactory, then that is our new Assembly. Otherwise,
	// this is a hash collision and we need to increment the collisionCount field in the
	// status of the AssemblyFactory and try the creation again.
	case errors.IsAlreadyExists(err):
		alreadyExists = true
		rs, rsErr := dc.rsLister.Assemblys(newRS.Namespace).Get(newRS.Name)
		if rsErr != nil {
			return nil, rsErr
		}
		isEqual, equalErr := deploymentutil.EqualIgnoreHash(&d.Spec.Template, &rs.Spec.Template)
		if equalErr != nil {
			return nil, equalErr
		}
		// Matching Assembly is not equal - increment the collisionCount in the AssemblyFactoryStatus
		// and requeue the AssemblyFactory.
		if !isEqual {
			if d.Status.CollisionCount == nil {
				d.Status.CollisionCount = new(int64)
			}
			preCollisionCount := *d.Status.CollisionCount
			*d.Status.CollisionCount++
			// Update the collisionCount for the AssemblyFactory and let it requeue by returning the original
			// error.
			_, dErr := dc.client.Core().AssemblyFactorys(d.Namespace).UpdateStatus(d)
			if dErr == nil {
				glog.V(2).Infof("Found a hash collision for deployment %q - bumping collisionCount (%d->%d) to resolve it", d.Name, preCollisionCount, *d.Status.CollisionCount)
			}
			return nil, err
		}
		// Pass through the matching Assembly as the new Assembly.
		createdRS = rs
		err = nil
	case err != nil:
		msg := fmt.Sprintf("Failed to create new replica set %q: %v", newRS.Name, err)
		if d.Spec.ProgressDeadlineSeconds != nil {
			cond := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryProgressing, v1.ConditionFalse, deploymentutil.FailedRSCreateReason, msg)
			deploymentutil.SetAssemblyFactoryCondition(&d.Status, *cond)
			// We don't really care about this error at this point, since we have a bigger issue to report.
			// TODO: Identify which errors are permanent and switch AssemblyFactoryIsFailed to take into account
			// these reasons as well. Related issue: https://github.com/kubernetes/kubernetes/issues/18568
			_, _ = dc.client.Core().AssemblyFactorys(d.Namespace).UpdateStatus(d)
		}
		dc.eventRecorder.Eventf(d, v1.EventTypeWarning, deploymentutil.FailedRSCreateReason, msg)
		return nil, err
	}
	if !alreadyExists && newReplicasCount > 0 {
		dc.eventRecorder.Eventf(d, v1.EventTypeNormal, "ScalingAssembly", "Scaled up replica set %s to %d", createdRS.Name, newReplicasCount)
	}

	needsUpdate := deploymentutil.SetAssemblyFactoryRevision(d, newRevision)
	if !alreadyExists && d.Spec.ProgressDeadlineSeconds != nil {
		msg := fmt.Sprintf("Created new replica set %q", createdRS.Name)
		condition := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryProgressing, v1.ConditionTrue, deploymentutil.NewAssemblyReason, msg)
		deploymentutil.SetAssemblyFactoryCondition(&d.Status, *condition)
		needsUpdate = true
	}
	if needsUpdate {
		_, err = dc.client.Core().AssemblyFactorys(d.Namespace).UpdateStatus(d)
	}
	return createdRS, err
}

// scale scales proportionally in order to mitigate risk. Otherwise, scaling up can increase the size
// of the new replica set and scaling down can decrease the sizes of the old ones, both of which would
// have the effect of hastening the rollout progress, which could produce a higher proportion of unavailable
// replicas in the event of a problem with the rolled out template. Should run only on scaling events or
// when a deployment is paused and not during the normal rollout process.
func (dc *AssemblyFactoryController) scale(deployment *v1.AssemblyFactory, newRS *v1.Assembly, oldRSs []*v1.Assembly) error {
	// If there is only one active replica set then we should scale that up to the full count of the
	// deployment. If there is no active replica set, then we should scale up the newest replica set.
	if activeOrLatest := deploymentutil.FindActiveOrLatest(newRS, oldRSs); activeOrLatest != nil {
		if *(activeOrLatest.Spec.Replicas) == *(deployment.Spec.Replicas) {
			return nil
		}
		_, _, err := dc.scaleAssemblyAndRecordEvent(activeOrLatest, *(deployment.Spec.Replicas), deployment)
		return err
	}

	// If the new replica set is saturated, old replica sets should be fully scaled down.
	// This case handles replica set adoption during a saturated new replica set.
	if deploymentutil.IsSaturated(deployment, newRS) {
		for _, old := range controller.FilterActiveAssemblys(oldRSs) {
			if _, _, err := dc.scaleAssemblyAndRecordEvent(old, 0, deployment); err != nil {
				return err
			}
		}
		return nil
	}

	// There are old replica sets with pods and the new replica set is not saturated.
	// We need to proportionally scale all replica sets (new and old) in case of a
	// rolling deployment.
	if deploymentutil.IsRollingUpdate(deployment) {
		allRSs := controller.FilterActiveAssemblys(append(oldRSs, newRS))
		allRSsReplicas := deploymentutil.GetReplicaCountForAssemblys(allRSs)

		allowedSize := int32(0)
		if *(deployment.Spec.Replicas) > 0 {
			allowedSize = *(deployment.Spec.Replicas) + deploymentutil.MaxSurge(*deployment)
		}

		// Number of additional replicas that can be either added or removed from the total
		// replicas count. These replicas should be distributed proportionally to the active
		// replica sets.
		deploymentReplicasToAdd := allowedSize - allRSsReplicas

		// The additional replicas should be distributed proportionally amongst the active
		// replica sets from the larger to the smaller in size replica set. Scaling direction
		// drives what happens in case we are trying to scale replica sets of the same size.
		// In such a case when scaling up, we should scale up newer replica sets first, and
		// when scaling down, we should scale down older replica sets first.
		var scalingOperation string
		switch {
		case deploymentReplicasToAdd > 0:
			sort.Sort(controller.AssemblysBySizeNewer(allRSs))
			scalingOperation = "up"

		case deploymentReplicasToAdd < 0:
			sort.Sort(controller.AssemblysBySizeOlder(allRSs))
			scalingOperation = "down"
		}

		// Iterate over all active replica sets and estimate proportions for each of them.
		// The absolute value of deploymentReplicasAdded should never exceed the absolute
		// value of deploymentReplicasToAdd.
		deploymentReplicasAdded := int32(0)
		nameToSize := make(map[string]int32)
		for i := range allRSs {
			rs := allRSs[i]

			// Estimate proportions if we have replicas to add, otherwise simply populate
			// nameToSize with the current sizes for each replica set.
			if deploymentReplicasToAdd != 0 {
				proportion := deploymentutil.GetProportion(rs, *deployment, deploymentReplicasToAdd, deploymentReplicasAdded)

				nameToSize[rs.Name] = *(rs.Spec.Replicas) + proportion
				deploymentReplicasAdded += proportion
			} else {
				nameToSize[rs.Name] = *(rs.Spec.Replicas)
			}
		}

		// Update all replica sets
		for i := range allRSs {
			rs := allRSs[i]

			// Add/remove any leftovers to the largest replica set.
			if i == 0 && deploymentReplicasToAdd != 0 {
				leftover := deploymentReplicasToAdd - deploymentReplicasAdded
				nameToSize[rs.Name] = nameToSize[rs.Name] + leftover
				if nameToSize[rs.Name] < 0 {
					nameToSize[rs.Name] = 0
				}
			}

			// TODO: Use transactions when we have them.
			if _, _, err := dc.scaleAssembly(rs, nameToSize[rs.Name], deployment, scalingOperation); err != nil {
				// Return as soon as we fail, the deployment is requeued
				return err
			}
		}
	}
	return nil
}

func (dc *AssemblyFactoryController) scaleAssemblyAndRecordEvent(rs *v1.Assembly, newScale int32, deployment *v1.AssemblyFactory) (bool, *v1.Assembly, error) {
	// No need to scale
	if *(rs.Spec.Replicas) == newScale {
		return false, rs, nil
	}
	var scalingOperation string
	if *(rs.Spec.Replicas) < newScale {
		scalingOperation = "up"
	} else {
		scalingOperation = "down"
	}
	scaled, newRS, err := dc.scaleAssembly(rs, newScale, deployment, scalingOperation)
	return scaled, newRS, err
}

func (dc *AssemblyFactoryController) scaleAssembly(rs *v1.Assembly, newScale int32, deployment *v1.AssemblyFactory, scalingOperation string) (bool, *v1.Assembly, error) {
	objCopy, err := api.Scheme.Copy(rs)
	if err != nil {
		return false, nil, err
	}
	rsCopy := objCopy.(*v1.Assembly)

	sizeNeedsUpdate := *(rsCopy.Spec.Replicas) != newScale
	// TODO: Do not mutate the replica set here, instead simply compare the annotation and if they mismatch
	// call SetReplicasAnnotations inside the following if clause. Then we can also move the deep-copy from
	// above inside the if too.
	annotationsNeedUpdate := deploymentutil.SetReplicasAnnotations(rsCopy, *(deployment.Spec.Replicas), *(deployment.Spec.Replicas)+deploymentutil.MaxSurge(*deployment))

	scaled := false
	if sizeNeedsUpdate || annotationsNeedUpdate {
		*(rsCopy.Spec.Replicas) = newScale
		rs, err = dc.client.Core().Assemblys(rsCopy.Namespace).Update(rsCopy)
		if err == nil && sizeNeedsUpdate {
			scaled = true
			dc.eventRecorder.Eventf(deployment, v1.EventTypeNormal, "ScalingAssembly", "Scaled %s replica set %s to %d", scalingOperation, rs.Name, newScale)
		}
	}
	return scaled, rs, err
}

// cleanupAssemblyFactory is responsible for cleaning up a deployment ie. retains all but the latest N old replica sets
// where N=d.Spec.RevisionHistoryLimit. Old replica sets are older versions of the podtemplate of a deployment kept
// around by default 1) for historical reasons and 2) for the ability to rollback a deployment.
func (dc *AssemblyFactoryController) cleanupAssemblyFactory(oldRSs []*v1.Assembly, deployment *v1.AssemblyFactory) error {
	if deployment.Spec.RevisionHistoryLimit == nil {
		return nil
	}

	// Avoid deleting replica set with deletion timestamp set
	aliveFilter := func(rs *v1.Assembly) bool {
		return rs != nil && rs.ObjectMeta.DeletionTimestamp == nil
	}
	cleanableRSes := controller.FilterAssemblys(oldRSs, aliveFilter)

	diff := int32(len(cleanableRSes)) - *deployment.Spec.RevisionHistoryLimit
	if diff <= 0 {
		return nil
	}

	sort.Sort(controller.AssemblysByCreationTimestamp(cleanableRSes))
	glog.V(4).Infof("Looking to cleanup old replica sets for deployment %q", deployment.Name)

	var errList []error
	for i := int32(0); i < diff; i++ {
		rs := cleanableRSes[i]
		// Avoid delete replica set with non-zero replica counts
		if rs.Status.Replicas != 0 || *(rs.Spec.Replicas) != 0 || rs.Generation > rs.Status.ObservedGeneration || rs.DeletionTimestamp != nil {
			continue
		}
		glog.V(4).Infof("Trying to cleanup replica set %q for deployment %q", rs.Name, deployment.Name)
		if err := dc.client.Core().Assemblys(rs.Namespace).Delete(rs.Name, nil); err != nil && !errors.IsNotFound(err) {
			glog.V(2).Infof("Failed deleting old replica set %v for deployment %v: %v", rs.Name, deployment.Name, err)
			errList = append(errList, err)
		}
	}

	return utilerrors.NewAggregate(errList)
}

// syncAssemblyFactoryStatus checks if the status is up-to-date and sync it if necessary
func (dc *AssemblyFactoryController) syncAssemblyFactoryStatus(allRSs []*v1.Assembly, newRS *v1.Assembly, d *v1.AssemblyFactory) error {
	newStatus := calculateStatus(allRSs, newRS, d)

	if reflect.DeepEqual(d.Status, newStatus) {
		return nil
	}

	newAssemblyFactory := d
	newAssemblyFactory.Status = newStatus
	_, err := dc.client.Core().AssemblyFactorys(newAssemblyFactory.Namespace).UpdateStatus(newAssemblyFactory)
	return err
}
*/

// updateAssemblyFactoryStatus attempts to update the Status.Replicas of the given AssemblyFactory, with a single GET/PUT retry.
func updateAssemblyFactoryStatus(c clientv1.AssemblyFactoryInterface, rs *v1.AssemblyFactory, newStatus v1.AssemblyFactoryStatus) (*v1.AssemblyFactory, error) {
	// This is the steady state. It happens when the AssemblyFactory doesn't have any expectations, since
	// we do a periodic relist every 30s. If the generations differ but the replicas are
	// the same, a caller might've resized to the same replica count.
	// if rs.Status.Replicas == newStatus.Replicas &&
	// 	rs.Status.FullyLabeledReplicas == newStatus.FullyLabeledReplicas &&
	// 	rs.Status.ReadyReplicas == newStatus.ReadyReplicas &&
	// 	rs.Status.AvailableReplicas == newStatus.AvailableReplicas &&
	// 	rs.Generation == rs.Status.ObservedGeneration &&
	// 	reflect.DeepEqual(rs.Status.Conditions, newStatus.Conditions) {
	// 	return rs, nil
	// }

	// Save the generation number we acted on, otherwise we might wrongfully indicate
	// that we've seen a spec update when we retry.
	// TODO: This can clobber an update if we allow multiple agents to write to the
	// same status.
	// newStatus.ObservedGeneration = rs.Generation

	var getErr, updateErr error
	var updatedRS *v1.AssemblyFactory
	for i, rs := 0, rs; ; i++ {
		glog.V(4).Infof(fmt.Sprintf("Updating status for %v: %s/%s, ", rs.Kind, rs.Namespace, rs.Name) +
			fmt.Sprintf("replicas %d->%d (need %d), ", rs.Replicas /* newStatus.Replicas,*/, rs.Replicas))
		// fmt.Sprintf("fullyLabeledReplicas %d->%d, ", rs.Status.FullyLabeledReplicas, newStatus.FullyLabeledReplicas) +
		// fmt.Sprintf("readyReplicas %d->%d, ", rs.Status.ReadyReplicas, newStatus.ReadyReplicas) +
		// fmt.Sprintf("availableReplicas %d->%d, ", rs.Status.AvailableReplicas, newStatus.AvailableReplicas) +
		// fmt.Sprintf("sequence No: %v->%v", rs.Status.ObservedGeneration, newStatus.ObservedGeneration))

		rs.Status = &newStatus
		updatedRS, updateErr = c.UpdateStatus(rs)
		if updateErr == nil {
			return updatedRS, nil
		}
		// Stop retrying if we exceed statusUpdateRetries - the replicaSet will be requeued with a rate limit.
		if i >= statusUpdateRetries {
			break
		}
		// Update the AssemblyFactory with the latest resource version for the next poll
		if rs, getErr = c.Get(rs.Name, metav1.GetOptions{}); getErr != nil {
			// If the GET fails we can't trust status.Replicas anymore. This error
			// is bound to be more interesting than the update failure.
			return nil, getErr
		}
	}

	return nil, updateErr
}

// TODO: have to open after add replicas fields at AssemblyFactory
func calculateStatusFactory(rs *v1.AssemblyFactory, filteredAssemblys []*v1.Assembly, manageReplicasErr error) v1.AssemblyFactoryStatus {
	newStatus := rs.Status
	// // Count the number of assemblys that have labels matching the labels of the assembly
	// // template of the replica set, the matching assemblys may have more
	// // labels than are in the template. Because the label of assemblyTemplateSpec is
	// // a superset of the selector of the replica set, so the possible
	// // matching assemblys must be part of the filteredAssemblys.
	// fullyLabeledReplicasCount := 0
	// readyReplicasCount := 0
	// availableReplicasCount := 0
	// templateLabel := labels.Set(rs.Spec.Template.Labels).AsSelectorPreValidated()
	// for _, assembly := range filteredAssemblys {
	// 	if templateLabel.Matches(labels.Set(assembly.Labels)) {
	// 		fullyLabeledReplicasCount++
	// 	}
	// 	if assemblyutil.IsAssemblyReady(assembly) {
	// 		readyReplicasCount++
	// 		if assemblyutil.IsAssemblyAvailable(assembly, rs.Spec.MinReadySeconds, metav1.Now()) {
	// 			availableReplicasCount++
	// 		}
	// 	}
	// }
	//
	// failureCond := GetCondition(rs.Status, corev1.AssemblyFactoryReplicaFailure)
	// if manageReplicasErr != nil && failureCond == nil {
	// 	var reason string
	// 	if diff := len(filteredAssemblys) - int(*(rs.Spec.Replicas)); diff < 0 {
	// 		reason = "FailedCreate"
	// 	} else if diff > 0 {
	// 		reason = "FailedDelete"
	// 	}
	// 	cond := NewAssemblyFactoryCondition(corev1.AssemblyFactoryReplicaFailure, v1.ConditionTrue, reason, manageReplicasErr.Error())
	// 	SetCondition(&newStatus, cond)
	// } else if manageReplicasErr == nil && failureCond != nil {
	// 	RemoveCondition(&newStatus, corev1.AssemblyFactoryReplicaFailure)
	// }
	//
	// newStatus.Replicas = int32(len(filteredAssemblys))
	// newStatus.FullyLabeledReplicas = int32(fullyLabeledReplicasCount)
	// newStatus.ReadyReplicas = int32(readyReplicasCount)
	// newStatus.AvailableReplicas = int32(availableReplicasCount)
	return *newStatus
}

// calculateStatus calculates the latest status for the provided deployment by looking into the provided replica sets.
func calculateStatus(allRSs []*v1.Assembly, newRS *v1.Assembly, deployment *v1.AssemblyFactory) v1.AssemblyFactoryStatus {
	// availableReplicas := deploymentutil.GetAvailableReplicaCountForAssemblys(allRSs)
	// totalReplicas := deploymentutil.GetReplicaCountForAssemblys(allRSs)
	// unavailableReplicas := totalReplicas - availableReplicas
	// // If unavailableReplicas is negative, then that means the AssemblyFactory has more available replicas running than
	// // desired, e.g. whenever it scales down. In such a case we should simply default unavailableReplicas to zero.
	// if unavailableReplicas < 0 {
	// 	unavailableReplicas = 0
	// }

	status := v1.AssemblyFactoryStatus{
		// TODO: Ensure that if we start retrying status updates, we won't pick up a new Generation value.
		// ObservedGeneration:  deployment.Generation,
		// Replicas:            deploymentutil.GetActualReplicaCountForAssemblys(allRSs),
		// UpdatedReplicas:     deploymentutil.GetActualReplicaCountForAssemblys([]*v1.Assembly{newRS}),
		// ReadyReplicas:       deploymentutil.GetReadyReplicaCountForAssemblys(allRSs),
		// AvailableReplicas:   availableReplicas,
		// UnavailableReplicas: unavailableReplicas,
		// CollisionCount:      deployment.Status.CollisionCount,
	}
	//
	// // Copy conditions one by one so we won't mutate the original object.
	// conditions := deployment.Status.Conditions
	// for i := range conditions {
	// 	status.Conditions = append(status.Conditions, conditions[i])
	// }
	//
	// if availableReplicas >= *(deployment.Spec.Replicas)-deploymentutil.MaxUnavailable(*deployment) {
	// 	minAvailability := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryAvailable, v1.ConditionTrue, deploymentutil.MinimumReplicasAvailable, "AssemblyFactory has minimum availability.")
	// 	deploymentutil.SetAssemblyFactoryCondition(&status, *minAvailability)
	// } else {
	// 	noMinAvailability := deploymentutil.NewAssemblyFactoryCondition(v1.AssemblyFactoryAvailable, v1.ConditionFalse, deploymentutil.MinimumReplicasUnavailable, "AssemblyFactory does not have minimum availability.")
	// 	deploymentutil.SetAssemblyFactoryCondition(&status, *noMinAvailability)
	// }

	return status
}

/*
// isScalingEvent checks whether the provided deployment has been updated with a scaling event
// by looking at the desired-replicas annotation in the active replica sets of the deployment.
//
// rsList should come from getAssemblysForAssemblyFactory(d).
// podMap should come from getPodMapForAssemblyFactory(d, rsList).
func (dc *AssemblyFactoryController) isScalingEvent(d *v1.AssemblyFactory, rsList []*v1.Assembly, podMap map[types.UID]*v1.PodList) (bool, error) {
	newRS, oldRSs, err := dc.getAllAssemblysAndSyncRevision(d, rsList, podMap, false)
	if err != nil {
		return false, err
	}
	allRSs := append(oldRSs, newRS)
	for _, rs := range controller.FilterActiveAssemblys(allRSs) {
		desired, ok := deploymentutil.GetDesiredReplicasAnnotation(rs)
		if !ok {
			continue
		}
		if desired != (d.Replicas) {
			return true, nil
		}
	}
	return false, nil
}
*/

// newControllerRef returns a ControllerRef pointing to the deployment.
func newControllerRef(d *v1.AssemblyFactory) *metav1.OwnerReference {
	blockOwnerDeletion := true
	isController := true
	return &metav1.OwnerReference{
		APIVersion:         controllerKind.GroupVersion().String(),
		Kind:               controllerKind.Kind,
		Name:               d.Name,
		UID:                d.UID,
		BlockOwnerDeletion: &blockOwnerDeletion,
		Controller:         &isController,
	}
}
