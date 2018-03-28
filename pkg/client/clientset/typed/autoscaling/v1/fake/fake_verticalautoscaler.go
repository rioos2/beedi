// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
		labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	corev1  "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// FakeVerticalScalers implements VerticalScalerInterface
type FakeVerticalScalers struct {
	Fake *FakeAutoscalingv1
	ns   string
}

var verticalscalersResource = schema.GroupVersionResource{Group: "autoscaling", Version: "v1", Resource: "verticalscaling"}

var verticalscalersKind = schema.GroupVersionKind{Group: "autoscaling", Version: "v1", Kind: "VerticalScaler"}

func (c *FakeVerticalScalers) Create(verticalScaler *v2.VerticalScaler) (result *v2.VerticalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(verticalscalersResource, c.ns, verticalScaler), &v2.VerticalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaler), err
}

func (c *FakeVerticalScalers) Update(verticalScaler *v2.VerticalScaler) (result *v2.VerticalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(verticalscalersResource, c.ns, verticalScaler), &v2.VerticalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaler), err
}

func (c *FakeVerticalScalers) UpdateStatus(verticalScaler *v2.VerticalScaler) (*v2.VerticalScaler, error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateSubresourceAction(verticalscalersResource, "status", c.ns, verticalScaler), &v2.VerticalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaler), err
}

func (c *FakeVerticalScalers) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(verticalscalersResource, c.ns, name), &v2.VerticalScaler{})

	return err
}

func (c *FakeVerticalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(verticalscalersResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v2.VerticalScalerList{})
	return err
}

func (c *FakeVerticalScalers) Get(name string, options v1.GetOptions) (result *v2.VerticalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(verticalscalersResource, c.ns, name), &v2.VerticalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaler), err
}

func (c *FakeVerticalScalers) List(opts v1.ListOptions) (result *v2.VerticalScalerList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(verticalscalersResource, verticalscalersKind, c.ns, opts), &v2.VerticalScalerList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v2.VerticalScalerList{}
	for _, item := range obj.(*v2.VerticalScalerList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested verticalScalers.
func (c *FakeVerticalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(verticalscalersResource, c.ns, opts))

}

func (c *FakeVerticalScalers) ScaleGet(id string) (result *corev1.AssemblyFactory, err error) {
obj, err := c.Fake.
	Invokes(testing.NewGetAction(verticalscalersResource, c.ns, id), &corev1.AssemblyFactory{})

	if obj == nil {
		return nil, err
	}
	return obj.(*corev1.AssemblyFactory), err

}


// Patch applies the patch and returns the patched verticalScaler.
func (c *FakeVerticalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.VerticalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(verticalscalersResource, c.ns, name, data, subresources...), &v2.VerticalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaler), err
}
