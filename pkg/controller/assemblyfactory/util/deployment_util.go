/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package util

import (
	"fmt"
	// "sort"
	// "strconv"
	// "strings"
	// "time"

	// "github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/pkg/client/clientset"
	// corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	// "gitlab.com/rioos/beedi/pkg/controller"
	// labelsutil "gitlab.com/rioos/beedi/pkg/util/labels"
	// apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/meta"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	// intstrutil "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/intstr"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	// "gitlab.com/rioos/beedi/rio.io/client-go/util/integer"
)

const (
	// RevisionAnnotation is the revision annotation of a deployment's replica sets which records its rollout sequence
	RevisionAnnotation = "deployment.rioos.sh/revision"
	// RevisionHistoryAnnotation maintains the history of all old revisions that a replica set has served for a deployment.
	RevisionHistoryAnnotation = "deployment.rioos.sh/revision-history"
	// DesiredReplicasAnnotation is the desired replicas for a deployment recorded as an annotation
	// in its replica sets. Helps in separating scaling events from the rollout process and for
	// determining if the new replica set for a deployment is really saturated.
	DesiredReplicasAnnotation = "deployment.rioos.sh/desired-replicas"
	// MaxReplicasAnnotation is the maximum replicas a deployment can have at a given point, which
	// is deployment.spec.replicas + maxSurge. Used by the underlying replica sets to estimate their
	// proportions in case the deployment has surge replicas.
	MaxReplicasAnnotation = "deployment.rioos.sh/max-replicas"

	// RollbackRevisionNotFound is not found rollback event reason
	RollbackRevisionNotFound = "AssemblyFactoryRollbackRevisionNotFound"
	// RollbackTemplateUnchanged is the template unchanged rollback event reason
	RollbackTemplateUnchanged = "AssemblyFactoryRollbackTemplateUnchanged"
	// RollbackDone is the done rollback event reason
	RollbackDone = "AssemblyFactoryRollback"
	// Reasons for deployment conditions
	//
	// Progressing:
	//
	// AssemblyUpdatedReason is added in a deployment when one of its replica sets is updated as part
	// of the rollout process.
	AssemblyUpdatedReason = "AssemblyUpdated"
	// FailedRSCreateReason is added in a deployment when it cannot create a new replica set.
	FailedRSCreateReason = "AssemblyCreateError"
	// NewAssemblyReason is added in a deployment when it creates a new replica set.
	NewAssemblyReason = "NewAssemblyCreated"
	// FoundNewRSReason is added in a deployment when it adopts an existing replica set.
	FoundNewRSReason = "FoundNewAssembly"
	// NewRSAvailableReason is added in a deployment when its newest replica set is made available
	// ie. the number of new pods that have passed readiness checks and run for at least minReadySeconds
	// is at least the minimum available pods that need to run for the deployment.
	NewRSAvailableReason = "NewAssemblyAvailable"
	// TimedOutReason is added in a deployment when its newest replica set fails to show any progress
	// within the given deadline (progressDeadlineSeconds).
	TimedOutReason = "ProgressDeadlineExceeded"
	// PausedDeployReason is added in a deployment when it is paused. Lack of progress shouldn't be
	// estimated once a deployment is paused.
	PausedDeployReason = "AssemblyFactoryPaused"
	// ResumedDeployReason is added in a deployment when it is resumed. Useful for not failing accidentally
	// deployments that paused amidst a rollout and are bounded by a deadline.
	ResumedDeployReason = "AssemblyFactoryResumed"
	//
	// Available:
	//
	// MinimumReplicasAvailable is added in a deployment when it has its minimum replicas required available.
	MinimumReplicasAvailable = "MinimumReplicasAvailable"
	// MinimumReplicasUnavailable is added in a deployment when it doesn't have the minimum required replicas
	// available.
	MinimumReplicasUnavailable = "MinimumReplicasUnavailable"
)

// NewAssemblyFactoryCondition creates a new deployment condition.
func NewAssemblyFactoryCondition(condType v1.AssemblyFactoryConditionType, status v1.ConditionStatus, reason, message string) *v1.AssemblyFactoryCondition {
	return &v1.AssemblyFactoryCondition{
		Type:               condType,
		Status:             status,
		LastProbeTime:      metav1.Now().String(),
		LastTransitionTime: metav1.Now().String(),
		Reason:             reason,
		Message:            message,
	}
}

// GetAssemblyFactoryCondition returns the condition with the provided type.
func GetAssemblyFactoryCondition(status v1.AssemblyFactoryStatus, condType v1.AssemblyFactoryConditionType) *v1.AssemblyFactoryCondition {
	for i := range status.Conditions {
		c := status.Conditions[i]
		if c.Type == condType {
			return &c
		}
	}
	return nil
}

// TODO: remove the duplicate
// GetAssemblyFactoryConditionInternal returns the condition with the provided type.
func GetAssemblyFactoryConditionInternal(status v1.AssemblyFactoryStatus, condType v1.AssemblyFactoryConditionType) *v1.AssemblyFactoryCondition {
	for i := range status.Conditions {
		c := status.Conditions[i]
		if c.Type == condType {
			return &c
		}
	}
	return nil
}

// SetAssemblyFactoryCondition updates the deployment to include the provided condition. If the condition that
// we are about to add already exists and has the same status and reason then we are not going to update.
func SetAssemblyFactoryCondition(status *v1.AssemblyFactoryStatus, condition v1.AssemblyFactoryCondition) {
	currentCond := GetAssemblyFactoryCondition(*status, condition.Type)
	if currentCond != nil && currentCond.Status == condition.Status && currentCond.Reason == condition.Reason {
		return
	}
	// Do not update lastTransitionTime if the status of the condition doesn't change.
	if currentCond != nil && currentCond.Status == condition.Status {
		condition.LastTransitionTime = currentCond.LastTransitionTime
	}
	newConditions := filterOutCondition(status.Conditions, condition.Type)
	status.Conditions = append(newConditions, condition)
}

// RemoveAssemblyFactoryCondition removes the deployment condition with the provided type.
func RemoveAssemblyFactoryCondition(status *v1.AssemblyFactoryStatus, condType v1.AssemblyFactoryConditionType) {
	status.Conditions = filterOutCondition(status.Conditions, condType)
}

// filterOutCondition returns a new slice of deployment conditions without conditions with the provided type.
func filterOutCondition(conditions []v1.AssemblyFactoryCondition, condType v1.AssemblyFactoryConditionType) []v1.AssemblyFactoryCondition {
	var newConditions []v1.AssemblyFactoryCondition
	for _, c := range conditions {
		if c.Type == condType {
			continue
		}
		newConditions = append(newConditions, c)
	}
	return newConditions
}

// AssemblyToAssemblyFactoryCondition converts a replica set condition into a deployment condition.
// Useful for promoting replica set failure conditions into deployments.
func AssemblyToAssemblyFactoryCondition(cond v1.AssemblyCondition) v1.AssemblyFactoryCondition {
	return v1.AssemblyFactoryCondition{
		Type:               v1.AssemblyFactoryConditionType(cond.ConditionType),
		Status:             cond.Status,
		LastTransitionTime: cond.LastTransitionTime,
		LastProbeTime:      cond.LastTransitionTime,
		Reason:             cond.Reason,
		Message:            cond.Message,
	}
}

// SetAssemblyFactoryRevision updates the revision for a deployment.
func SetAssemblyFactoryRevision(deployment *v1.AssemblyFactory, revision string) bool {
	updated := false

	if deployment.Annotations == nil {
		deployment.Annotations = make(map[string]string)
	}
	if deployment.Annotations[RevisionAnnotation] != revision {
		deployment.Annotations[RevisionAnnotation] = revision
		updated = true
	}

	return updated
}

/*
// MaxRevision finds the highest revision in the replica sets
func MaxRevision(allRSs []*v1.Assembly) int64 {
	max := int64(0)
	for _, rs := range allRSs {
		if v, err := Revision(rs); err != nil {
			// Skip the replica sets when it failed to parse their revision information
			glog.V(4).Infof("Error: %v. Couldn't parse revision for replica set %#v, deployment controller will skip it when reconciling revisions.", err, rs)
		} else if v > max {
			max = v
		}
	}
	return max
}

// LastRevision finds the second max revision number in all replica sets (the last revision)
func LastRevision(allRSs []*v1.Assembly) int64 {
	max, secMax := int64(0), int64(0)
	for _, rs := range allRSs {
		if v, err := Revision(rs); err != nil {
			// Skip the replica sets when it failed to parse their revision information
			glog.V(4).Infof("Error: %v. Couldn't parse revision for replica set %#v, deployment controller will skip it when reconciling revisions.", err, rs)
		} else if v >= max {
			secMax = max
			max = v
		} else if v > secMax {
			secMax = v
		}
	}
	return secMax
}

// Revision returns the revision number of the input object.
func Revision(obj runtime.Object) (int64, error) {
	acc, err := meta.Accessor(obj)
	if err != nil {
		return 0, err
	}
	v, ok := acc.GetAnnotations()[RevisionAnnotation]
	if !ok {
		return 0, nil
	}
	return strconv.ParseInt(v, 10, 64)
}

// SetNewAssemblyAnnotations sets new replica set's annotations appropriately by updating its revision and
// copying required deployment annotations to it; it returns true if replica set's annotation is changed.
func SetNewAssemblyAnnotations(deployment *v1.AssemblyFactory, newRS *v1.Assembly, newRevision string, exists bool) bool {
	// First, copy deployment's annotations (except for apply and revision annotations)
	annotationChanged := copyAssemblyFactoryAnnotationsToAssembly(deployment, newRS)
	// Then, update replica set's revision annotation
	if newRS.Annotations == nil {
		newRS.Annotations = make(map[string]string)
	}
	oldRevision, ok := newRS.Annotations[RevisionAnnotation]
	// The newRS's revision should be the greatest among all RSes. Usually, its revision number is newRevision (the max revision number
	// of all old RSes + 1). However, it's possible that some of the old RSes are deleted after the newRS revision being updated, and
	// newRevision becomes smaller than newRS's revision. We should only update newRS revision when it's smaller than newRevision.
	if oldRevision < newRevision {
		newRS.Annotations[RevisionAnnotation] = newRevision
		annotationChanged = true
		glog.V(4).Infof("Updating replica set %q revision to %s", newRS.Name, newRevision)
	}
	// If a revision annotation already existed and this replica set was updated with a new revision
	// then that means we are rolling back to this replica set. We need to preserve the old revisions
	// for historical information.
	if ok && annotationChanged {
		revisionHistoryAnnotation := newRS.Annotations[RevisionHistoryAnnotation]
		oldRevisions := strings.Split(revisionHistoryAnnotation, ",")
		if len(oldRevisions[0]) == 0 {
			newRS.Annotations[RevisionHistoryAnnotation] = oldRevision
		} else {
			oldRevisions = append(oldRevisions, oldRevision)
			newRS.Annotations[RevisionHistoryAnnotation] = strings.Join(oldRevisions, ",")
		}
	}
	// If the new replica set is about to be created, we need to add replica annotations to it.
	if !exists && SetReplicasAnnotations(newRS, deployment.Replicas, deployment.Replicas+MaxSurge(*deployment)) {
		annotationChanged = true
	}
	return annotationChanged
}

var annotationsToSkip = map[string]bool{
	v1.LastAppliedConfigAnnotation: true,
	RevisionAnnotation:             true,
	RevisionHistoryAnnotation:      true,
	DesiredReplicasAnnotation:      true,
	MaxReplicasAnnotation:          true,
}

// skipCopyAnnotation returns true if we should skip copying the annotation with the given annotation key
// TODO: How to decide which annotations should / should not be copied?
//       See https://github.com/rioos/rioos/pull/20035#issuecomment-179558615
func skipCopyAnnotation(key string) bool {
	return annotationsToSkip[key]
}

// copyAssemblyFactoryAnnotationsToAssembly copies deployment's annotations to replica set's annotations,
// and returns true if replica set's annotation is changed.
// Note that apply and revision annotations are not copied.
func copyAssemblyFactoryAnnotationsToAssembly(deployment *v1.AssemblyFactory, rs *v1.Assembly) bool {
	rsAnnotationsChanged := false
	if rs.Annotations == nil {
		rs.Annotations = make(map[string]string)
	}
	for k, v := range deployment.Annotations {
		// newRS revision is updated automatically in getNewAssembly, and the deployment's revision number is then updated
		// by copying its newRS revision number. We should not copy deployment's revision to its newRS, since the update of
		// deployment revision number may fail (revision becomes stale) and the revision number in newRS is more reliable.
		if skipCopyAnnotation(k) || rs.Annotations[k] == v {
			continue
		}
		rs.Annotations[k] = v
		rsAnnotationsChanged = true
	}
	return rsAnnotationsChanged
}

// SetAssemblyFactoryAnnotationsTo sets deployment's annotations as given RS's annotations.
// This action should be done if and only if the deployment is rolling back to this rs.
// Note that apply and revision annotations are not changed.
func SetAssemblyFactoryAnnotationsTo(deployment *v1.AssemblyFactory, rollbackToRS *v1.Assembly) {
	deployment.Annotations = getSkippedAnnotations(deployment.Annotations)
	for k, v := range rollbackToRS.Annotations {
		if !skipCopyAnnotation(k) {
			deployment.Annotations[k] = v
		}
	}
}

func getSkippedAnnotations(annotations map[string]string) map[string]string {
	skippedAnnotations := make(map[string]string)
	for k, v := range annotations {
		if skipCopyAnnotation(k) {
			skippedAnnotations[k] = v
		}
	}
	return skippedAnnotations
}

// FindActiveOrLatest returns the only active or the latest replica set in case there is at most one active
// replica set. If there are more active replica sets, then we should proportionally scale them.
func FindActiveOrLatest(newRS *v1.Assembly, oldRSs []*v1.Assembly) *v1.Assembly {
	if newRS == nil && len(oldRSs) == 0 {
		return nil
	}

	sort.Sort(sort.Reverse(controller.AssemblysByCreationTimestamp(oldRSs)))
	allRSs := controller.FilterActiveAssemblys(append(oldRSs, newRS))

	switch len(allRSs) {
	case 0:
		// If there is no active replica set then we should return the newest.
		if newRS != nil {
			return newRS
		}
		return oldRSs[0]
	case 1:
		return allRSs[0]
	default:
		return nil
	}
}

// GetDesiredReplicasAnnotation returns the number of desired replicas
func GetDesiredReplicasAnnotation(rs *v1.Assembly) (int, bool) {
	return getIntFromAnnotation(rs, DesiredReplicasAnnotation)
}

func getMaxReplicasAnnotation(rs *v1.Assembly) (int, bool) {
	return getIntFromAnnotation(rs, MaxReplicasAnnotation)
}

func getIntFromAnnotation(rs *v1.Assembly, annotationKey string) (int, bool) {
	annotationValue, ok := rs.Annotations[annotationKey]
	if !ok {
		return int(0), false
	}
	intValue, err := strconv.Atoi(annotationValue)
	if err != nil {
		glog.V(2).Infof("Cannot convert the value %q with annotation key %q for the replica set %q", annotationValue, annotationKey, rs.Name)
		return int(0), false
	}
	return int(intValue), true
}

// SetReplicasAnnotations sets the desiredReplicas and maxReplicas into the annotations
func SetReplicasAnnotations(rs *v1.Assembly, desiredReplicas, maxReplicas int) bool {
	updated := false
	if rs.Annotations == nil {
		rs.Annotations = make(map[string]string)
	}
	desiredString := fmt.Sprintf("%d", desiredReplicas)
	if hasString := rs.Annotations[DesiredReplicasAnnotation]; hasString != desiredString {
		rs.Annotations[DesiredReplicasAnnotation] = desiredString
		updated = true
	}
	maxString := fmt.Sprintf("%d", maxReplicas)
	if hasString := rs.Annotations[MaxReplicasAnnotation]; hasString != maxString {
		rs.Annotations[MaxReplicasAnnotation] = maxString
		updated = true
	}
	return updated
}

// MaxUnavailable returns the maximum unavailable pods a rolling deployment can take.
func MaxUnavailable(deployment v1.AssemblyFactory) int {
	if !IsRollingUpdate(&deployment) || deployment.Replicas == 0 {
		return 0
	}
	// Error caught by validation
	_, maxUnavailable, _ := ResolveFenceposts(deployment.Spec.Strategy.RollingUpdate.MaxSurge, deployment.Spec.Strategy.RollingUpdate.MaxUnavailable, deployment.Replicas)
	if maxUnavailable > deployment.Replicas {
		return deployment.Replicas
	}
	return maxUnavailable
}

// MinAvailable returns the minimum available pods of a given deployment
func MinAvailable(deployment *v1.AssemblyFactory) int {
	if !IsRollingUpdate(deployment) {
		return 0
	}
	return deployment.Replicas - MaxUnavailable(*deployment)
}

// MaxSurge returns the maximum surge pods a rolling deployment can take.
func MaxSurge(deployment v1.AssemblyFactory) int {
	if !IsRollingUpdate(&deployment) {
		return 0
	}
	// Error caught by validation
	maxSurge, _, _ := ResolveFenceposts(deployment.Spec.Strategy.RollingUpdate.MaxSurge, deployment.Spec.Strategy.RollingUpdate.MaxUnavailable, deployment.Replicas)
	return maxSurge
}

// // GetProportion will estimate the proportion for the provided replica set using 1. the current size
// // of the parent deployment, 2. the replica count that needs be added on the replica sets of the
// // deployment, and 3. the total replicas added in the replica sets of the deployment so far.
// func GetProportion(rs *v1.Assembly, d v1.AssemblyFactory, deploymentReplicasToAdd, deploymentReplicasAdded int) int {
// 	if rs == nil || *(rs.Spec.Replicas) == 0 || deploymentReplicasToAdd == 0 || deploymentReplicasToAdd == deploymentReplicasAdded {
// 		return int(0)
// 	}
//
// 	rsFraction := getAssemblyFraction(*rs, d)
// 	allowed := deploymentReplicasToAdd - deploymentReplicasAdded
//
// 	if deploymentReplicasToAdd > 0 {
// 		// Use the minimum between the replica set fraction and the maximum allowed replicas
// 		// when scaling up. This way we ensure we will not scale up more than the allowed
// 		// replicas we can add.
// 		return integer.IntMin(int32(rsFraction), int32(allowed))
// 	}
// 	// Use the maximum between the replica set fraction and the maximum allowed replicas
// 	// when scaling down. This way we ensure we will not scale down more than the allowed
// 	// replicas we can remove.
// 	return integer.IntMax(int32(rsFraction), int32(allowed))
// }

// getAssemblyFraction estimates the fraction of replicas a replica set can have in
// 1. a scaling event during a rollout or 2. when scaling a paused deployment.
func getAssemblyFraction(rs v1.Assembly, d v1.AssemblyFactory) int {
	// If we are scaling down to zero then the fraction of this replica set is its whole size (negative)
	if d.Replicas == int(0) {
		return -(rs.Replicas)
	}

	deploymentReplicas := d.Replicas + MaxSurge(d)
	annotatedReplicas, ok := getMaxReplicasAnnotation(&rs)
	if !ok {
		// If we cannot find the annotation then fallback to the current deployment size. Note that this
		// will not be an accurate proportion estimation in case other replica sets have different values
		// which means that the deployment was scaled at some point but we at least will stay in limits
		// due to the min-max comparisons in getProportion.
		annotatedReplicas = d.Replicas
	}

	// We should never proportionally scale up from zero which means rs.spec.replicas and annotatedReplicas
	// will never be zero here.
	newRSsize := (float64(*(rs.Replicas) * deploymentReplicas)) / float64(annotatedReplicas)
	return integer.RoundToInt(newRSsize) - rs.Replicas
}

// GetAllAssemblys returns the old and new replica sets targeted by the given AssemblyFactory. It gets PodList and AssemblyList from client interface.
// Note that the first set of old replica sets doesn't include the ones with no pods, and the second set of old replica sets include all old replica sets.
// The third returned value is the new replica set, and it may be nil if it doesn't exist yet.
func GetAllAssemblys(deployment *v1.AssemblyFactory, c clientset.Interface) ([]*v1.Assembly, []*v1.Assembly, *v1.Assembly, error) {
	rsList, err := ListAssemblys(deployment, RsListFromClient(c))
	if err != nil {
		return nil, nil, nil, err
	}
	oldRSes, allOldRSes, err := FindOldAssemblys(deployment, rsList)
	if err != nil {
		return nil, nil, nil, err
	}
	newRS, err := FindNewAssembly(deployment, rsList)
	if err != nil {
		return nil, nil, nil, err
	}
	return oldRSes, allOldRSes, newRS, nil
}

// GetOldAssemblys returns the old replica sets targeted by the given AssemblyFactory; get PodList and AssemblyList from client interface.
// Note that the first set of old replica sets doesn't include the ones with no pods, and the second set of old replica sets include all old replica sets.
func GetOldAssemblys(deployment *v1.AssemblyFactory, c clientset.Interface) ([]*v1.Assembly, []*v1.Assembly, error) {
	rsList, err := ListAssemblys(deployment, RsListFromClient(c))
	if err != nil {
		return nil, nil, err
	}
	return FindOldAssemblys(deployment, rsList)
}

// GetNewAssembly returns a replica set that matches the intent of the given deployment; get AssemblyList from client interface.
// Returns nil if the new replica set doesn't exist yet.
func GetNewAssembly(deployment *v1.AssemblyFactory, c clientset.Interface) (*v1.Assembly, error) {
	rsList, err := ListAssemblys(deployment, RsListFromClient(c))
	if err != nil {
		return nil, err
	}
	return FindNewAssembly(deployment, rsList)
}

// RsListFromClient returns an rsListFunc that wraps the given client.
func RsListFromClient(c clientset.Interface) RsListFunc {
	return func(namespace string, options metav1.ListOptions) ([]*v1.Assembly, error) {
		rsList, err := c.Core().Assemblys(namespace).List(options)
		if err != nil {
			return nil, err
		}
		var ret []*v1.Assembly
		for i := range rsList.Items {
			ret = append(ret, &rsList.Items[i])
		}
		return ret, err
	}
}

// podListFromClient returns a podListFunc that wraps the given client.
func podListFromClient(c clientset.Interface) podListFunc {
	return func(namespace string, options metav1.ListOptions) (*v1.PodList, error) {
		return c.Core().Pods(namespace).List(options)
	}
}

// TODO: switch this to full namespacers
type RsListFunc func(string, metav1.ListOptions) ([]*v1.Assembly, error)
type podListFunc func(string, metav1.ListOptions) (*v1.PodList, error)

// // ListAssemblys returns a slice of RSes the given deployment targets.
// // Note that this does NOT attempt to reconcile ControllerRef (adopt/orphan),
// // because only the controller itself should do that.
// // However, it does filter out anything whose ControllerRef doesn't match.
// func ListAssemblys(deployment *v1.AssemblyFactory, getRSList RsListFunc) ([]*v1.Assembly, error) {
// 	// TODO: Right now we list replica sets by their labels. We should list them by selector, i.e. the replica set's selector
// 	//       should be a superset of the deployment's selector, see https://github.com/rioos/rioos/issues/19830.
// 	namespace := deployment.Namespace
// 	selector, err := metav1.LabelSelectorAsSelector(deployment.Spec.Selector)
// 	if err != nil {
// 		return nil, err
// 	}
// 	options := metav1.ListOptions{LabelSelector: selector.String()}
// 	all, err := getRSList(namespace, options)
// 	if err != nil {
// 		return all, err
// 	}
// 	// Only include those whose ControllerRef matches the AssemblyFactory.
// 	owned := make([]*v1.Assembly, 0, len(all))
// 	for _, rs := range all {
// 		controllerRef := controller.GetControllerOf(rs)
// 		if controllerRef != nil && controllerRef.UID == deployment.UID {
// 			owned = append(owned, rs)
// 		}
// 	}
// 	return owned, nil
// }
//
// // ListAssemblysInternal is ListAssemblys for v1.
// // TODO: Remove the duplicate when call sites are updated to ListAssemblys.
// func ListAssemblysInternal(deployment *v1.AssemblyFactory, getRSList func(string, metav1.ListOptions) ([]*v1.Assembly, error)) ([]*v1.Assembly, error) {
// 	namespace := deployment.Namespace
// 	selector, err := metav1.LabelSelectorAsSelector(deployment.Spec.Selector)
// 	if err != nil {
// 		return nil, err
// 	}
// 	options := metav1.ListOptions{LabelSelector: selector.String()}
// 	all, err := getRSList(namespace, options)
// 	if err != nil {
// 		return nil, err
// 	}
// 	// Only include those whose ControllerRef matches the AssemblyFactory.
// 	filtered := make([]*v1.Assembly, 0, len(all))
// 	for _, rs := range all {
// 		controllerRef := controller.GetControllerOf(rs)
// 		if controllerRef != nil && controllerRef.UID == deployment.UID {
// 			filtered = append(filtered, rs)
// 		}
// 	}
// 	return filtered, nil
// }
//
// // ListPods returns a list of pods the given deployment targets.
// // This needs a list of Assemblys for the AssemblyFactory,
// // which can be found with ListAssemblys().
// // Note that this does NOT attempt to reconcile ControllerRef (adopt/orphan),
// // because only the controller itself should do that.
// // However, it does filter out anything whose ControllerRef doesn't match.
// func ListPods(deployment *v1.AssemblyFactory, rsList []*v1.Assembly, getPodList podListFunc) (*v1.PodList, error) {
// 	namespace := deployment.Namespace
// 	selector, err := metav1.LabelSelectorAsSelector(deployment.Spec.Selector)
// 	if err != nil {
// 		return nil, err
// 	}
// 	options := metav1.ListOptions{LabelSelector: selector.String()}
// 	all, err := getPodList(namespace, options)
// 	if err != nil {
// 		return all, err
// 	}
// 	// Only include those whose ControllerRef points to a Assembly that is in
// 	// turn owned by this AssemblyFactory.
// 	rsMap := make(map[string]bool, len(rsList))
// 	for _, rs := range rsList {
// 		rsMap[rs.UID] = true
// 	}
// 	owned := &v1.PodList{Items: make([]v1.Pod, 0, len(all.Items))}
// 	for i := range all.Items {
// 		pod := &all.Items[i]
// 		controllerRef := controller.GetControllerOf(pod)
// 		if controllerRef != nil && rsMap[controllerRef.UID] {
// 			owned.Items = append(owned.Items, *pod)
// 		}
// 	}
// 	return owned, nil
// }

// EqualIgnoreHash returns true if two given podTemplateSpec are equal, ignoring the diff in value of Labels[pod-template-hash]
// We ignore pod-template-hash because the hash result would be different upon podTemplateSpec API changes
// (e.g. the addition of a new field will cause the hash code to change)
// Note that we assume input podTemplateSpecs contain non-empty labels
func EqualIgnoreHash(template1, template2 *v1.AssemblyTemplateSpec) (bool, error) {
	cp, err := api.Scheme.DeepCopy(template1)
	if err != nil {
		return false, err
	}
	t1Copy := cp.(*v1.AssemblyTemplateSpec)
	cp, err = api.Scheme.DeepCopy(template2)
	if err != nil {
		return false, err
	}
	t2Copy := cp.(*v1.AssemblyTemplateSpec)
	// First, compare template.Labels (ignoring hash)
	labels1, labels2 := t1Copy.Labels, t2Copy.Labels
	if len(labels1) > len(labels2) {
		labels1, labels2 = labels2, labels1
	}
	// We make sure len(labels2) >= len(labels1)
	for k, v := range labels2 {
		if labels1[k] != v && k != v1.DefaultAssemblyFactoryUniqueLabelKey {
			return false, nil
		}
	}
	// Then, compare the templates without comparing their labels
	t1Copy.Labels, t2Copy.Labels = nil, nil
	return apiequality.Semantic.DeepEqual(t1Copy, t2Copy), nil
}

// FindNewAssembly returns the new RS this given deployment targets (the one with the same pod template).
func FindNewAssembly(deployment *v1.AssemblyFactory, rsList []*v1.Assembly) (*v1.Assembly, error) {
	sort.Sort(controller.AssemblysByCreationTimestamp(rsList))
	for i := range rsList {
		equal, err := EqualIgnoreHash(&rsList[i].Spec.Template, &deployment.Spec.Template)
		if err != nil {
			return nil, err
		}
		if equal {
			// In rare cases, such as after cluster upgrades, AssemblyFactory may end up with
			// having more than one new Assemblys that have the same template as its template,
			// see https://github.com/rioos/rioos/issues/40415
			// We deterministically choose the oldest new Assembly.
			return rsList[i], nil
		}
	}
	// new Assembly does not exist.
	return nil, nil
}

// // FindOldAssemblys returns the old replica sets targeted by the given AssemblyFactory, with the given slice of RSes.
// // Note that the first set of old replica sets doesn't include the ones with no pods, and the second set of old replica sets include all old replica sets.
// func FindOldAssemblys(deployment *v1.AssemblyFactory, rsList []*v1.Assembly) ([]*v1.Assembly, []*v1.Assembly, error) {
// 	var requiredRSs []*v1.Assembly
// 	var allRSs []*v1.Assembly
// 	newRS, err := FindNewAssembly(deployment, rsList)
// 	if err != nil {
// 		return nil, nil, err
// 	}
// 	for _, rs := range rsList {
// 		// Filter out new replica set
// 		if newRS != nil && rs.UID == newRS.UID {
// 			continue
// 		}
// 		allRSs = append(allRSs, rs)
// 		if *(rs.Spec.Replicas) != 0 {
// 			requiredRSs = append(requiredRSs, rs)
// 		}
// 	}
// 	return requiredRSs, allRSs, nil
// }

// WaitForAssemblyUpdated polls the replica set until it is updated.
func WaitForAssemblyUpdated(c corelisters.AssemblyLister, desiredGeneration int64, namespace, name string) error {
	// return wait.PollImmediate(1*time.Second, 1*time.Minute, func() (bool, error) {
	// 	rs, err := c.Assemblys(namespace).Get(name)
	// 	if err != nil {
	// 		return false, err
	// 	}
	// 	return rs.Status.ObservedGeneration >= desiredGeneration, nil
	// })
	return fmt.Errorf("not yet migrated to rioos model")
}

// WaitForPodsHashPopulated polls the replica set until updated and fully labeled.
func WaitForPodsHashPopulated(c corelisters.AssemblyLister, desiredGeneration int64, namespace, name string) error {
	// return wait.PollImmediate(1*time.Second, 1*time.Minute, func() (bool, error) {
	// 	rs, err := c.Assemblys(namespace).Get(name)
	// 	if err != nil {
	// 		return false, err
	// 	}
	// 	return rs.Status.ObservedGeneration >= desiredGeneration &&
	// 		rs.Status.FullyLabeledReplicas == *(rs.Spec.Replicas), nil
	// })
	return fmt.Errorf("not yet migrated to rioos model")
}

// LabelPodsWithHash labels all pods in the given podList with the new hash label.
func LabelPodsWithHash(podList *v1.PodList, c clientset.Interface, podLister corelisters.PodLister, namespace, name, hash string) error {
	for _, pod := range podList.Items {
		// Ignore inactive Pods.
		if !controller.IsPodActive(&pod) {
			continue
		}
		// Only label the pod that doesn't already have the new hash
		if pod.Labels[v1.DefaultAssemblyFactoryUniqueLabelKey] != hash {
			_, err := UpdatePodWithRetries(c.Core().Pods(namespace), podLister, pod.Namespace, pod.Name,
				func(podToUpdate *v1.Pod) error {
					// Precondition: the pod doesn't contain the new hash in its label.
					if podToUpdate.Labels[v1.DefaultAssemblyFactoryUniqueLabelKey] == hash {
						return errors.ErrPreconditionViolated
					}
					podToUpdate.Labels = labelsutil.AddLabel(podToUpdate.Labels, v1.DefaultAssemblyFactoryUniqueLabelKey, hash)
					return nil
				})
			if err != nil {
				return fmt.Errorf("error in adding template hash label %s to pod %q: %v", hash, pod.Name, err)
			}
			glog.V(4).Infof("Labeled pod %s/%s of Assembly %s/%s with hash %s.", pod.Namespace, pod.Name, namespace, name, hash)
		}
	}
	return nil
}

// SetFromAssemblyTemplate sets the desired AssemblyTemplateSpec from a replica set template to the given deployment.
func SetFromAssemblyTemplate(deployment *v1.AssemblyFactory, template v1.AssemblyTemplateSpec) *v1.AssemblyFactory {
	// deployment.Spec.Template.ObjectMeta = template.ObjectMeta
	// deployment.Spec.Template.Spec = template.Spec
	// deployment.Spec.Template.ObjectMeta.Labels = labelsutil.CloneAndRemoveLabel(
	// 	deployment.Spec.Template.ObjectMeta.Labels,
	// 	v1.DefaultAssemblyFactoryUniqueLabelKey)
	return deployment
}

// GetReplicaCountForAssemblys returns the sum of Replicas of the given replica sets.
func GetReplicaCountForAssemblys(replicaSets []*v1.Assembly) int {
	totalReplicas := int(0)
	// for _, rs := range replicaSets {
	// 	if rs != nil {
	// 		totalReplicas += *(rs.Spec.Replicas)
	// 	}
	// }
	return totalReplicas
}

// GetActualReplicaCountForAssemblys returns the sum of actual replicas of the given replica sets.
func GetActualReplicaCountForAssemblys(replicaSets []*v1.Assembly) int {
	totalActualReplicas := int(0)
	// for _, rs := range replicaSets {
	// 	if rs != nil {
	// 		totalActualReplicas += rs.Status.Replicas
	// 	}
	// }
	return totalActualReplicas
}

// GetReadyReplicaCountForAssemblys returns the number of ready pods corresponding to the given replica sets.
func GetReadyReplicaCountForAssemblys(replicaSets []*v1.Assembly) int {
	totalReadyReplicas := int(0)
	// for _, rs := range replicaSets {
	// 	if rs != nil {
	// 		totalReadyReplicas += rs.Status.ReadyReplicas
	// 	}
	// }
	return totalReadyReplicas
}

// GetAvailableReplicaCountForAssemblys returns the number of available pods corresponding to the given replica sets.
func GetAvailableReplicaCountForAssemblys(replicaSets []*v1.Assembly) int {
	totalAvailableReplicas := int(0)
	// for _, rs := range replicaSets {
	// 	if rs != nil {
	// 		totalAvailableReplicas += rs.Status.AvailableReplicas
	// 	}
	// }
	return totalAvailableReplicas
}

// IsRollingUpdate returns true if the strategy type is a rolling update.
func IsRollingUpdate(deployment *v1.AssemblyFactory) bool {
	return deployment.Spec.Strategy.Type == v1.RollingUpdateAssemblyFactoryStrategyType
}

// AssemblyFactoryComplete considers a deployment to be complete once all of its desired replicas
// are updated and available, and no old pods are running.
func AssemblyFactoryComplete(deployment *v1.AssemblyFactory, newStatus *v1.AssemblyFactoryStatus) bool {
	// return newStatus.UpdatedReplicas == deployment.Replicas &&
	// 	newStatus.Replicas == deployment.Replicas &&
	// 	newStatus.AvailableReplicas == deployment.Replicas &&
	// 	newStatus.ObservedGeneration >= deployment.Generation
	return false
}

// AssemblyFactoryProgressing reports progress for a deployment. Progress is estimated by comparing the
// current with the new status of the deployment that the controller is observing. More specifically,
// when new pods are scaled up or become ready or available, or old pods are scaled down, then we
// consider the deployment is progressing.
func AssemblyFactoryProgressing(deployment *v1.AssemblyFactory, newStatus *v1.AssemblyFactoryStatus) bool {
	// oldStatus := deployment.Status
	//
	// // Old replicas that need to be scaled down
	// oldStatusOldReplicas := oldStatus.Replicas - oldStatus.UpdatedReplicas
	// newStatusOldReplicas := newStatus.Replicas - newStatus.UpdatedReplicas
	//
	// return (newStatus.UpdatedReplicas > oldStatus.UpdatedReplicas) ||
	// 	(newStatusOldReplicas < oldStatusOldReplicas) ||
	// 	newStatus.ReadyReplicas > deployment.Status.ReadyReplicas ||
	// 	newStatus.AvailableReplicas > deployment.Status.AvailableReplicas
	return false
}

// used for unit testing
var nowFn = func() time.Time { return time.Now() }

// AssemblyFactoryTimedOut considers a deployment to have timed out once its condition that reports progress
// is older than progressDeadlineSeconds or a Progressing condition with a TimedOutReason reason already
// exists.
func AssemblyFactoryTimedOut(deployment *v1.AssemblyFactory, newStatus *v1.AssemblyFactoryStatus) bool {
	// if deployment.Spec.ProgressDeadlineSeconds == nil {
	// 	return false
	// }
	//
	// // Look for the Progressing condition. If it doesn't exist, we have no base to estimate progress.
	// // If it's already set with a TimedOutReason reason, we have already timed out, no need to check
	// // again.
	// condition := GetAssemblyFactoryCondition(*newStatus, v1.AssemblyFactoryProgressing)
	// if condition == nil {
	// 	return false
	// }
	// if condition.Reason == TimedOutReason {
	// 	return true
	// }
	//
	// // Look at the difference in seconds between now and the last time we reported any
	// // progress or tried to create a replica set, or resumed a paused deployment and
	// // compare against progressDeadlineSeconds.
	// from := condition.LastUpdateTime
	// now := nowFn()
	// delta := time.Duration(*deployment.Spec.ProgressDeadlineSeconds) * time.Second
	// timedOut := from.Add(delta).Before(now)
	//
	// glog.V(4).Infof("AssemblyFactory %q timed out (%t) [last progress check: %v - now: %v]", deployment.Name, timedOut, from, now)
	// return timedOut
	return false
}
//
// // NewRSNewReplicas calculates the number of replicas a deployment's new RS should have.
// // When one of the followings is true, we're rolling out the deployment; otherwise, we're scaling it.
// // 1) The new RS is saturated: newRS's replicas == deployment's replicas
// // 2) Max number of pods allowed is reached: deployment's replicas + maxSurge == all RSs' replicas
// func NewRSNewReplicas(deployment *v1.AssemblyFactory, allRSs []*v1.Assembly, newRS *v1.Assembly) (int, error) {
// 	switch deployment.Spec.Strategy.Type {
// 	case v1.RollingUpdateAssemblyFactoryStrategyType:
// 		// Check if we can scale up.
// 		maxSurge, err := intstrutil.GetValueFromIntOrPercent(deployment.Spec.Strategy.RollingUpdate.MaxSurge, int(deployment.Replicas), true)
// 		if err != nil {
// 			return 0, err
// 		}
// 		// Find the total number of pods
// 		currentPodCount := GetReplicaCountForAssemblys(allRSs)
// 		maxTotalPods := deployment.Replicas + int(maxSurge)
// 		if currentPodCount >= maxTotalPods {
// 			// Cannot scale up.
// 			return *(newRS.Spec.Replicas), nil
// 		}
// 		// Scale up.
// 		scaleUpCount := maxTotalPods - currentPodCount
// 		// Do not exceed the number of desired replicas.
// 		scaleUpCount = int(integer.IntMin(int(scaleUpCount), int(deployment.Replicas-*(newRS.Spec.Replicas))))
// 		return *(newRS.Spec.Replicas) + scaleUpCount, nil
// 	case v1.RecreateAssemblyFactoryStrategyType:
// 		return deployment.Replicas, nil
// 	default:
// 		return 0, fmt.Errorf("deployment type %v isn't supported", deployment.Spec.Strategy.Type)
// 	}
// }

// // IsSaturated checks if the new replica set is saturated by comparing its size with its deployment size.
// // Both the deployment and the replica set have to believe this replica set can own all of the desired
// // replicas in the deployment and the annotation helps in achieving that. All pods of the Assembly
// // need to be available.
// func IsSaturated(deployment *v1.AssemblyFactory, rs *v1.Assembly) bool {
// 	if rs == nil {
// 		return false
// 	}
// 	desiredString := rs.Annotations[DesiredReplicasAnnotation]
// 	desired, err := strconv.Atoi(desiredString)
// 	if err != nil {
// 		return false
// 	}
// 	return *(rs.Spec.Replicas) == deployment.Replicas &&
// 		int(desired) == deployment.Replicas &&
// 		rs.Status.AvailableReplicas == deployment.Replicas
// }

// WaitForObservedAssemblyFactory polls for deployment to be updated so that deployment.Status.ObservedGeneration >= desiredGeneration.
// Returns error if polling timesout.
func WaitForObservedAssemblyFactory(getAssemblyFactoryFunc func() (*v1.AssemblyFactory, error), desiredGeneration int64, interval, timeout time.Duration) error {
	// TODO: This should take clientset.Interface when all code is updated to use clientset. Keeping it this way allows the function to be used by callers who have client.Interface.
	return wait.Poll(interval, timeout, func() (bool, error) {
		deployment, err := getAssemblyFactoryFunc()
		if err != nil {
			return false, err
		}
		return deployment.Status.ObservedGeneration >= desiredGeneration, nil
	})
}

// TODO: remove the duplicate
// WaitForObservedInternalAssemblyFactory polls for deployment to be updated so that deployment.Status.ObservedGeneration >= desiredGeneration.
// Returns error if polling timesout.
func WaitForObservedAssemblyFactoryInternal(getAssemblyFactoryFunc func() (*v1.AssemblyFactory, error), desiredGeneration int64, interval, timeout time.Duration) error {
	return wait.Poll(interval, timeout, func() (bool, error) {
		deployment, err := getAssemblyFactoryFunc()
		if err != nil {
			return false, err
		}
		return deployment.Status.ObservedGeneration >= desiredGeneration, nil
	})
}

// ResolveFenceposts resolves both maxSurge and maxUnavailable. This needs to happen in one
// step. For example:
//
// 2 desired, max unavailable 1%, surge 0% - should scale old(-1), then new(+1), then old(-1), then new(+1)
// 1 desired, max unavailable 1%, surge 0% - should scale old(-1), then new(+1)
// 2 desired, max unavailable 25%, surge 1% - should scale new(+1), then old(-1), then new(+1), then old(-1)
// 1 desired, max unavailable 25%, surge 1% - should scale new(+1), then old(-1)
// 2 desired, max unavailable 0%, surge 1% - should scale new(+1), then old(-1), then new(+1), then old(-1)
// 1 desired, max unavailable 0%, surge 1% - should scale new(+1), then old(-1)
func ResolveFenceposts(maxSurge, maxUnavailable *intstrutil.IntOrString, desired int) (int, int, error) {
	surge, err := intstrutil.GetValueFromIntOrPercent(maxSurge, int(desired), true)
	if err != nil {
		return 0, 0, err
	}
	unavailable, err := intstrutil.GetValueFromIntOrPercent(maxUnavailable, int(desired), false)
	if err != nil {
		return 0, 0, err
	}

	if surge == 0 && unavailable == 0 {
		// Validation should never allow the user to explicitly use zero values for both maxSurge
		// maxUnavailable. Due to rounding down maxUnavailable though, it may resolve to zero.
		// If both fenceposts resolve to zero, then we should set maxUnavailable to 1 on the
		// theory that surge might not work due to quota.
		unavailable = 1
	}

	return int(surge), int(unavailable), nil
}
// */

func deepCopy(obj interface{}) (interface{}, error) {
	return api.Scheme.DeepCopy(obj)
}

func AssemblyFactoryDeepCopy(assemblyfactory *v1.AssemblyFactory) (*v1.AssemblyFactory, error) {
	objCopy, err := deepCopy(assemblyfactory)
	if err != nil {
		return nil, err
	}
	copied, ok := objCopy.(*v1.AssemblyFactory)
	if !ok {
		return nil, fmt.Errorf("expected AssemblyFactory, got %#v", objCopy)
	}
	return copied, nil
}

func AssemblyDeepCopy(assembly *v1.Assembly) (*v1.Assembly, error) {
	objCopy, err := deepCopy(assembly)
	if err != nil {
		return nil, err
	}
	copied, ok := objCopy.(*v1.Assembly)
	if !ok {
		return nil, fmt.Errorf("expected Assembly, got %#v", objCopy)
	}
	return copied, nil
}
