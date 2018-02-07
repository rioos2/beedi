// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeStorages implements StorageInterface
type FakeStorages struct {
	Fake *FakeStorageV1
}

var storagesResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "storages"}

var storagesKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Storage"}

func (c *FakeStorages) Create(storage *v1.Storage) (result *v1.Storage, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(storagesResource, storage), &v1.Storage{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Storage), err
}

func (c *FakeStorages) Update(storage *v1.Storage) (result *v1.Storage, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(storagesResource, storage), &v1.Storage{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Storage), err
}

func (c *FakeStorages) UpdateStatus(storage *v1.Storage) (result *v1.Storage, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(storagesResource, "status", storage), &v1.Storage{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Storage), err
}

func (c *FakeStorages) Delete(name string, options *metav1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(storagesResource, name), &v1.Storage{})
	return err
}

func (c *FakeStorages) DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(storagesResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.StorageList{})
	return err
}

func (c *FakeStorages) Get(name string, options metav1.GetOptions) (result *v1.Storage, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(storagesResource, name), &v1.Storage{ObjectMeta: metav1.ObjectMeta{Name: "123"}, Id: "123"})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Storage), err
}

func (c *FakeStorages) List(opts metav1.ListOptions) (result *v1.StorageList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(storagesResource, storagesKind, opts), &v1.StorageList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.StorageList{}
	for _, item := range obj.(*v1.StorageList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested storages.
func (c *FakeStorages) Watch(opts metav1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(storagesResource, opts))
}

// Patch applies the patch and returns the patched storage.
func (c *FakeStorages) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Storage, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(storagesResource, name, data, subresources...), &v1.Storage{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Storage), err
}
