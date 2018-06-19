/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package settingmap

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// fakeManager implements Manager interface for testing purposes.
// simple operations to apiserver.
type fakeManager struct {
}

func NewFakeManager() Manager {
	return &fakeManager{}
}

func (s *fakeManager) GetSettingMap(namespace, name string) (*v1.SettingMap, error) {
	return nil, nil
}

func (s *fakeManager) RegisterPod(pod *v1.Pod) {
}

func (s *fakeManager) UnregisterPod(pod *v1.Pod) {
}
