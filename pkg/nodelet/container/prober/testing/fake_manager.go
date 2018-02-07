/*Copyright (c) 2018 Rio Advancement Inc.*/

package testing

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type FakeManager struct{}

// Unused methods.
func (_ FakeManager) AddPod(_ *v1.Pod)        {}
func (_ FakeManager) RemovePod(_ *v1.Pod)     {}
func (_ FakeManager) CleanupPods(_ []*v1.Pod) {}
func (_ FakeManager) Start()                  {}

func (_ FakeManager) UpdatePodStatus(_ string, podStatus *v1.PodStatus) {
	for i := range podStatus.ContainerStatuses {
		podStatus.ContainerStatuses[i].Ready = true
	}
}
