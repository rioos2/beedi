// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakePlans implements PlanInterface
type FakePlans struct {
	Fake *FakeCoreV1
}

var plansResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "plans"}

var plansKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Plan"}

func (c *FakePlans) Create(plan *v1.PlanFactory) (result *v1.PlanFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(plansResource, plan), &v1.PlanFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.PlanFactory), err
}

func (c *FakePlans) Update(plan *v1.PlanFactory) (result *v1.PlanFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(plansResource, plan), &v1.PlanFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.PlanFactory), err
}

func (c *FakePlans) UpdateStatus(plan *v1.PlanFactory) (*v1.PlanFactory, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(plansResource, "status", plan), &v1.PlanFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.PlanFactory), err
}

func (c *FakePlans) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(plansResource, name), &v1.PlanFactory{})
	return err
}

func (c *FakePlans) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(plansResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.PlanFactoryList{})
	return err
}

func (c *FakePlans) Get(name string, options meta_v1.GetOptions) (result *v1.PlanFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(plansResource, name), &v1.PlanFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.PlanFactory), err
}

func (c *FakePlans) List(opts meta_v1.ListOptions) (result *v1.PlanFactoryList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(plansResource, plansKind, opts), &v1.PlanFactoryList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.PlanFactoryList{}
	for _, item := range obj.(*v1.PlanFactoryList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakePlans) ListAll(opts meta_v1.ListOptions) (*v1.EndpointsList, error) {
	return nil, nil
}

// Watch returns a watch.Interface that watches the requested plans.
func (c *FakePlans) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(plansResource, opts))
}

// Patch applies the patch and returns the patched plan.
func (c *FakePlans) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.PlanFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(plansResource, name, data, subresources...), &v1.PlanFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.PlanFactory), err
}
