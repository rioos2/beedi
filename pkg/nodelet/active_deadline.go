/* Copyright (c) 2017 The RioCorp. */

package nodelet

import (
	"fmt"
	// "time"

	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/status"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
	reason  = "DeadlineExceeded"
	message = "Pod was active on the node longer than the specified deadline"
)

// activeDeadlineHandler knows how to enforce active deadlines on pods.
type activeDeadlineHandler struct {
	// the clock to use for deadline enforcement
	clock clock.Clock
	// the provider of pod status
	// podStatusProvider status.PodStatusProvider
	// the recorder to dispatch events when we identify a pod has exceeded active deadline
	recorder record.EventRecorder
}

// newActiveDeadlineHandler returns an active deadline handler that can enforce pod active deadline
func newActiveDeadlineHandler(
	// podStatusProvider status.PodStatusProvider,
	recorder record.EventRecorder,
	clock clock.Clock,
) (*activeDeadlineHandler, error) {

	// check for all required fields
	if clock == nil ||  recorder == nil { // podStatusProvider == nil ||
		return nil, fmt.Errorf("Required arguments must not be nil: %v, %v, %v", clock,  recorder) //podStatusProvider,
	}
	return &activeDeadlineHandler{
		clock:             clock,
		// podStatusProvider: podStatusProvider,
		recorder:          recorder,
	}, nil
}

// ShouldSync returns true if the pod is past its active deadline.
func (m *activeDeadlineHandler) ShouldSync(pod *v1.Pod) bool {
	return m.pastActiveDeadline(pod)
}

// ShouldEvict returns true if the pod is past its active deadline.
// It dispatches an event that the pod should be evicted if it is past its deadline.
func (m *activeDeadlineHandler) ShouldEvict(pod *v1.Pod) lifecycle.ShouldEvictResponse {
	if !m.pastActiveDeadline(pod) {
		return lifecycle.ShouldEvictResponse{Evict: false}
	}
	m.recorder.Eventf(pod, v1.EventTypeNormal, reason, message)
	return lifecycle.ShouldEvictResponse{Evict: true, Reason: reason, Message: message}
}

// pastActiveDeadline returns true if the pod has been active for more than its ActiveDeadlineSeconds
func (m *activeDeadlineHandler) pastActiveDeadline(pod *v1.Pod) bool {
	// // no active deadline was specified
	// if pod.Spec.ActiveDeadlineSeconds == nil {
	// 	return false
	// }
	// // // get the latest status to determine if it was started
	// // podStatus, ok := m.podStatusProvider.GetPodStatus(pod.UID)
	// // if !ok {
	// // 	podStatus = pod.Status
	// // }
	//
	// // we have no start time so just return
	// if podStatus.StartTime.IsZero() {
	// 	return false
	// }
	// // determine if the deadline was exceeded
	// start := podStatus.StartTime.Time
	// duration := m.clock.Since(start)
	// allowedDuration := time.Duration(*pod.Spec.ActiveDeadlineSeconds) * time.Second
	// return duration >= allowedDuration
	return true
}
