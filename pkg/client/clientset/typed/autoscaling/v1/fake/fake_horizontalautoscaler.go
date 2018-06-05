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

// FakeHorizontalScalers implements HorizontalScalerInterface
type FakeHorizontalScalers struct {
	Fake *FakeAutoscalingv1
	ns   string
}

var horizontalscalersResource = schema.GroupVersionResource{Group: "autoscaling", Version: "v1", Resource: "horizontalscaling"}

var horizontalscalersKind = schema.GroupVersionKind{Group: "autoscaling", Version: "v1", Kind: "HorizontalScaling"}

func (c *FakeHorizontalScalers) Create(horizontalScaler *v2.HorizontalScaling) (result *v2.HorizontalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(horizontalscalersResource, c.ns, horizontalScaler), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaling), err
}

func (c *FakeHorizontalScalers) Update(horizontalScaler *v2.HorizontalScaling) (result *v2.HorizontalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(horizontalscalersResource, c.ns, horizontalScaler), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaling), err
}

func (c *FakeHorizontalScalers) UpdateStatus(horizontalScaler *v2.HorizontalScaling) (*v2.HorizontalScaling, error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateSubresourceAction(horizontalscalersResource, "status", c.ns, horizontalScaler), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}

	return obj.(*v2.HorizontalScaling), err
}

func (c *FakeHorizontalScalers) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(horizontalscalersResource, c.ns, name), &v2.HorizontalScaling{})

	return err
}

func (c *FakeHorizontalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(horizontalscalersResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v2.HorizontalScalingList{})
	return err
}

func (c *FakeHorizontalScalers) Get(name string, options v1.GetOptions) (result *v2.HorizontalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(horizontalscalersResource, c.ns, name), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaling), err
}

func (c *FakeHorizontalScalers) GetByAssemblyFactory(factoryId string) (result *v2.HorizontalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(horizontalscalersResource, c.ns, factoryId), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaling), err
}

func (c *FakeHorizontalScalers) GetByBlockChainFactory(factoryId string) (result *v2.HorizontalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(horizontalscalersResource, c.ns, factoryId), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaling), err
}

func (c *FakeHorizontalScalers) List(opts v1.ListOptions) (result *v2.HorizontalScalingList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(horizontalscalersResource, horizontalscalersKind, c.ns, opts), &v2.HorizontalScalingList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v2.HorizontalScalingList{}
	for _, item := range obj.(*v2.HorizontalScalingList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested horizontalScalers.
func (c *FakeHorizontalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(horizontalscalersResource, c.ns, opts))

}
func (c *FakeHorizontalScalers) ScaleGet(id string) (result *corev1.AssemblyFactory, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(horizontalscalersResource, c.ns, id), &corev1.AssemblyFactory{})

		// 	obj, err := c.Fake.
		// 		Invokes(testing.NewGetSubresourceAction(horizontalscalersResource, "scale", id), &corev1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}
	return obj.(*corev1.AssemblyFactory), err

}

// Patch applies the patch and returns the patched horizontalScaler.
func (c *FakeHorizontalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalScaling, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(horizontalscalersResource, c.ns, name, data, subresources...), &v2.HorizontalScaling{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.HorizontalScaling), err
}
