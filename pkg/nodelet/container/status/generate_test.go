/*
Copyright 2014 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package status

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

func TestGenerateAssemblyReadyCondition(t *testing.T) {
	tests := []struct {
		spec              *v1.AssemblySpec
		containerStatuses []v1.ContainerStatus
		assemblyPhase          v1.AssemblyPhase
		expected          v1.AssemblyCondition
	}{
		{
			spec:              nil,
			containerStatuses: nil,
			assemblyPhase:          v1.AssemblyRunning,
			expected:          getReadyCondition(false, UnknownContainerStatuses, ""),
		},
		{
			spec:              &v1.AssemblySpec{},
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:          v1.AssemblyRunning,
			expected:          getReadyCondition(true, "", ""),
		},
		{
			spec: &v1.AssemblySpec{
				Containers: []v1.Container{
					{Name: "1234"},
				},
			},
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:          v1.AssemblyRunning,
			expected:          getReadyCondition(false, ContainersNotReady, "containers with unknown status: [1234]"),
		},
		{
			spec: &v1.AssemblySpec{
				Containers: []v1.Container{
					{Name: "1234"},
					{Name: "5678"},
				},
			},
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
				getReadyStatus("5678"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected: getReadyCondition(true, "", ""),
		},
		{
			spec: &v1.AssemblySpec{
				Containers: []v1.Container{
					{Name: "1234"},
					{Name: "5678"},
				},
			},
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected: getReadyCondition(false, ContainersNotReady, "containers with unknown status: [5678]"),
		},
		{
			spec: &v1.AssemblySpec{
				Containers: []v1.Container{
					{Name: "1234"},
					{Name: "5678"},
				},
			},
			containerStatuses: []v1.ContainerStatus{
				getReadyStatus("1234"),
				getNotReadyStatus("5678"),
			},
			assemblyPhase: v1.AssemblyRunning,
			expected: getReadyCondition(false, ContainersNotReady, "containers with unready status: [5678]"),
		},
		{
			spec: &v1.AssemblySpec{
				Containers: []v1.Container{
					{Name: "1234"},
				},
			},
			containerStatuses: []v1.ContainerStatus{
				getNotReadyStatus("1234"),
			},
			assemblyPhase: v1.AssemblySucceeded,
			expected: getReadyCondition(false, AssemblyCompleted, ""),
		},
	}

	for i, test := range tests {
		condition := GenerateAssemblyReadyCondition(test.spec, test.containerStatuses, test.assemblyPhase)
		if !reflect.DeepEqual(condition, test.expected) {
			t.Errorf("On test case %v, expected:\n%+v\ngot\n%+v\n", i, test.expected, condition)
		}
	}
}

func TestGenerateAssemblyInitializedCondition(t *testing.T) {
	noInitContainer := &v1.AssemblySpec{}
	oneInitContainer := &v1.AssemblySpec{
		InitContainers: []v1.Container{
			{Name: "1234"},
		},
	}
	twoInitContainer := &v1.AssemblySpec{
		InitContainers: []v1.Container{
			{Name: "1234"},
			{Name: "5678"},
		},
	}
	tests := []struct {
		spec              *v1.AssemblySpec
		containerStatuses []v1.ContainerStatus
		assemblyPhase          v1.AssemblyPhase
		expected          v1.AssemblyCondition
	}{
		{
			spec:              twoInitContainer,
			containerStatuses: nil,
			assemblyPhase:          v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionFalse,
				Reason: UnknownContainerStatuses,
			},
		},
		{
			spec:              noInitContainer,
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:          v1.AssemblyRunning,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionTrue,
				Reason: "",
			},
		},
		{
			spec:              oneInitContainer,
			containerStatuses: []v1.ContainerStatus{},
			assemblyPhase:          v1.AssemblyRunning,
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
			assemblyPhase: v1.AssemblySucceeded,
			expected: v1.AssemblyCondition{
				Status: v1.ConditionTrue,
				Reason: AssemblyCompleted,
			},
		},
	}

	for _, test := range tests {
		test.expected.Type = v1.AssemblyInitialized
		condition := GenerateAssemblyInitializedCondition(test.spec, test.containerStatuses, test.assemblyPhase)
		assert.Equal(t, test.expected.Type, condition.Type)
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
		Type:    v1.AssemblyReady,
		Status:  status,
		Reason:  reason,
		Message: message,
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
