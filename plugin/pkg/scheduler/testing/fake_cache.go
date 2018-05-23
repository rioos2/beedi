// Copyright (c) 2018 Rio Advancement Inc.

package testing

import (
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// FakeCache is used for testing
type FakeCache struct {
	AssumeFunc        func(*v1.Assembly)
	AssumeServiceFunc func(*v1.Service)
	AssumeBuildFunc   func(*buildapi.Build)
}

func (f *FakeCache) AssumeAssembly(assembly *v1.Assembly) error {
	f.AssumeFunc(assembly)
	return nil
}

func (f *FakeCache) AssumeService(service *v1.Service) error {
	f.AssumeServiceFunc(service)
	return nil
}

func (f *FakeCache) AssumeBuild(build *buildapi.Build) error {
	f.AssumeBuildFunc(build)
	return nil
}

func (f *FakeCache) FinishAssemblyBinding(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) ForgetAssembly(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) AddAssembly(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) UpdateAssembly(oldAssembly, newAssembly *v1.Assembly) error { return nil }

func (f *FakeCache) RemoveAssembly(assembly *v1.Assembly) error { return nil }

// service methods

func (f *FakeCache) FinishServiceBinding(service *v1.Service) error { return nil }

func (f *FakeCache) ForgetService(service *v1.Service) error { return nil }

func (f *FakeCache) AddService(service *v1.Service) error { return nil }

func (f *FakeCache) UpdateService(oldservice, newservice *v1.Service) error { return nil }

func (f *FakeCache) RemoveService(service *v1.Service) error { return nil }

func (f *FakeCache) AddNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (f *FakeCache) RemoveNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNodeIdToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}

func (f *FakeCache) ListAssembly(s labels.Selector) ([]*v1.Assembly, error) { return nil, nil }

func (f *FakeCache) ListService(s labels.Selector) ([]*v1.Service, error) { return nil, nil }

func (f *FakeCache) AddBuild(build *buildapi.Build) error { return nil }

func (f *FakeCache) FinishBuildBinding(build *buildapi.Build) error { return nil }

func (f *FakeCache) ForgetBuild(build *buildapi.Build) error { return nil }

func (f *FakeCache) RemoveBuild(build *buildapi.Build) error { return nil }

func (f *FakeCache) UpdateBuild(oldBuild, newBuild *buildapi.Build) error { return nil }
