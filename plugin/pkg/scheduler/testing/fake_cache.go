// Copyright (c) 2017 RioCorp Inc.

package testing

import (
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// FakeCache is used for testing
type FakeCache struct {
	AssumeFunc func(*v1.Pod)
}

func (f *FakeCache) AssumePod(pod *v1.Pod) error {
	f.AssumeFunc(pod)
	return nil
}

func (f *FakeCache) FinishBinding(pod *v1.Pod) error { return nil }

func (f *FakeCache) ForgetPod(pod *v1.Pod) error { return nil }

func (f *FakeCache) AddPod(pod *v1.Pod) error { return nil }

func (f *FakeCache) UpdatePod(oldPod, newPod *v1.Pod) error { return nil }

func (f *FakeCache) RemovePod(pod *v1.Pod) error { return nil }

func (f *FakeCache) AddNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (f *FakeCache) RemoveNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNodeNameToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}

func (f *FakeCache) List(s labels.Selector) ([]*v1.Pod, error) { return nil, nil }
