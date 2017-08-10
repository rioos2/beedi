// Copyright (c) 2017 RioCorp Inc.

package algorithm

import (
	"testing"

	"k8s.io/api/core/v1"
)

// Some functions used by multiple scheduler tests.

type schedulerTester struct {
	t          *testing.T
	scheduler  ScheduleAlgorithm
	nodeLister NodeLister
}

// Call if you know exactly where pod should get scheduled.
func (st *schedulerTester) expectSchedule(pod *v1.Pod, expected string) {
	actual, err := st.scheduler.Schedule(pod, st.nodeLister)
	if err != nil {
		st.t.Errorf("Unexpected error %v\nTried to schedule: %#v", err, pod)
		return
	}
	if actual != expected {
		st.t.Errorf("Unexpected scheduling value: %v, expected %v", actual, expected)
	}
}

// Call if you can't predict where pod will be scheduled.
func (st *schedulerTester) expectSuccess(pod *v1.Pod) {
	_, err := st.scheduler.Schedule(pod, st.nodeLister)
	if err != nil {
		st.t.Errorf("Unexpected error %v\nTried to schedule: %#v", err, pod)
		return
	}
}

// Call if pod should *not* schedule.
func (st *schedulerTester) expectFailure(pod *v1.Pod) {
	_, err := st.scheduler.Schedule(pod, st.nodeLister)
	if err == nil {
		st.t.Error("Unexpected non-error")
	}
}
