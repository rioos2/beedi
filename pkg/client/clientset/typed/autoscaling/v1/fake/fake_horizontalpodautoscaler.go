// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v2 "k8s.io/api/autoscaling/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
//	labels "k8s.io/apimachinery/pkg/labels"
	schema "k8s.io/apimachinery/pkg/runtime/schema"
	types "k8s.io/apimachinery/pkg/types"
	watch "k8s.io/apimachinery/pkg/watch"
	testing "k8s.io/client-go/testing"
)

// FakeHorizontalScalers implements HorizontalScalerInterface
type FakeHorizontalScalers struct {
	Fake *FakeAutoscalingv1
	ns   string
}

var horizontalpodautoscalersResource = schema.GroupVersionResource{Group: "autoscaling", Version: "v1", Resource: "horizontalpodautoscalers"}

var horizontalpodautoscalersKind = schema.GroupVersionKind{Group: "autoscaling", Version: "v1", Kind: "HorizontalScaler"}

func (c *FakeHorizontalScalers) Create(horizontalScaler *v2.HorizontalScaler) (result *v2.HorizontalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(horizontalpodautoscalersResource, c.ns, horizontalScaler), &v2.HorizontalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaler), err
}

func (c *FakeHorizontalScalers) Update(horizontalScaler *v2.HorizontalScaler) (result *v2.HorizontalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(horizontalpodautoscalersResource, c.ns, horizontalScaler), &v2.HorizontalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaler), err
}

func (c *FakeHorizontalScalers) UpdateStatus(horizontalScaler *v2.HorizontalScaler) (*v2.HorizontalScaler, error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateSubresourceAction(horizontalpodautoscalersResource, "status", c.ns, horizontalScaler), &v2.HorizontalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaler), err
}

func (c *FakeHorizontalScalers) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(horizontalpodautoscalersResource, c.ns, name), &v2.HorizontalScaler{})

	return err
}

func (c *FakeHorizontalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(horizontalpodautoscalersResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v2.HorizontalScalerList{})
	return err
}

func (c *FakeHorizontalScalers) Get(name string, options v1.GetOptions) (result *v2.HorizontalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(horizontalpodautoscalersResource, c.ns, name), &v2.HorizontalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaler), err
}

func (c *FakeHorizontalScalers) List(opts v1.ListOptions) (result *v2.HorizontalScalerList, err error) {
	/*obj, err := c.Fake.
		Invokes(testing.NewListAction(horizontalpodautoscalersResource, horizontalpodautoscalersKind, c.ns, opts), &v2.HorizontalScalerList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}*/
	list := &v2.HorizontalScalerList{}
	/*for _, item := range obj.(*v2.HorizontalScalerList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}*/
	return list, err
}

// Watch returns a watch.Interface that watches the requested horizontalScalers.
func (c *FakeHorizontalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(horizontalpodautoscalersResource, c.ns, opts))

}

// Patch applies the patch and returns the patched horizontalScaler.
func (c *FakeHorizontalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalScaler, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(horizontalpodautoscalersResource, c.ns, name, data, subresources...), &v2.HorizontalScaler{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaler), err
}
