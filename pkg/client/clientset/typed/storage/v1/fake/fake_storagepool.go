// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeStoragePools implements StorageInterface
type FakeStoragePools struct {
	Fake *FakeStorageV1
}

var storagePoolResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "storagepools"}

var storagesPoolKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "StoragePool"}

func (c *FakeStoragePools) Create(storage *v1.StoragePool) (result *v1.StoragePool, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(storagePoolResource, storage), &v1.StoragePool{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StoragePool), err
}

func (c *FakeStoragePools) Update(storage *v1.StoragePool) (result *v1.StoragePool, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(storagePoolResource, storage), &v1.StoragePool{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StoragePool), err
}

func (c *FakeStoragePools) UpdateStatus(storage *v1.StoragePool) (result *v1.StoragePool, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(storagePoolResource, storage), &v1.StoragePool{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StoragePool), err
}

func (c *FakeStoragePools) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(storagePoolResource, name), &v1.StoragePool{})
	return err
}

func (c *FakeStoragePools) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(storagePoolResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.StoragePoolList{})
	return err
}

func (c *FakeStoragePools) Get(name string, options meta_v1.GetOptions) (result *v1.StoragePool, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(storagePoolResource, name), &v1.StoragePool{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StoragePool), err
}

func (c *FakeStoragePools) List(id string) (result *v1.StoragePoolList, err error) {
	opts := meta_v1.ListOptions{}
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(storagePoolResource, storagesPoolKind, opts), &v1.StoragePoolList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.StoragePoolList{}
	for _, item := range obj.(*v1.StoragePoolList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeStoragePools) ListAll(opts meta_v1.ListOptions) (result *v1.StoragePoolList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(storagePoolResource, storagesPoolKind, opts), &v1.StoragePoolList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.StoragePoolList{}
	for _, item := range obj.(*v1.StoragePoolList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested storages.
func (c *FakeStoragePools) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(storagePoolResource, opts))
}

// Patch applies the patch and returns the patched storage.
func (c *FakeStoragePools) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.StoragePool, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(storagePoolResource, name, data, subresources...), &v1.StoragePool{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.StoragePool), err
}
