/*
Copyright 2017 The Kubernetes Authors.

*/

// If you make changes to this file, you should also make the corresponding change in ReplicationController.

package assemblyfactory

import (
	"fmt"
	"reflect"
	"testing"

	"gitlab.com/rioos/beedi/rio.io/api/core/v1"
	extensions "gitlab.com/rioos/beedi/rio.io/api/extensions/v1beta1"
)

func TestCalculateStatus(t *testing.T) {
	labelMap := map[string]string{"name": "foo"}
	fullLabelMap := map[string]string{"name": "foo", "type": "production"}
	notFullyLabelledRS := newAssemblyFactory(1, labelMap)
	// Set replica num to 2 for status condition testing (diff < 0, diff > 0)
	fullyLabelledRS := newAssemblyFactory(2, fullLabelMap)
	longMinReadySecondsRS := newAssemblyFactory(1, fullLabelMap)
	longMinReadySecondsRS.Spec.MinReadySeconds = 3600

	rsStatusTests := []struct {
		name                          string
		replicaset                    *corev1.AssemblyFactory
		filteredAssemblys             []*v1.Assembly
		expectedAssemblyFactoryStatus corev1.AssemblyFactoryStatus
	}{
		{
			"1 fully labelled assembly",
			fullyLabelledRS,
			[]*v1.Assembly{
				newAssembly("assembly1", fullyLabelledRS, v1.AssemblyRunning, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             1,
				FullyLabeledReplicas: 1,
				ReadyReplicas:        1,
				AvailableReplicas:    1,
			},
		},
		{
			"1 not fully labelled assembly",
			notFullyLabelledRS,
			[]*v1.Assembly{
				newAssembly("assembly1", notFullyLabelledRS, v1.AssemblyRunning, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             1,
				FullyLabeledReplicas: 0,
				ReadyReplicas:        1,
				AvailableReplicas:    1,
			},
		},
		{
			"2 fully labelled assemblys",
			fullyLabelledRS,
			[]*v1.Assembly{
				newAssembly("assembly1", fullyLabelledRS, v1.AssemblyRunning, nil, true),
				newAssembly("assembly2", fullyLabelledRS, v1.AssemblyRunning, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             2,
				FullyLabeledReplicas: 2,
				ReadyReplicas:        2,
				AvailableReplicas:    2,
			},
		},
		{
			"2 not fully labelled assemblys",
			notFullyLabelledRS,
			[]*v1.Assembly{
				newAssembly("assembly1", notFullyLabelledRS, v1.AssemblyRunning, nil, true),
				newAssembly("assembly2", notFullyLabelledRS, v1.AssemblyRunning, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             2,
				FullyLabeledReplicas: 0,
				ReadyReplicas:        2,
				AvailableReplicas:    2,
			},
		},
		{
			"1 fully labelled assembly, 1 not fully labelled assembly",
			notFullyLabelledRS,
			[]*v1.Assembly{
				newAssembly("assembly1", notFullyLabelledRS, v1.AssemblyRunning, nil, true),
				newAssembly("assembly2", fullyLabelledRS, v1.AssemblyRunning, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             2,
				FullyLabeledReplicas: 1,
				ReadyReplicas:        2,
				AvailableReplicas:    2,
			},
		},
		{
			"1 non-ready assembly",
			fullyLabelledRS,
			[]*v1.Assembly{
				newAssembly("assembly1", fullyLabelledRS, v1.AssemblyPending, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             1,
				FullyLabeledReplicas: 1,
				ReadyReplicas:        0,
				AvailableReplicas:    0,
			},
		},
		{
			"1 ready but non-available assembly",
			longMinReadySecondsRS,
			[]*v1.Assembly{
				newAssembly("assembly1", longMinReadySecondsRS, v1.AssemblyRunning, nil, true),
			},
			corev1.AssemblyFactoryStatus{
				Replicas:             1,
				FullyLabeledReplicas: 1,
				ReadyReplicas:        1,
				AvailableReplicas:    0,
			},
		},
	}

	for _, test := range rsStatusTests {
		replicaSetStatus := calculateStatus(test.replicaset, test.filteredAssemblys, nil)
		if !reflect.DeepEqual(replicaSetStatus, test.expectedAssemblyFactoryStatus) {
			t.Errorf("%s: unexpected replicaset status: expected %v, got %v", test.name, test.expectedAssemblyFactoryStatus, replicaSetStatus)
		}
	}
}

func TestCalculateStatusConditions(t *testing.T) {
	labelMap := map[string]string{"name": "foo"}
	rs := newAssemblyFactory(2, labelMap)
	replicaFailureRS := newAssemblyFactory(10, labelMap)
	replicaFailureRS.Status.Conditions = []corev1.AssemblyFactoryCondition{
		{
			Type:   corev1.AssemblyFactoryReplicaFailure,
			Status: v1.ConditionTrue,
		},
	}

	rsStatusConditionTests := []struct {
		name                              string
		replicaset                        *corev1.AssemblyFactory
		filteredAssemblys                 []*v1.Assembly
		manageReplicasErr                 error
		expectedAssemblyFactoryConditions []corev1.AssemblyFactoryCondition
	}{

		{
			"manageReplicasErr != nil && failureCond == nil, diff < 0",
			rs,
			[]*v1.Assembly{
				newAssembly("assembly1", rs, v1.AssemblyRunning, nil, true),
			},
			fmt.Errorf("fake manageReplicasErr"),
			[]corev1.AssemblyFactoryCondition{
				{
					Type:    corev1.AssemblyFactoryReplicaFailure,
					Status:  v1.ConditionTrue,
					Reason:  "FailedCreate",
					Message: "fake manageReplicasErr",
				},
			},
		},
		{
			"manageReplicasErr != nil && failureCond == nil, diff > 0",
			rs,
			[]*v1.Assembly{
				newAssembly("assembly1", rs, v1.AssemblyRunning, nil, true),
				newAssembly("assembly2", rs, v1.AssemblyRunning, nil, true),
				newAssembly("assembly3", rs, v1.AssemblyRunning, nil, true),
			},
			fmt.Errorf("fake manageReplicasErr"),
			[]corev1.AssemblyFactoryCondition{
				{
					Type:    corev1.AssemblyFactoryReplicaFailure,
					Status:  v1.ConditionTrue,
					Reason:  "FailedDelete",
					Message: "fake manageReplicasErr",
				},
			},
		},
		{
			"manageReplicasErr == nil && failureCond != nil",
			replicaFailureRS,
			[]*v1.Assembly{
				newAssembly("assembly1", replicaFailureRS, v1.AssemblyRunning, nil, true),
			},
			nil,
			nil,
		},
		{
			"manageReplicasErr != nil && failureCond != nil",
			replicaFailureRS,
			[]*v1.Assembly{
				newAssembly("assembly1", replicaFailureRS, v1.AssemblyRunning, nil, true),
			},
			fmt.Errorf("fake manageReplicasErr"),
			[]corev1.AssemblyFactoryCondition{
				{
					Type:   corev1.AssemblyFactoryReplicaFailure,
					Status: v1.ConditionTrue,
				},
			},
		},
		{
			"manageReplicasErr == nil && failureCond == nil",
			rs,
			[]*v1.Assembly{
				newAssembly("assembly1", rs, v1.AssemblyRunning, nil, true),
			},
			nil,
			nil,
		},
	}

	for _, test := range rsStatusConditionTests {
		replicaSetStatus := calculateStatus(test.replicaset, test.filteredAssemblys, test.manageReplicasErr)
		// all test cases have at most 1 status condition
		if len(replicaSetStatus.Conditions) > 0 {
			test.expectedAssemblyFactoryConditions[0].LastTransitionTime = replicaSetStatus.Conditions[0].LastTransitionTime
		}
		if !reflect.DeepEqual(replicaSetStatus.Conditions, test.expectedAssemblyFactoryConditions) {
			t.Errorf("%s: unexpected replicaset status: expected %v, got %v", test.name, test.expectedAssemblyFactoryConditions, replicaSetStatus.Conditions)
		}
	}
}
