// Copyright (c) 2018 Rio Advancement Inc.

package algorithm

//
// import (
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
// )
//
// // Some functions used by multiple scheduler tests.
//
// type schedulerTester struct {
// 	t          *testing.T
// 	scheduler  ScheduleAlgorithm
// 	nodeLister NodeLister
// }
//
// // Call if you know exactly where assembly should get scheduled.
// func (st *schedulerTester) expectSchedule(assembly *v1.Assembly, expected string) {
// 	actual, err := st.scheduler.Schedule(assembly, st.nodeLister)
// 	if err != nil {
// 		st.t.Errorf("Unexpected error %v\nTried to schedule: %#v", err, assembly)
// 		return
// 	}
// 	if actual != expected {
// 		st.t.Errorf("Unexpected scheduling value: %v, expected %v", actual, expected)
// 	}
// }
//
// // Call if you can't predict where assembly will be scheduled.
// func (st *schedulerTester) expectSuccess(assembly *v1.Assembly) {
// 	_, err := st.scheduler.Schedule(assembly, st.nodeLister)
// 	if err != nil {
// 		st.t.Errorf("Unexpected error %v\nTried to schedule: %#v", err, assembly)
// 		return
// 	}
// }
//
// // Call if assembly should *not* schedule.
// func (st *schedulerTester) expectFailure(assembly *v1.Assembly) {
// 	_, err := st.scheduler.Schedule(assembly, st.nodeLister)
// 	if err == nil {
// 		st.t.Error("Unexpected non-error")
// 	}
// }
