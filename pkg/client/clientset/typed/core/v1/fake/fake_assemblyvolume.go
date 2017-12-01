// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeAssemblyVolumes implements AssemblyVolumeInterface
type FakeAssemblyVolumes struct {
	Fake *FakeCoreV1
}

var assemblyvolumesResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "assemblyvolumes"}

var assemblyvolumesKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "AssemblyVolume"}

func (c *FakeAssemblyVolumes) Create(assemblyVolume *v1.AssemblyVolume) (result *v1.AssemblyVolume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(assemblyvolumesResource, assemblyVolume), &v1.AssemblyVolume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyVolume), err
}

func (c *FakeAssemblyVolumes) Update(assemblyVolume *v1.AssemblyVolume) (result *v1.AssemblyVolume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(assemblyvolumesResource, assemblyVolume), &v1.AssemblyVolume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyVolume), err
}

func (c *FakeAssemblyVolumes) UpdateStatus(assemblyVolume *v1.AssemblyVolume) (*v1.AssemblyVolume, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(assemblyvolumesResource, "status", assemblyVolume), &v1.AssemblyVolume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyVolume), err
}

func (c *FakeAssemblyVolumes) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(assemblyvolumesResource, name), &v1.AssemblyVolume{})
	return err
}

func (c *FakeAssemblyVolumes) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(assemblyvolumesResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.AssemblyVolumeList{})
	return err
}

func (c *FakeAssemblyVolumes) Get(name string, options meta_v1.GetOptions) (result *v1.AssemblyVolume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(assemblyvolumesResource, name), &v1.AssemblyVolume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyVolume), err
}

func (c *FakeAssemblyVolumes) List(opts meta_v1.ListOptions) (result *v1.AssemblyVolumeList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(assemblyvolumesResource, assemblyvolumesKind, opts), &v1.AssemblyVolumeList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.AssemblyVolumeList{}
	for _, item := range obj.(*v1.AssemblyVolumeList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested assemblyVolumes.
func (c *FakeAssemblyVolumes) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(assemblyvolumesResource, opts))
}

// Patch applies the patch and returns the patched assemblyVolume.
func (c *FakeAssemblyVolumes) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.AssemblyVolume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(assemblyvolumesResource, name, data, subresources...), &v1.AssemblyVolume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.AssemblyVolume), err
}
