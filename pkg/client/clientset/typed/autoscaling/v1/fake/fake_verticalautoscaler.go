// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeVerticalScalings implements VerticalScalingInterface
type FakeVerticalScalings struct {
	Fake *FakeAutoscalingv1
	ns   string
}

var verticalscalersResource = schema.GroupVersionResource{Group: "autoscaling", Version: "v1", Resource: "verticalscaling"}

var verticalscalersKind = schema.GroupVersionKind{Group: "autoscaling", Version: "v1", Kind: "VerticalScaling"}

func (c *FakeVerticalScalings) Create(verticalScaler *v2.VerticalScaling) (result *v2.VerticalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(verticalscalersResource, c.ns, verticalScaler), &v2.VerticalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaling), err
}

func (c *FakeVerticalScalings) Update(verticalScaler *v2.VerticalScaling) (result *v2.VerticalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(verticalscalersResource, c.ns, verticalScaler), &v2.VerticalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaling), err
}

func (c *FakeVerticalScalings) UpdateStatus(verticalScaler *v2.VerticalScaling) (*v2.VerticalScaling, error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateSubresourceAction(verticalscalersResource, "status", c.ns, verticalScaler), &v2.VerticalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaling), err
}

func (c *FakeVerticalScalings) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(verticalscalersResource, c.ns, name), &v2.VerticalScaling{})

	return err
}

func (c *FakeVerticalScalings) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(verticalscalersResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v2.VerticalScalingList{})
	return err
}

func (c *FakeVerticalScalings) Get(name string, options v1.GetOptions) (result *v2.VerticalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(verticalscalersResource, c.ns, name), &v2.VerticalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaling), err
}

func (c *FakeVerticalScalings) List(opts v1.ListOptions) (result *v2.VerticalScalingList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(verticalscalersResource, verticalscalersKind, c.ns, opts), &v2.VerticalScalingList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v2.VerticalScalingList{}
	for _, item := range obj.(*v2.VerticalScalingList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested verticalScalers.
func (c *FakeVerticalScalings) Watch(opts v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(verticalscalersResource, c.ns, opts))

}

func (c *FakeVerticalScalings) ScaleGet(id string) (result *corev1.AssemblyFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(verticalscalersResource, c.ns, id), &corev1.AssemblyFactory{})

	if obj == nil {
		return nil, err
	}
	return obj.(*corev1.AssemblyFactory), err

}

// Patch applies the patch and returns the patched verticalScaler.
func (c *FakeVerticalScalings) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.VerticalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(verticalscalersResource, c.ns, name, data, subresources...), &v2.VerticalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.VerticalScaling), err
}
