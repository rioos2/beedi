// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// HorizontalScalersGetter has a method to return a HorizontalScalerInterface.
// A group's client should implement this interface.
type HorizontalScalersGetter interface {
	HorizontalScalers() HorizontalScalerInterface
}

// HorizontalScalerInterface has methods to work with HorizontalScaling resources.
type HorizontalScalerInterface interface {
	Create(*v2.HorizontalScaling) (*v2.HorizontalScaling, error)
	Update(*v2.HorizontalScaling) (*v2.HorizontalScaling, error)
	UpdateStatus(*v2.HorizontalScaling) (*v2.HorizontalScaling, error)
	Delete(name string, options *v1.DeleteOptions) error
	DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error
	Get(name string, options v1.GetOptions) (*v2.HorizontalScaling, error)
	GetByAssemblyFactory(id string) (*v2.HorizontalScaling, error)
	GetByBlockChainFactory(id string) (*v2.HorizontalScaling, error)
	ScaleGet(name string) (*corev1.AssemblyFactory, error)
	List(opts v1.ListOptions) (*v2.HorizontalScalingList, error)
	Watch(opts v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalScaling, err error)
	HorizontalScalerExpansion
}

// horizontalScalers implements HorizontalScalerInterface
type horizontalScalers struct {
	client rest.Interface
	ns     string
}

// newHorizontalScalers returns a HorizontalScalers
func newHorizontalScalers(c *Autoscalingv1Client) *horizontalScalers {
	return &horizontalScalers{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a horizontalScaler and creates it.  Returns the server's representation of the horizontalScaler, and an error, if there is any.
func (c *horizontalScalers) Create(horizontalScaler *v2.HorizontalScaling) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Body(horizontalScaler).
		Do().
		Into(result)
	return
}

// Update takes the representation of a horizontalScaler and updates it. Returns the server's representation of the horizontalScaler, and an error, if there is any.
func (c *horizontalScalers) Update(horizontalScaler *v2.HorizontalScaling) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Name(horizontalScaler.Id).
		Body(horizontalScaler).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *horizontalScalers) UpdateStatus(horizontalScaler *v2.HorizontalScaling) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Put().
		Resource("horizontalscaling").
		Name(horizontalScaler.Id).
		SubResource("status").
		Body(horizontalScaler).
		Do().
		Into(result)
	return
}

// Delete takes name of the horizontalScaler and deletes it. Returns an error if one occurs.
func (c *horizontalScalers) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *horizontalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the horizontalScaler, and returns the corresponding horizontalScaler object, and an error if there is any.
func (c *horizontalScalers) Get(name string, options v1.GetOptions) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Name(name).
		Do().
		Into(result)

	return
}

// Get takes id of the assemblyfactory's horizontalScaler, and returns the corresponding horizontalScaler object, and an error if there is any.
func (c *horizontalScalers) GetByAssemblyFactory(factoryId string) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Get().
		Resource("horizontalscaling").
		SubResource(factoryId).
		Name("assemblyfactory").
		Do().
		Into(result)

	return
}

// Get takes id of the blockchinfactory's horizontalScaler, and returns the corresponding horizontalScaler object, and an error if there is any.
func (c *horizontalScalers) GetByBlockChainFactory(factoryId string) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Get().
		Resource("horizontalscaling").
		SubResource(factoryId).
		Name("blockchainfactory").
		Do().
		Into(result)

	return
}
func (c *horizontalScalers) ScaleGet(id string) (result *corev1.AssemblyFactory, err error) {
	result = &corev1.AssemblyFactory{}
	err = c.client.Get().
		Resource("horizontalscaling").
		SubResource("scale").
		Name(id).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of HorizontalScalers that match those selectors.
func (c *horizontalScalers) List(opts v1.ListOptions) (result *v2.HorizontalScalingList, err error) {
	result = &v2.HorizontalScalingList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested horizontalScalers.
func (c *horizontalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched horizontalScaler.
func (c *horizontalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalScaling, err error) {
	result = &v2.HorizontalScaling{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("horizontalscaling").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
