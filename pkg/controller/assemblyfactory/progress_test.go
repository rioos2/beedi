/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/assemblyfactory/util"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

func newAssemblyFactoryStatus(replicas, updatedReplicas, availableReplicas int32) v1.AssemblyFactoryStatus {
	return v1.AssemblyFactoryStatus{
		Replicas:          replicas,
		UpdatedReplicas:   updatedReplicas,
		AvailableReplicas: availableReplicas,
	}
}

// assumes the retuned deployment is always observed - not needed to be tested here.
func currentAssemblyFactory(pds *int32, replicas, statusReplicas, updatedReplicas, availableReplicas int32, conditions []v1.AssemblyFactoryCondition) *v1.AssemblyFactory {
	d := &v1.AssemblyFactory{
		ObjectMeta: metav1.ObjectMeta{
			Name: "progress-test",
		},
		Replicas: replicas,
		Spec: v1.AssemblyFactorySpec{
			// ProgressDeadlineSeconds: pds,
			Strategy: v1.AssemblyFactoryStrategy{
				Type: v1.RecreateAssemblyFactoryStrategyType,
			},
		},
		Status: newAssemblyFactoryStatus(statusReplicas, updatedReplicas, availableReplicas),
	}
	d.Status.Conditions = conditions
	return d
}

func TestRequeueStuckAssemblyFactory(t *testing.T) {
	pds := int32(60)
	failed := []v1.AssemblyFactoryCondition{
		{
			Type:   v1.AssemblyFactoryProgressing,
			Status: v1.ConditionFalse,
			Reason: util.TimedOutReason,
		},
	}
	stuck := []v1.AssemblyFactoryCondition{
		{
			Type:           v1.AssemblyFactoryProgressing,
			Status:         v1.ConditionTrue,
			LastUpdateTime: metav1.Date(2017, 2, 15, 18, 49, 00, 00, time.UTC).String(),
		},
	}

	tests := []struct {
		name     string
		d        *v1.AssemblyFactory
		status   v1.AssemblyFactoryStatus
		nowFn    func() time.Time
		expected time.Duration
	}{
		{
			name:     "no progressDeadlineSeconds specified",
			d:        currentAssemblyFactory(nil, 4, 3, 3, 2, nil),
			status:   newAssemblyFactoryStatus(3, 3, 2),
			expected: time.Duration(-1),
		},
		{
			name:     "no progressing condition found",
			d:        currentAssemblyFactory(&pds, 4, 3, 3, 2, nil),
			status:   newAssemblyFactoryStatus(3, 3, 2),
			expected: time.Duration(-1),
		},
		{
			name:     "complete deployment does not need to be requeued",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 3, nil),
			status:   newAssemblyFactoryStatus(3, 3, 3),
			expected: time.Duration(-1),
		},
		{
			name:     "already failed deployment does not need to be requeued",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 0, failed),
			status:   newAssemblyFactoryStatus(3, 3, 0),
			expected: time.Duration(-1),
		},
		{
			name:     "stuck deployment - 30s",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 1, stuck),
			status:   newAssemblyFactoryStatus(3, 3, 1),
			nowFn:    func() time.Time { return metav1.Date(2017, 2, 15, 18, 49, 30, 00, time.UTC).Time },
			expected: 30 * time.Second,
		},
		{
			name:     "stuck deployment - 1s",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 1, stuck),
			status:   newAssemblyFactoryStatus(3, 3, 1),
			nowFn:    func() time.Time { return metav1.Date(2017, 2, 15, 18, 49, 59, 00, time.UTC).Time },
			expected: 1 * time.Second,
		},
		{
			name:     "failed deployment - less than a second => now",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 1, stuck),
			status:   newAssemblyFactoryStatus(3, 3, 1),
			nowFn:    func() time.Time { return metav1.Date(2017, 2, 15, 18, 49, 59, 1, time.UTC).Time },
			expected: time.Duration(0),
		},
		{
			name:     "failed deployment - now",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 1, stuck),
			status:   newAssemblyFactoryStatus(3, 3, 1),
			nowFn:    func() time.Time { return metav1.Date(2017, 2, 15, 18, 50, 00, 00, time.UTC).Time },
			expected: time.Duration(0),
		},
		{
			name:     "failed deployment - 1s after deadline",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 1, stuck),
			status:   newAssemblyFactoryStatus(3, 3, 1),
			nowFn:    func() time.Time { return metav1.Date(2017, 2, 15, 18, 50, 01, 00, time.UTC).Time },
			expected: time.Duration(0),
		},
		{
			name:     "failed deployment - 60s after deadline",
			d:        currentAssemblyFactory(&pds, 3, 3, 3, 1, stuck),
			status:   newAssemblyFactoryStatus(3, 3, 1),
			nowFn:    func() time.Time { return metav1.Date(2017, 2, 15, 18, 51, 00, 00, time.UTC).Time },
			expected: time.Duration(0),
		},
	}

	dc := &AssemblyFactoryController{
		queue: workqueue.NewNamedRateLimitingQueue(workqueue.DefaultControllerRateLimiter(), "doesnt-matter"),
	}
	dc.enqueueAssemblyFactory = dc.enqueue

	for _, test := range tests {
		if test.nowFn != nil {
			nowFn = test.nowFn
		}
		got := dc.requeueStuckAssemblyFactory(test.d, test.status)
		if got != test.expected {
			t.Errorf("%s: got duration: %v, expected duration: %v", test.name, got, test.expected)
		}
	}
}
