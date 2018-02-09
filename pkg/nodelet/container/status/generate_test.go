/* Copyright (c) 2018 Rio Advancement Inc. */

package status

/*
import (
	"github.com/stretchr/testify/assert"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"reflect"
	"testing"
)

func TestGenerateAssemblyReadyCondition(t *testing.T) {
	tests := []struct {
		spec              *v1.AssemblySpec
		containerStatuses []v1.ContainerStatus
		assemblyPhase     v1.AssemblyPhase
		expected          v1.AssemblyCondition
	}{
		{
			spec:              nil,
			containerStatuses: nil,
			assemblyPhase:     v1.AssemblyRunning,
			expected:          getReadyCondition(false, UnknownContainerStatuses, ""),
		},
		{
			spec:              &v1.AssemblySpec{},
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:     v1.AssemblyRunning,
			expected:          getReadyCondition(true, "", ""),
		},
		{
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:     v1.AssemblyRunning,
			expected:          getReadyCondition(false, ContainersNotReady, "containers with unknown status: [1234]"),
		},
		{
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
				getReadyStatus("5678"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected:      getReadyCondition(true, "", ""),
		},
		{
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected:      getReadyCondition(false, ContainersNotReady, "containers with unknown status: [5678]"),
		},
		{
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
				getNotReadyStatus("5678"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected:      getReadyCondition(false, ContainersNotReady, "containers with unready status: [5678]"),
		},
		{
			containerStatuses: []v1.ContainerStatus{
				getNotReadyStatus("1234"),
			},
			assemblyPhase: v1.AssemblyBooting
			expected:      getReadyCondition(false, AssemblyCompleted, ""),
		},
	}

	for i, test := range tests {
		condition := GenerateAssemblyReadyCondition(test.spec, test.containerStatuses, test.assemblyPhase)
		if !reflect.DeepEqual(condition, test.expected) {
			t.Errorf("On test case %v, expected:\n %v \n got \n %v \n", i, test.expected, condition)
		}
	}
}

func TestGenerateAssemblyInitializedCondition(t *testing.T) {
	noInitContainer := &v1.AssemblySpec{}
	oneInitContainer := &v1.AssemblySpec{}
	twoInitContainer := &v1.AssemblySpec{}
	tests := []struct {
		spec              *v1.AssemblySpec
		containerStatuses []v1.ContainerStatus
		assemblyPhase     v1.AssemblyPhase
		expected          v1.AssemblyCondition
	}{
		{
			spec:              twoInitContainer,
			containerStatuses: nil,
			assemblyPhase:     v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionFalse,
				Reason: UnknownContainerStatuses,
			},
		},
		{
			spec:              noInitContainer,
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:     v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionTrue,
				Reason: "",
			},
		},
		{
			spec:              oneInitContainer,
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:     v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionFalse,
				Reason: ContainersNotInitialized,
			},
		},
		{
			spec: twoInitContainer,
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
				getReadyStatus("5678"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionTrue,
				Reason: "",
			},
		},
		{
			spec: twoInitContainer,
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionFalse,
				Reason: ContainersNotInitialized,
			},
		},
		{
			spec: twoInitContainer,
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
				getNotReadyStatus("5678"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionFalse,
				Reason: ContainersNotInitialized,
			},
		},
		{
			spec: oneInitContainer,
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
			},
			assemblyPhase: v1.AssemblyBooting,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionTrue,
				Reason: AssemblyCompleted,
			},
		},
	}

	for _, test := range tests {
		test.expected.ConditionType = v1.AssemblyConditionInitialized
		condition := GenerateAssemblyInitializedCondition(test.spec, test.containerStatuses, test.assemblyPhase)
		assert.Equal(t, test.expected.ConditionType, condition.ConditionType)
		assert.Equal(t, test.expected.Status, condition.Status)
		assert.Equal(t, test.expected.Reason, condition.Reason)

	}
}

func getReadyCondition(ready bool, reason, message string) v1.AssemblyCondition {
	status := v1.ConditionFalse
	if ready {
		status = v1.ConditionTrue
	}
	return v1.AssemblyCondition{
		ConditionType: v1.NetworkAddressReady,
		Status:        status,
		Reason:        reason,
		Message:       message,
	}
}

func getReadyStatus(cName string) v1.ContainerStatus {
	return v1.ContainerStatus{
		Name:  cName,
		Ready: true,
	}
}

func getNotReadyStatus(cName string) v1.ContainerStatus {
	return v1.ContainerStatus{
		Name:  cName,
		Ready: false,
	}
}
*/
