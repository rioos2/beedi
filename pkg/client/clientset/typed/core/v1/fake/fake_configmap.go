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

// FakeSettingMaps implements SettingMapInterface
type FakeSettingMaps struct {
	Fake *FakeCoreV1
	ns   string
}

var settingmapsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "settingmaps"}

var settingmapsKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "SettingMap"}

func (c *FakeSettingMaps) Create(settingMap *v1.SettingMap) (result *v1.SettingMap, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(settingmapsResource, c.ns, settingMap), &v1.SettingMap{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.SettingMap), err
}

func (c *FakeSettingMaps) Update(settingMap *v1.SettingMap) (result *v1.SettingMap, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(settingmapsResource, c.ns, settingMap), &v1.SettingMap{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.SettingMap), err
}

func (c *FakeSettingMaps) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(settingmapsResource, c.ns, name), &v1.SettingMap{})

	return err
}

func (c *FakeSettingMaps) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(settingmapsResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v1.SettingMapList{})
	return err
}

func (c *FakeSettingMaps) Get(name string, options meta_v1.GetOptions) (result *v1.SettingMap, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(settingmapsResource, c.ns, name), &v1.SettingMap{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.SettingMap), err
}

func (c *FakeSettingMaps) List(opts meta_v1.ListOptions) (result *v1.SettingMapList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(settingmapsResource, settingmapsKind, c.ns, opts), &v1.SettingMapList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.SettingMapList{}
	for _, item := range obj.(*v1.SettingMapList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested settingMaps.
func (c *FakeSettingMaps) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(settingmapsResource, c.ns, opts))

}

// Patch applies the patch and returns the patched settingMap.
func (c *FakeSettingMaps) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.SettingMap, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(settingmapsResource, c.ns, name, data, subresources...), &v1.SettingMap{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.SettingMap), err
}
