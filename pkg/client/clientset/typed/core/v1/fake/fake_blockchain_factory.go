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

// FakeBlockChainFactorys implements BlockChainFactoryInterface
type FakeBlockChainFactorys struct {
	Fake *FakeCoreV1
}

var blockchainfactorysResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "blockchainfactorys"}

var blockchainfactorysKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "BlockChainFactory"}

func (c *FakeBlockChainFactorys) Create(blockchainfactory *v1.BlockChainFactory) (result *v1.BlockChainFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(blockchainfactorysResource, blockchainfactory), &v1.BlockChainFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BlockChainFactory), err
}

func (c *FakeBlockChainFactorys) Update(blockchainfactory *v1.BlockChainFactory) (result *v1.BlockChainFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(blockchainfactorysResource, blockchainfactory), &v1.BlockChainFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BlockChainFactory), err
}

func (c *FakeBlockChainFactorys) UpdateStatus(blockchainfactory *v1.BlockChainFactory) (*v1.BlockChainFactory, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(blockchainfactorysResource, "status", blockchainfactory), &v1.BlockChainFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BlockChainFactory), err
}

func (c *FakeBlockChainFactorys) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(blockchainfactorysResource, name), &v1.BlockChainFactory{})
	return err
}

func (c *FakeBlockChainFactorys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(blockchainfactorysResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.BlockChainFactoryList{})
	return err
}

func (c *FakeBlockChainFactorys) Get(name string, options meta_v1.GetOptions) (result *v1.BlockChainFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(blockchainfactorysResource, name), &v1.BlockChainFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BlockChainFactory), err
}

func (c *FakeBlockChainFactorys) List(opts meta_v1.ListOptions) (result *v1.BlockChainFactoryList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(blockchainfactorysResource, blockchainfactorysKind, opts), &v1.BlockChainFactoryList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.BlockChainFactoryList{}
	for _, item := range obj.(*v1.BlockChainFactoryList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeBlockChainFactorys) Describe(id string) (result *v1.AssemblyList, err error) {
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

// Watch returns a watch.Interface that watches the requested blockchainfactorys.
func (c *FakeBlockChainFactorys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(blockchainfactorysResource, opts))
}

// Patch applies the patch and returns the patched blockchainfactory.
func (c *FakeBlockChainFactorys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.BlockChainFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(blockchainfactorysResource, name, data, subresources...), &v1.BlockChainFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BlockChainFactory), err
}
