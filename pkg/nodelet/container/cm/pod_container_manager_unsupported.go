// +build !linux

/*Copyright (c) 2018 Rio Advancement Inc.*/

package cm

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type unsupportedPodContainerManager struct {
}

var _ PodContainerManager = &unsupportedPodContainerManager{}

func (m *unsupportedPodContainerManager) Exists(_ *v1.Pod) bool {
	return true
}

func (m *unsupportedPodContainerManager) EnsureExists(_ *v1.Pod) error {
	return nil
}

func (m *unsupportedPodContainerManager) GetPodContainerName(_ *v1.Pod) (CgroupName, string) {
	return "", ""
}

func (m *unsupportedPodContainerManager) ReduceCPULimits(_ CgroupName) error {
	return nil
}

func (m *unsupportedPodContainerManager) GetAllPodsFromCgroups() (map[string]CgroupName, error) {
	return nil, nil
}

func (m *unsupportedPodContainerManager) Destroy(name CgroupName) error {
	return nil
}
