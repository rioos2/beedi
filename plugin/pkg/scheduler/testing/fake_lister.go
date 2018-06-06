// Copyright (c) 2018 Rio Advancement Inc.

package testing

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	. "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

var _ NodeLister = &FakeNodeLister{}

// FakeNodeLister implements NodeLister on a []string for test purposes.
type FakeNodeLister []*v1.Node

// List returns nodes as a []string.
func (f FakeNodeLister) List() ([]*v1.Node, error) {
	return f, nil
}

var _ AssemblyLister = &FakeAssemblyLister{}

// FakeAssemblyLister implements AssemblyLister on an []v1.Assemblys for test purposes.
type FakeAssemblyLister []*v1.Assembly

// List returns []*v1.Assembly matching a query.
func (f FakeAssemblyLister) List(s labels.Selector, _ interface{}) (interface{}, error) {
	selected := make([]*v1.Assembly, 0)
	for _, assembly := range f {
		if s.Matches(labels.Set(assembly.Labels)) {
			selected = append(selected, assembly)
		}
	}
	return selected, nil
}

var _ ServiceLister = &FakeServiceLister{}

// FakeServiceLister implements ServiceLister on []v1.Service for test purposes.
type FakeServiceLister []*v1.Service

// List returns v1.ServiceList, the list of all services.
func (f FakeServiceLister) List(labels.Selector) ([]*v1.Service, error) {
	return f, nil
}

var _ ControllerLister = &FakeControllerLister{}

// FakeControllerLister implements ControllerLister on []v1.ReplicationController for test purposes.
type FakeControllerLister []*v1.ReplicationController

// List returns []v1.ReplicationController, the list of all ReplicationControllers.
func (f FakeControllerLister) List(labels.Selector) ([]*v1.ReplicationController, error) {
	return f, nil
}
