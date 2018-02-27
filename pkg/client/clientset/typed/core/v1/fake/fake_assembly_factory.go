// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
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

func (c *FakeAssemblyFactorys) Describe(id string) (result *v1.AssemblyList, err error) {
	list := &v1.AssemblyList{
		Items: []v1.Assembly{
			{
				Id: "A001",
				Spec: &v1.AssemblySpec{
					Endpoints: v1.Endpoints{
						Subsets: v1.EndpointSubset{
							Addresses:     []v1.EndpointAddress{{Name: nv1.NetworkPrivateIPv4, IP: "1.1.1.7", ProtocolVersion: "v4", MacAddress: "00:0a:95:9d:68:14"}},
							EndpointPorts: []v1.EndpointPort{{Port: "8888", Protocol: "http"}},
						},
					},
				},
			},
			{
				Id: "A002",
				Spec: &v1.AssemblySpec{
					Endpoints: v1.Endpoints{
						Subsets: v1.EndpointSubset{
							Addresses:     []v1.EndpointAddress{{Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:7", ProtocolVersion: "v6", MacAddress: "00:0a:95:9d:68:14"}},
							EndpointPorts: []v1.EndpointPort{{Port: "1111", Protocol: "http"}},
						},
					},
				},
			},
		},
	}
	return list, nil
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
