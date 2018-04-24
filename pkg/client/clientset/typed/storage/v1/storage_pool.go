// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// StoragePoolsGetter has a method to return a StoragePoolInterface.
// A group's client should implement this interface.
type StoragePoolsGetter interface {
	StoragePools() StoragePoolInterface
}

// StorageInterface has methods to work with Storage resources.
type StoragePoolInterface interface {
	Create(*v1.StoragePool) (*v1.StoragePool, error)
	Update(*v1.StoragePool) (*v1.StoragePool, error)
	UpdateStatus(*v1.StoragePool) (*v1.StoragePool, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.StoragePool, error)
	List(id string) (*v1.StoragePoolList, error)
	ListAll(opts meta_v1.ListOptions) (*v1.StoragePoolList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.StoragePool, err error)
	StoragePoolExpansion
}

// storagepools implements StoragePoolInterface
type storagepools struct {
	client rest.Interface
}

// newStoragePools returns a StoragePools
func newStoragePools(c *StorageV1Client) *storagepools {
	return &storagepools{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a storagePool and creates it.  Returns the server's representation of the storagePool, and an error, if there is any.
func (c *storagepools) Create(storagePool *v1.StoragePool) (result *v1.StoragePool, err error) {
	result = &v1.StoragePool{}
	err = c.client.Post().
		Resource("storagespool").
		Body(storagePool).
		Do().
		Into(result)
	return
}

// Update takes the representation of a storagePool and updates it. Returns the server's representation of the storagePool, and an error, if there is any.
func (c *storagepools) Update(storagePool *v1.StoragePool) (result *v1.StoragePool, err error) {
	result = &v1.StoragePool{}
	err = c.client.Put().
		Resource("storagespool").
		Name(storagePool.Id).
		Body(storagePool).
		Do().
		Into(result)
	return
}

// Delete takes name of the storagePool and deletes it. Returns an error if one occurs.
func (c *storagepools) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("storagespool").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *storagepools) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("storagespool").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the storagePool, and returns the corresponding storagePool object, and an error if there is any.
func (c *storagepools) Get(name string, options meta_v1.GetOptions) (result *v1.StoragePool, err error) {
	result = &v1.StoragePool{}
	err = c.client.Get().
		Resource("storagespool").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of StoragePools that match those selectors.
func (c *storagepools) List(id string) (result *v1.StoragePoolList, err error) {
	result = &v1.StoragePoolList{}
	err = c.client.Get().
		Resource("storageconnectors").
		Name(id).
		SubResource("storagespool").
		VersionedParams(&meta_v1.ListOptions{}, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of StoragePools that match those selectors.
func (c *storagepools) ListAll(opts meta_v1.ListOptions) (result *v1.StoragePoolList, err error) {
	result = &v1.StoragePoolList{}
	err = c.client.Get().
		Resource("storagespool").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested storagepools.
func (c *storagepools) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource("storagespool").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched storagePool.
func (c *storagepools) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.StoragePool, err error) {
	result = &v1.StoragePool{}
	err = c.client.Patch(pt).
		Resource("storagespool").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *storagepools) UpdateStatus(storage *v1.StoragePool) (result *v1.StoragePool, err error) {
	result = &v1.StoragePool{}
	err = c.client.Put().
		Resource("storagespool").
		Name(storage.Id).
		SubResource("status").
		Body(storage).
		Do().
		Into(result)
	return
}
