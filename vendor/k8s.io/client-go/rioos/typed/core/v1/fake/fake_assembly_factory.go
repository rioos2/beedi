/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fake

import (
	v1 "k8s.io/api/core/v1"
	meta_v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	labels "k8s.io/apimachinery/pkg/labels"
	schema "k8s.io/apimachinery/pkg/runtime/schema"
	types "k8s.io/apimachinery/pkg/types"
	watch "k8s.io/apimachinery/pkg/watch"
	testing "k8s.io/client-go/testing"
)

// FakeAssemblyFactorys implements AssemblyFactoryInterface
type FakeAssemblyFactorys struct {
	Fake *FakeCoreV1
}

var assemblyfactorysResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "assemblyfactorys"}

var assemblyfactorysKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "AssemblyFactory"}

func (c *FakeAssemblyFactorys) Create(assemblyfactory *v1.AssemblyFactory) (result *v1.AssemblyFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(assemblyfactorysResource, assemblyfactory), &v1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyFactory), err
}

func (c *FakeAssemblyFactorys) Update(assemblyfactory *v1.AssemblyFactory) (result *v1.AssemblyFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(assemblyfactorysResource, assemblyfactory), &v1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyFactory), err
}

func (c *FakeAssemblyFactorys) UpdateStatus(assemblyfactory *v1.AssemblyFactory) (*v1.AssemblyFactory, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(assemblyfactorysResource, "status", assemblyfactory), &v1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyFactory), err
}

func (c *FakeAssemblyFactorys) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(assemblyfactorysResource, name), &v1.AssemblyFactory{})
	return err
}

func (c *FakeAssemblyFactorys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(assemblyfactorysResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.AssemblyFactoryList{})
	return err
}

func (c *FakeAssemblyFactorys) Get(name string, options meta_v1.GetOptions) (result *v1.AssemblyFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(assemblyfactorysResource, name), &v1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyFactory), err
}

func (c *FakeAssemblyFactorys) List(opts meta_v1.ListOptions) (result *v1.AssemblyFactoryList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(assemblyfactorysResource, assemblyfactorysKind, opts), &v1.AssemblyFactoryList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.AssemblyFactoryList{}
	for _, item := range obj.(*v1.AssemblyFactoryList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested assemblyfactorys.
func (c *FakeAssemblyFactorys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(assemblyfactorysResource, opts))
}

// Patch applies the patch and returns the patched assemblyfactory.
func (c *FakeAssemblyFactorys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.AssemblyFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(assemblyfactorysResource, name, data, subresources...), &v1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyFactory), err
}
