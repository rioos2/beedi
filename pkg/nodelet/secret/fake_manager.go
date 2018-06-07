/* Copyright (c) 2018 Rio Advancement Inc. */

package secret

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

func (s *fakeManager) GetSecret(namespace, name string) (*v1.Secret, error) {
	return nil, nil
}

func (s *fakeManager) RegisterPod(pod *v1.Pod) {
}

func (s *fakeManager) UnregisterPod(pod *v1.Pod) {
}
