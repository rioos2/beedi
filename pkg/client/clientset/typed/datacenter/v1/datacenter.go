// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// DatacentersGetter has a method to return a DatacenterInterface.
// A group's client should implement this interface.
type DatacentersGetter interface {
	Datacenters() DatacenterInterface
}

// DatacenterInterface has methods to work with Datacenter resources.
type DatacenterInterface interface {
	Create(*v1.Datacenter) (*v1.Datacenter, error)
	Update(*v1.Datacenter) (*v1.Datacenter, error)
	UpdateStatus(*v1.Datacenter) (*v1.Datacenter, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.Datacenter, error)
	List(opts meta_v1.ListOptions) (*v1.DatacenterList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Datacenter, err error)
	DatacenterExpansion
}

// datacenters implements DatacenterInterface
type datacenters struct {
	client rest.Interface
}

// newDatacenters returns a Datacenters
func newDatacenters(c *DatacenterV1Client) *datacenters {
	return &datacenters{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a datacenter and creates it.  Returns the server's representation of the datacenter, and an error, if there is any.
func (c *datacenters) Create(datacenter *v1.Datacenter) (result *v1.Datacenter, err error) {
	result = &v1.Datacenter{}
	err = c.client.Post().
		Resource("datacenters").
		Body(datacenter).
		Do().
		Into(result)
	return
}

// Update takes the representation of a datacenter and updates it. Returns the server's representation of the datacenter, and an error, if there is any.
func (c *datacenters) Update(datacenter *v1.Datacenter) (result *v1.Datacenter, err error) {
	result = &v1.Datacenter{}
	err = c.client.Put().
		Resource("datacenters").
		Name(datacenter.Name).
		Body(datacenter).
		Do().
		Into(result)
	return
}

// Delete takes name of the datacenter and deletes it. Returns an error if one occurs.
func (c *datacenters) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("datacenters").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *datacenters) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("datacenters").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the datacenter, and returns the corresponding datacenter object, and an error if there is any.
func (c *datacenters) Get(name string, options meta_v1.GetOptions) (result *v1.Datacenter, err error) {
	result = &v1.Datacenter{}
	err = c.client.Get().
		Resource("datacenters").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Datacenters that match those selectors.
func (c *datacenters) List(opts meta_v1.ListOptions) (result *v1.DatacenterList, err error) {
	result = &v1.DatacenterList{}
	err = c.client.Get().
		Resource("datacenters").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested datacenters.
func (c *datacenters) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource("datacenters").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched datacenter.
func (c *datacenters) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Datacenter, err error) {
	result = &v1.Datacenter{}
	err = c.client.Patch(pt).
		Resource("datacenters").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *datacenters) UpdateStatus(datacenter *v1.Datacenter) (result *v1.Datacenter, err error) {
	result = &v1.Datacenter{}
	err = c.client.Put().
		Resource("datacenters").
		Name(datacenter.Id).
		SubResource("status").
		Body(datacenter).
		Do().
		Into(result)
	return
}
