/*
 Copyright (c) 2017 RioCorp Inc.
*/

// If you make changes to this file, you should also make the corresponding change in ReplicationController.

package assemblyfactory

import (
	"fmt"
	"reflect"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	// unversionedextensions "gitlab.com/rioos/beedi/pkg/client/clientset/typed/extensions/v1beta1"
	corev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
)

// updateAssemblyFactoryStatus attempts to update the Status.Replicas of the given AssemblyFactory, with a single GET/PUT retry.
func updateAssemblyFactoryStatus(c corev1.AssemblyFactoryInterface, rs *v1.AssemblyFactory, newReplicas int, newStatus *v1.AssemblyFactoryStatus) (*v1.AssemblyFactory, error) {
	// This is the steady state. It happens when the AssemblyFactory doesn't have any expectations, since
	// we do a periodic relist every 30s. If the generations differ but the replicas are
	// the same, a caller might've resized to the same replica count.

	// rs.Status.FullyLabeledReplicas == newStatus.FullyLabeledReplicas &&
	// rs.Status.ReadyReplicas == newStatus.ReadyReplicas &&
	// rs.Status.AvailableReplicas == newStatus.AvailableReplicas &&
	// rs.Generation == rs.Status.ObservedGeneration &&
	if rs.Replicas == newReplicas && reflect.DeepEqual(rs.Status.Conditions, newStatus.Conditions) {
		return rs, nil
	}

	// Save the generation number we acted on, otherwise we might wrongfully indicate
	// that we've seen a spec update when we retry.
	// TODO: This can clobber an update if we allow multiple agents to write to the
	// same status.
	// newStatus.ObservedGeneration = rs.Generation

	var getErr, updateErr error
	var updatedRS *v1.AssemblyFactory
	for i, rs := 0, rs; ; i++ {
		glog.V(4).Infof(fmt.Sprintf("Updating status for AssemblyFactory: %s/%s, ", rs.Namespace, rs.Name) +
			fmt.Sprintf("replicas %d->%d (need %d), ", rs.Replicas, newReplicas, rs.Replicas))
			// fmt.Sprintf("fullyLabeledReplicas %d->%d, ", rs.Status.FullyLabeledReplicas, newStatus.FullyLabeledReplicas) +
			// fmt.Sprintf("readyReplicas %d->%d, ", rs.ReadyReplicas, newStatus.ReadyReplicas) +
			// fmt.Sprintf("availableReplicas %d->%d, ", rs.Status.AvailableReplicas, newStatus.AvailableReplicas) +
			// fmt.Sprintf("sequence No: %v->%v", rs.Status.ObservedGeneration, newStatus.ObservedGeneration))

		rs.Status = newStatus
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

func calculateStatus(rs *v1.AssemblyFactory, filteredAssemblys []*v1.Assembly, manageReplicasErr error) *v1.AssemblyFactoryStatus {
	newStatus := rs.Status
	// Count the number of assemblys that have labels matching the labels of the assembly
	// template of the replica set, the matching assemblys may have more
	// labels than are in the template. Because the label of assemblyTemplateSpec is
	// a superset of the selector of the replica set, so the possible
	// matching assemblys must be part of the filteredAssemblys.
	fullyLabeledReplicasCount := 0
	readyReplicasCount := 0
	availableReplicasCount := 0
	// rs.Spec.Template.Labels
	templateLabel := labels.Set(rs.Labels).AsSelectorPreValidated()
	for _, assembly := range filteredAssemblys {
		if templateLabel.Matches(labels.Set(assembly.Labels)) {
			fullyLabeledReplicasCount++
		}
		if assemblyutil.IsAssemblyReady(assembly) {
			readyReplicasCount++
			if assemblyutil.IsAssemblyAvailable(assembly, MinReadySeconds, metav1.Now()) {
				availableReplicasCount++
			}
		}
	}

	failureCond := GetCondition(*rs.Status, v1.AssemblyFactoryReplicaFailure)
	if manageReplicasErr != nil && failureCond == nil {
		var reason string
		if diff := len(filteredAssemblys) - int(rs.Replicas); diff < 0 {
			reason = "FailedCreate"
		} else if diff > 0 {
			reason = "FailedDelete"
		}
		cond := NewAssemblyFactoryCondition(v1.AssemblyFactoryReplicaFailure, v1.ConditionTrue, reason, manageReplicasErr.Error())
		SetCondition(newStatus, cond)
	} else if manageReplicasErr == nil && failureCond != nil {
		RemoveCondition(newStatus, v1.AssemblyFactoryReplicaFailure)
	}

	// newStatus.Replicas = int32(len(filteredAssemblys))
	// newStatus.FullyLabeledReplicas = int32(fullyLabeledReplicasCount)
	// newStatus.ReadyReplicas = int32(readyReplicasCount)
	// newStatus.AvailableReplicas = int32(availableReplicasCount)
	return newStatus
}

// NewAssemblyFactoryCondition creates a new replica set condition.
func NewAssemblyFactoryCondition(condType v1.AssemblyFactoryConditionType, status v1.ConditionStatus, reason, msg string) v1.AssemblyFactoryCondition {
	return v1.AssemblyFactoryCondition{
		Type:               condType,
		Status:             status,
		LastTransitionTime: metav1.Now().String(),
		Reason:             reason,
		Message:            msg,
	}
}

// GetCondition returns a replica set condition with the provided type if it exists.
func GetCondition(status v1.AssemblyFactoryStatus, condType v1.AssemblyFactoryConditionType) *v1.AssemblyFactoryCondition {
	for i := range status.Conditions {
		c := status.Conditions[i]
		if c.Type == condType {
			return &c
		}
	}
	return nil
}

// SetCondition adds/replaces the given condition in the replica set status. If the condition that we
// are about to add already exists and has the same status and reason then we are not going to update.
func SetCondition(status *v1.AssemblyFactoryStatus, condition v1.AssemblyFactoryCondition) {
	currentCond := GetCondition(*status, condition.Type)
	if currentCond != nil && currentCond.Status == condition.Status && currentCond.Reason == condition.Reason {
		return
	}
	newConditions := filterOutCondition(status.Conditions, condition.Type)
	status.Conditions = append(newConditions, condition)
}

// RemoveCondition removes the condition with the provided type from the replica set status.
func RemoveCondition(status *v1.AssemblyFactoryStatus, condType v1.AssemblyFactoryConditionType) {
	status.Conditions = filterOutCondition(status.Conditions, condType)
}

// filterOutCondition returns a new slice of replica set conditions without conditions with the provided type.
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
