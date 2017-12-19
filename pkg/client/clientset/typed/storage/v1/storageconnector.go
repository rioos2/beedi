// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// StoragesGetter has a method to return a StorageInterface.
// A group's client should implement this interface.
type StoragesGetter interface {
	Storages() StorageInterface
}

// StorageInterface has methods to work with Storage resources.
type StorageInterface interface {
	Create(*v1.Storage) (*v1.Storage, error)
	Update(*v1.Storage) (*v1.Storage, error)
	UpdateStatus(*v1.Storage) (*v1.Storage, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.Storage, error)
	List(opts meta_v1.ListOptions) (*v1.StorageList, error)
	Lists(opts meta_v1.ListOptions) (*v1.StorageConnectorList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Storage, err error)
	StorageExpansion
}

// storages implements StorageInterface
type storages struct {
	client rest.Interface
}

// newStorages returns a Storages
func newStorages(c *StorageV1Client) *storages {
	return &storages{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a storageClass and creates it.  Returns the server's representation of the storageClass, and an error, if there is any.
func (c *storages) Create(storageClass *v1.Storage) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Post().
		Resource("storageconnectors").
		Body(storageClass).
		Do().
		Into(result)
	return
}

// Update takes the representation of a storageClass and updates it. Returns the server's representation of the storageClass, and an error, if there is any.
func (c *storages) Update(storageClass *v1.Storage) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Put().
		Resource("storageconnectors").
		Name(storageClass.Name).
		Body(storageClass).
		Do().
		Into(result)
	return
}

// Delete takes name of the storageClass and deletes it. Returns an error if one occurs.
func (c *storages) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("storageconnectors").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *storages) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("storageconnectors").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the storageClass, and returns the corresponding storageClass object, and an error if there is any.
func (c *storages) Get(name string, options meta_v1.GetOptions) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Get().
		Resource("storageconnectors").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Storages that match those selectors.
func (c *storages) List(opts meta_v1.ListOptions) (result *v1.StorageList, err error) {
	result = &v1.StorageList{}
	err = c.client.Get().
		Resource("storageconnectors").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Storages that match those selectors.
func (c *storages) Lists(opts meta_v1.ListOptions) (result *v1.StorageConnectorList, err error) {
	result = &v1.StorageConnectorList{}
	err = c.client.Get().
		Resource("storageconnectors").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested storages.
func (c *storages) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Resource("storageconnectors").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched storageClass.
func (c *storages) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Patch(pt).
		Resource("storageconnectors").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *storages) UpdateStatus(storage *v1.Storage) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Put().
		Resource("storageconnectors").
		Name(storage.Id).
		SubResource("status").
		Body(storage).
		Do().
		Into(result)
	return
}
