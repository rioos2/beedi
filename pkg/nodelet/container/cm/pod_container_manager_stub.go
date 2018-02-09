/*Copyright (c) 2018 Rio Advancement Inc.*/

package cm

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type podContainerManagerStub struct {
}

var _ PodContainerManager = &podContainerManagerStub{}

func (m *podContainerManagerStub) Exists(_ *v1.Pod) bool {
	return true
}

func (m *podContainerManagerStub) EnsureExists(_ *v1.Pod) error {
	return nil
}

func (m *podContainerManagerStub) GetPodContainerName(_ *v1.Pod) (CgroupName, string) {
	return "", ""
}

func (m *podContainerManagerStub) Destroy(_ CgroupName) error {
	return nil
}

func (m *podContainerManagerStub) ReduceCPULimits(_ CgroupName) error {
	return nil
}

func (m *podContainerManagerStub) GetAllPodsFromCgroups() (map[string]CgroupName, error) {
	return nil, nil
}
