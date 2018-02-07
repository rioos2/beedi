/* Copyright (c) 2018 Rio Advancement Inc. */

package status

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"strings"
)

const (
	UnknownContainerStatuses = "UnknownContainerStatuses"
	AssemblyCompleted        = "AssemblyCompleted"
	ContainersNotReady       = "ContainersNotReady"
	ContainersNotInitialized = "ContainersNotInitialized"
)

// GenerateAssemblyReadyCondition returns ready condition if all containers in a assembly are ready, else it
// returns an unready condition.
func GenerateAssemblyReadyCondition(spec *v1.AssemblySpec, containerStatuses []v1.ContainerStatus, assemblyPhase v1.AssemblyPhase) v1.AssemblyCondition {
	// Find if all containers are ready or not.
	if containerStatuses == nil {
		return v1.AssemblyCondition{
			ConditionType: v1.NetworkAddressReady,
			Status:        v1.ConditionFalse,
			Reason:        UnknownContainerStatuses,
		}
	}
	unknownContainers := []string{}
	unreadyContainers := []string{}
	// for _, container := range spec.Containers {
	// 	if containerStatus, ok := assemblyutil.GetContainerStatus(containerStatuses, container.Name); ok {
	// 		if !containerStatus.Ready {
	// 			unreadyContainers = append(unreadyContainers, container.Name)
	// 		}
	// 	} else {
	// 		unknownContainers = append(unknownContainers, container.Name)
	// 	}
	// }

	// If all containers are known and succeeded, just return AssemblyCompleted.
	if assemblyPhase == v1.AssemblyRunning && len(unknownContainers) == 0 {
		return v1.AssemblyCondition{
			ConditionType: v1.NetworkAddressReady,
			Status:        v1.ConditionFalse,
			Reason:        AssemblyCompleted,
		}
	}

	unreadyMessages := []string{}
	if len(unknownContainers) > 0 {
		unreadyMessages = append(unreadyMessages, fmt.Sprintf("containers with unknown status: %s", unknownContainers))
	}
	if len(unreadyContainers) > 0 {
		unreadyMessages = append(unreadyMessages, fmt.Sprintf("containers with unready status: %s", unreadyContainers))
	}
	unreadyMessage := strings.Join(unreadyMessages, ", ")
	if unreadyMessage != "" {
		return v1.AssemblyCondition{
			ConditionType: v1.NetworkAddressReady,
			Status:        v1.ConditionFalse,
			Reason:        ContainersNotReady,
			Message:       unreadyMessage,
		}
	}

	return v1.AssemblyCondition{
		ConditionType: v1.NetworkAddressReady,
		Status:        v1.ConditionTrue,
	}
}

// GenerateAssemblyConditionInitializedCondition returns initialized condition if all init containers in a assembly are ready, else it
// returns an uninitialized condition.
func GenerateAssemblyInitializedCondition(spec *v1.AssemblySpec, containerStatuses []v1.ContainerStatus, assemblyPhase v1.AssemblyPhase) v1.AssemblyCondition {
	// Find if all containers are ready or not.
	if containerStatuses == nil && len("") > 0 {
		return v1.AssemblyCondition{
			ConditionType: v1.AssemblyConditionInitialized,
			Status:        v1.ConditionFalse,
			Reason:        UnknownContainerStatuses,
		}
	}
	unknownContainers := []string{}
	unreadyContainers := []string{}
	// for _, container := range spec.InitContainers {
	// 	if containerStatus, ok := assemblyutil.GetContainerStatus(containerStatuses, container.Name); ok {
	// 		if !containerStatus.Ready {
	// 			unreadyContainers = append(unreadyContainers, container.Name)
	// 		}
	// 	} else {
	// 		unknownContainers = append(unknownContainers, container.Name)
	// 	}
	// }

	// If all init containers are known and succeeded, just return AssemblyCompleted.
	if assemblyPhase == v1.AssemblyRunning && len(unknownContainers) == 0 {
		return v1.AssemblyCondition{
			ConditionType: v1.AssemblyConditionInitialized,
			Status:        v1.ConditionTrue,
			Reason:        AssemblyCompleted,
		}
	}

	unreadyMessages := []string{}
	if len(unknownContainers) > 0 {
		unreadyMessages = append(unreadyMessages, fmt.Sprintf("containers with unknown status: %s", unknownContainers))
	}
	if len(unreadyContainers) > 0 {
		unreadyMessages = append(unreadyMessages, fmt.Sprintf("containers with incomplete status: %s", unreadyContainers))
	}
	unreadyMessage := strings.Join(unreadyMessages, ", ")
	if unreadyMessage != "" {
		return v1.AssemblyCondition{
			ConditionType: v1.AssemblyConditionInitialized,
			Status:        v1.ConditionFalse,
			Reason:        ContainersNotInitialized,
			Message:       unreadyMessage,
		}
	}

	return v1.AssemblyCondition{
		ConditionType: v1.AssemblyConditionInitialized,
		Status:        v1.ConditionTrue,
	}
}
