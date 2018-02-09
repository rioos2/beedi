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

// AssemblyFactorysGetter has a method to return a AssemblyFactoryInterface.
// A group's client should implement this interface.
type AssemblyFactorysGetter interface {
	AssemblyFactorys() AssemblyFactoryInterface
}

// AssemblyFactoryInterface has methods to work with AssemblyFactory resources.
type AssemblyFactoryInterface interface {
	Create(*v1.AssemblyFactory) (*v1.AssemblyFactory, error)
	Update(*v1.AssemblyFactory) (*v1.AssemblyFactory, error)
	UpdateStatus(*v1.AssemblyFactory) (*v1.AssemblyFactory, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.AssemblyFactory, error)
	List(opts meta_v1.ListOptions) (*v1.AssemblyFactoryList, error)
	Describe(name string) (result *v1.AssemblyList, err error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.AssemblyFactory, err error)
	AssemblyFactoryExpansion
}

// assemblyfactorys implements AssemblyFactoryInterface
type assemblyfactorys struct {
	client rest.Interface
}

// newAssemblyFactorys returns a AssemblyFactorys
func newAssemblyFactorys(c *CoreV1Client) *assemblyfactorys {
	return &assemblyfactorys{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a assemblyfactory and creates it.  Returns the server's representation of the assemblyfactory, and an error, if there is any.
func (c *assemblyfactorys) Create(assemblyfactory *v1.AssemblyFactory) (result *v1.AssemblyFactory, err error) {
	result = &v1.AssemblyFactory{}
	err = c.client.Post().
		Resource("assemblyfactorys").
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

// Update takes the representation of a assemblyfactory and updates it. Returns the server's representation of the assemblyfactory, and an error, if there is any.
func (c *assemblyfactorys) Update(assemblyfactory *v1.AssemblyFactory) (result *v1.AssemblyFactory, err error) {
	result = &v1.AssemblyFactory{}
	err = c.client.Put().
		Resource("assemblyfactorys").
		Name(assemblyfactory.Name).
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *assemblyfactorys) UpdateStatus(assemblyfactory *v1.AssemblyFactory) (result *v1.AssemblyFactory, err error) {
	result = &v1.AssemblyFactory{}
	err = c.client.Put().
		Resource("assemblyfactorys").
		Name(assemblyfactory.Id).
		SubResource("status").
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

//It will gives all assembly data which belongs to that particular assembly ID
func (c *assemblyfactorys) Describe(id string) (result *v1.AssemblyList, err error) {
	result = &v1.AssemblyList{}
	err = c.client.Get().
		Resource("assemblyfactorys").
		Name(id).
		SubResource("describe").
		Do().
		Into(result)
	return
}

// Delete takes name of the assemblyfactory and deletes it. Returns an error if one occurs.
func (c *assemblyfactorys) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("assemblyfactorys").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *assemblyfactorys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("assemblyfactorys").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the assemblyfactory, and returns the corresponding assemblyfactory object, and an error if there is any.
func (c *assemblyfactorys) Get(name string, options meta_v1.GetOptions) (result *v1.AssemblyFactory, err error) {
	result = &v1.AssemblyFactory{}
	err = c.client.Get().
		Resource("assemblyfactorys").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of AssemblyFactorys that match those selectors.
func (c *assemblyfactorys) List(opts meta_v1.ListOptions) (result *v1.AssemblyFactoryList, err error) {
	result = &v1.AssemblyFactoryList{}
	err = c.client.Get().
		Resource("assemblyfactorys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested assemblyfactorys.
func (c *assemblyfactorys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource("assemblyfactorys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched assemblyfactory.
func (c *assemblyfactorys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.AssemblyFactory, err error) {
	result = &v1.AssemblyFactory{}
	err = c.client.Patch(pt).
		Resource("assemblyfactorys").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
