// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// StacksFactorysGetter has a method to return a StacksFactoryInterface.
// A group's client should implement this interface.
type StacksFactorysGetter interface {
	StacksFactorys() StacksFactoryInterface
}

// StacksFactoryInterface has methods to work with StacksFactory resources.
type StacksFactoryInterface interface {
	Create(*v1.StacksFactory) (*v1.StacksFactory, error)
	Update(*v1.StacksFactory) (*v1.StacksFactory, error)
	UpdateStatus(*v1.StacksFactory) (*v1.StacksFactory, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.StacksFactory, error)
	List(opts meta_v1.ListOptions) (*v1.StacksFactoryList, error)
	Describe(name string) (result *v1.AssemblyList, err error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.StacksFactory, err error)
	StacksFactoryExpansion
}

// stacksFactorys implements StacksFactoryInterface
type stacksFactorys struct {
	client rest.Interface
}

// newStacksFactorys returns a StacksFactorys
func newStacksFactorys(c *CoreV1Client) *stacksFactorys {
	return &stacksFactorys{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a assemblyfactory and creates it.  Returns the server's representation of the assemblyfactory, and an error, if there is any.
func (c *stacksFactorys) Create(assemblyfactory *v1.StacksFactory) (result *v1.StacksFactory, err error) {
	result = &v1.StacksFactory{}
	err = c.client.Post().
		Resource("stacksfactorys").
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

// Update takes the representation of a assemblyfactory and updates it. Returns the server's representation of the assemblyfactory, and an error, if there is any.
func (c *stacksFactorys) Update(assemblyfactory *v1.StacksFactory) (result *v1.StacksFactory, err error) {
	result = &v1.StacksFactory{}
	err = c.client.Put().
		Resource("stacksfactorys").
		Name(assemblyfactory.Name).
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *stacksFactorys) UpdateStatus(assemblyfactory *v1.StacksFactory) (result *v1.StacksFactory, err error) {
	result = &v1.StacksFactory{}
	err = c.client.Put().
		Resource("stacksfactorys").
		Name(assemblyfactory.Id).
		SubResource("status").
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

//It will gives all assembly data which belongs to that particular assembly ID
func (c *stacksFactorys) Describe(id string) (result *v1.AssemblyList, err error) {
	result = &v1.AssemblyList{}
	err = c.client.Get().
		Resource("stacksfactorys").
		Name(id).
		SubResource("describe").
		Do().
		Into(result)
	return
}

// Delete takes name of the assemblyfactory and deletes it. Returns an error if one occurs.
func (c *stacksFactorys) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("stacksfactorys").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *stacksFactorys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("stacksfactorys").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the assemblyfactory, and returns the corresponding assemblyfactory object, and an error if there is any.
func (c *stacksFactorys) Get(name string, options meta_v1.GetOptions) (result *v1.StacksFactory, err error) {
	result = &v1.StacksFactory{}
	err = c.client.Get().
		Resource("stacksfactorys").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of StacksFactorys that match those selectors.
func (c *stacksFactorys) List(opts meta_v1.ListOptions) (result *v1.StacksFactoryList, err error) {
	result = &v1.StacksFactoryList{}
	err = c.client.Get().
		Resource("stacksfactorys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested stacksFactorys.
func (c *stacksFactorys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource("stacksfactorys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched assemblyfactory.
func (c *stacksFactorys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.StacksFactory, err error) {
	result = &v1.StacksFactory{}
	err = c.client.Patch(pt).
		Resource("stacksfactorys").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
