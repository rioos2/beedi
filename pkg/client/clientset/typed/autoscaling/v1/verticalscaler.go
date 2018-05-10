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

// VerticalScalingsGetter has a method to return a VerticalScalingInterface.
// A group's client should implement this interface.
type VerticalScalingsGetter interface {
	VerticalScalings() VerticalScalingInterface
}

// VerticalScalingInterface has methods to work with VerticalScaling resources.
type VerticalScalingInterface interface {
	Create(*v2.VerticalScaling) (*v2.VerticalScaling, error)
	Update(*v2.VerticalScaling) (*v2.VerticalScaling, error)
	UpdateStatus(*v2.VerticalScaling) (*v2.VerticalScaling, error)
	Delete(name string, options *v1.DeleteOptions) error
	DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error
	Get(name string, options v1.GetOptions) (*v2.VerticalScaling, error)
	ScaleGet(name string) (*corev1.AssemblyFactory, error)
	List(opts v1.ListOptions) (*v2.VerticalScalingList, error)
	Watch(opts v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.VerticalScaling, err error)
	VerticalScalingExpansion
}

// verticalScalers implements VerticalScalingInterface
type verticalScalers struct {
	client rest.Interface
	ns     string
}

// newVerticalScalings returns a VerticalScalings
func newVerticalScalings(c *Autoscalingv1Client) *verticalScalers {
	return &verticalScalers{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a verticalScaler and creates it.  Returns the server's representation of the verticalScaler, and an error, if there is any.
func (c *verticalScalers) Create(verticalScaler *v2.VerticalScaling) (result *v2.VerticalScaling, err error) {
	result = &v2.VerticalScaling{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("verticalscaling").
		Body(verticalScaler).
		Do().
		Into(result)
	return
}

// Update takes the representation of a verticalScaler and updates it. Returns the server's representation of the verticalScaler, and an error, if there is any.
func (c *verticalScalers) Update(verticalScaler *v2.VerticalScaling) (result *v2.VerticalScaling, err error) {
	result = &v2.VerticalScaling{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("verticalscaling").
		Name(verticalScaler.Id).
		Body(verticalScaler).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *verticalScalers) UpdateStatus(verticalScaler *v2.VerticalScaling) (result *v2.VerticalScaling, err error) {
	result = &v2.VerticalScaling{}
	err = c.client.Put().
		Resource("verticalscaling").
		Name(verticalScaler.Id).
		SubResource("status").
		Body(verticalScaler).
		Do().
		Into(result)
	return
}

// Delete takes name of the verticalScaler and deletes it. Returns an error if one occurs.
func (c *verticalScalers) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("verticalscaling").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *verticalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("verticalscaling").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the verticalScaler, and returns the corresponding verticalScaler object, and an error if there is any.
func (c *verticalScalers) Get(name string, options v1.GetOptions) (result *v2.VerticalScaling, err error) {
	result = &v2.VerticalScaling{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("verticalscaling").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)

	return
}

func (c *verticalScalers) ScaleGet(id string) (result *corev1.AssemblyFactory, err error) {
	result = &corev1.AssemblyFactory{}
	err = c.client.Get().
		Resource("verticalscaling").
		SubResource("scale").
		Name(id).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of VerticalScalings that match those selectors.
func (c *verticalScalers) List(opts v1.ListOptions) (result *v2.VerticalScalingList, err error) {
	result = &v2.VerticalScalingList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("verticalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested verticalScalers.
func (c *verticalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Namespace(c.ns).
		Resource("verticalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched verticalScaler.
func (c *verticalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.VerticalScaling, err error) {
	result = &v2.VerticalScaling{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("verticalscaling").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
