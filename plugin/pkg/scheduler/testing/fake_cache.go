// Copyright (c) 2018 Rio Advancement Inc.

package testing

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// FakeCache is used for testing
type FakeCache struct {
	AssumeFunc func(interface{})
}

func (f *FakeCache) Assume(obj interface{}) error {
	f.AssumeFunc(obj)
	return nil
}

func (f *FakeCache) Run() {
}

func (f *FakeCache) FinishBinding(assembly interface{}) error { return nil }

func (f *FakeCache) Forget(assembly interface{}) error { return nil }

func (f *FakeCache) Add(assembly interface{}) error { return nil }

func (f *FakeCache) List(s labels.Selector, assembly interface{}) (interface{}, error) {
	return nil, nil
}

func (f *FakeCache) Update(oldAssembly, newAssembly interface{}) error { return nil }

func (f *FakeCache) Remove(assembly interface{}) error { return nil }

func (f *FakeCache) AddNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (f *FakeCache) RemoveNode(node *v1.Node) error { return nil }

func (f *FakeCache) ListNode() map[string]*schedulercache.NodeInfo {
	return make(map[string]*schedulercache.NodeInfo, 0)
}

func (f *FakeCache) UpdateNodeIdToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}
