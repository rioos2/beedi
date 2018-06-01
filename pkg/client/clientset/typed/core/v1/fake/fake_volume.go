// Copyright (c) 2018 Rio Advancement Inc.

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

// FakeVolumes implements AssemblyVolumeInterface
type FakeVolumes struct {
	Fake *FakeCoreV1
}

var volumesResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "volumes"}

var volumesKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "AssemblyVolume"}

func (c *FakeVolumes) Create(volume *v1.Volume) (result *v1.Volume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(volumesResource, volume), &v1.Volume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Volume), err
}

func (c *FakeVolumes) Update(volume *v1.Volume) (result *v1.Volume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(volumesResource, volume), &v1.Volume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Volume), err
}

func (c *FakeVolumes) UpdateStatus(volume *v1.Volume) (*v1.Volume, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(volumesResource, "status", volume), &v1.Volume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Volume), err
}

func (c *FakeVolumes) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(volumesResource, name), &v1.Volume{})
	return err
}

func (c *FakeVolumes) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(volumesResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.VolumeList{})
	return err
}

func (c *FakeVolumes) Get(name string, options meta_v1.GetOptions) (result *v1.Volume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(volumesResource, name), &v1.Volume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Volume), err
}

func (c *FakeVolumes) List(opts meta_v1.ListOptions) (result *v1.VolumeList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(volumesResource, volumesKind, opts), &v1.VolumeList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.VolumeList{}
	for _, item := range obj.(*v1.VolumeList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeVolumes) ListByAssembly(assemblyId string) (*v1.VolumeList, error) {
	opts := meta_v1.ListOptions{}
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(volumesResource, volumesKind, opts), &v1.VolumeList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.VolumeList{}
	for _, item := range obj.(*v1.VolumeList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested volumes.
func (c *FakeVolumes) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(volumesResource, opts))
}

// Patch applies the patch and returns the patched volume.
func (c *FakeVolumes) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Volume, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(volumesResource, name, data, subresources...), &v1.Volume{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Volume), err
}
