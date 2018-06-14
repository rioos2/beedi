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

// FakeStacksFactorys implements StacksFactoryInterface
type FakeStacksFactorys struct {
	Fake *FakeCoreV1
}

var stacksfactorysResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "stacksfactorys"}

var stacksfactorysKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "StacksFactory"}

func (c *FakeStacksFactorys) Create(stacksfactory *v1.StacksFactory) (result *v1.StacksFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(stacksfactorysResource, stacksfactory), &v1.StacksFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StacksFactory), err
}

func (c *FakeStacksFactorys) Update(stacksfactory *v1.StacksFactory) (result *v1.StacksFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(stacksfactorysResource, stacksfactory), &v1.StacksFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StacksFactory), err
}

func (c *FakeStacksFactorys) UpdateStatus(stacksfactory *v1.StacksFactory) (*v1.StacksFactory, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(stacksfactorysResource, "status", stacksfactory), &v1.StacksFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StacksFactory), err
}

func (c *FakeStacksFactorys) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(stacksfactorysResource, name), &v1.StacksFactory{})
	return err
}

func (c *FakeStacksFactorys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(stacksfactorysResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.StacksFactoryList{})
	return err
}

func (c *FakeStacksFactorys) Get(name string, options meta_v1.GetOptions) (result *v1.StacksFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(stacksfactorysResource, name), &v1.StacksFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StacksFactory), err
}

func (c *FakeStacksFactorys) List(opts meta_v1.ListOptions) (result *v1.StacksFactoryList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(stacksfactorysResource, stacksfactorysKind, opts), &v1.StacksFactoryList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.StacksFactoryList{}
	for _, item := range obj.(*v1.StacksFactoryList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeStacksFactorys) Describe(id string) (result *v1.AssemblyList, err error) {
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

// Watch returns a watch.Interface that watches the requested stacksfactorys.
func (c *FakeStacksFactorys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(stacksfactorysResource, opts))
}

// Patch applies the patch and returns the patched stacksfactory.
func (c *FakeStacksFactorys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.StacksFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(stacksfactorysResource, name, data, subresources...), &v1.StacksFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StacksFactory), err
}
