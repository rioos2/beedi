// Copyright (c) 2018 Rio Advancement Inc.

package testing

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// AssemblysToCache is used for testing
type AssemblysToCache []*v1.Assembly

func (p AssemblysToCache) AssumeAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) ForgetAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) AddAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) UpdateAssembly(oldAssembly, newAssembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) RemoveAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) ForgetService(assembly *v1.Service) error { return nil }

func (p AssemblysToCache) AddService(assembly *v1.Service) error { return nil }

func (p AssemblysToCache) UpdateService(oldAssembly, newAssembly *v1.Service) error { return nil }

func (p AssemblysToCache) RemoveService(assembly *v1.Service) error { return nil }

func (p AssemblysToCache) AddNode(node *v1.Node) error { return nil }

func (p AssemblysToCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (p AssemblysToCache) RemoveNode(node *v1.Node) error { return nil }

func (p AssemblysToCache) UpdateNodeIdToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}

func (p AssemblysToCache) List(s labels.Selector) (selected []*v1.Assembly, err error) {
	for _, assembly := range p {
		if s.Matches(labels.Set(assembly.Labels)) {
			selected = append(selected, assembly)
		}
	}
	return selected, nil
}
