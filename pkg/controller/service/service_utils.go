package service

import (
"fmt"
clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

func GetServiceCondition(status *clientv1.ServiceStatus, conditionType clientv1.ServiceConditionType) (int, *clientv1.ServiceCondition) {
	if status == nil {
		return -1, nil
	}
	for i := range status.Conditions {
		if status.Conditions[i].ConditionType == conditionType {
			return i, &status.Conditions[i]
		}
	}
	return -1, nil
}


func UpdateServiceCondition(status *clientv1.ServiceStatus, condition *clientv1.ServiceCondition) bool {
 condition.LastTransitionTime = metav1.Now().String()

	conditionIndex, oldCondition := GetAssemblyCondition(status, condition.ConditionType)

	if oldCondition == nil {
		// We are adding new service condition.
		status.Conditions = append(status.Conditions, *condition)
		return true
	}
	// We are updating an existing condition, so we need to check if it has changed.
	if condition.Status == oldCondition.Status {
		condition.LastTransitionTime = oldCondition.LastTransitionTime
	}

	isEqual := condition.Status == oldCondition.Status &&
		condition.Reason == oldCondition.Reason &&
		condition.Message == oldCondition.Message &&
		condition.LastProbeTime == oldCondition.LastProbeTime &&
		condition.LastTransitionTime == oldCondition.LastTransitionTime

	status.Conditions[conditionIndex] = *condition
	// Return true if one of the fields have changed.
	return !isEqual
}
