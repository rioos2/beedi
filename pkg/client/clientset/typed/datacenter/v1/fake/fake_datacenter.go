// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeDatacenters implements DatacenterInterface
type FakeDatacenters struct {
	Fake *FakeDatacenterV1
}

var datacentersResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "datacenters"}

var datacentersKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Datacenter"}

func (c *FakeDatacenters) Create(datacenter *v1.Datacenter) (result *v1.Datacenter, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(datacentersResource, datacenter), &v1.Datacenter{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Datacenter), err
}

func (c *FakeDatacenters) Update(datacenter *v1.Datacenter) (result *v1.Datacenter, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(datacentersResource, datacenter), &v1.Datacenter{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Datacenter), err
}

func (c *FakeDatacenters) UpdateStatus(datacenter *v1.Datacenter) (result *v1.Datacenter, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(datacentersResource, datacenter), &v1.Datacenter{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Datacenter), err
}

func (c *FakeDatacenters) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(datacentersResource, name), &v1.Datacenter{})
	return err
}

func (c *FakeDatacenters) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(datacentersResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.DatacenterList{})
	return err
}

func (c *FakeDatacenters) Get(name string, options meta_v1.GetOptions) (result *v1.Datacenter, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(datacentersResource, name), &v1.Datacenter{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Datacenter), err
}

func (c *FakeDatacenters) List(opts meta_v1.ListOptions) (result *v1.DatacenterList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(datacentersResource, datacentersKind, opts), &v1.DatacenterList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.DatacenterList{}
	for _, item := range obj.(*v1.DatacenterList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested datacenters.
func (c *FakeDatacenters) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(datacentersResource, opts))
}

// Patch applies the patch and returns the patched datacenter.
func (c *FakeDatacenters) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Datacenter, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(datacentersResource, name, data, subresources...), &v1.Datacenter{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Datacenter), err
}
