// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	// "github.com/golang/glog"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// PlansGetter has a method to return a PlanInterface.
// A group's client should implement this interface.
type PlansGetter interface {
	Plans() PlanInterface
}

// PlanInterface has methods to work with Plan resources.
type PlanInterface interface {
	Create(*v1.PlanFactory) (*v1.PlanFactory, error)
	Update(*v1.PlanFactory) (*v1.PlanFactory, error)
	UpdateStatus(*v1.PlanFactory) (*v1.PlanFactory, error)
	Delete(name string, options *metav1.DeleteOptions) error
	DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error
	Get(name string, options metav1.GetOptions) (*v1.PlanFactory, error)
	List(opts metav1.ListOptions) (*v1.PlanFactoryList, error)
	Watch(opts metav1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.PlanFactory, err error)
	// PlanExpansion
}

// plans implements PlanInterface
type plans struct {
	client rest.Interface
	ns     string
}

// newPlans returns a Plans
func newPlans(c *CoreV1Client) *plans {
	return &plans{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a plan and creates it.  Returns the server's representation of the plan, and an error, if there is any.
func (c *plans) Create(plan *v1.PlanFactory) (result *v1.PlanFactory, err error) {
	result = &v1.PlanFactory{}
	err = c.client.Post().
		Resource("plans").
		Body(plan).
		Do().
		Into(result)
	return
}

// Update takes the representation of a plan and updates it. Returns the server's representation of the plan, and an error, if there is any.
func (c *plans) Update(plan *v1.PlanFactory) (result *v1.PlanFactory, err error) {
	result = &v1.PlanFactory{}
	err = c.client.Put().
		Resource("plans").
		Name(plan.Id).
		Body(plan).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *plans) UpdateStatus(plan *v1.PlanFactory) (result *v1.PlanFactory, err error) {
	result = &v1.PlanFactory{}
	err = c.client.Put().
		Resource("plans").
		Name(plan.Id).
		SubResource("status").
		Body(plan).
		Do().
		Into(result)
	return
}

// Delete takes name of the plan and deletes it. Returns an error if one occurs.
func (c *plans) Delete(name string, options *metav1.DeleteOptions) error {
	return c.client.Delete().
		Resource("plans").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *plans) DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error {
	return c.client.Delete().
		Resource("plans").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the plan, and returns the corresponding plan object, and an error if there is any.
func (c *plans) Get(name string, options metav1.GetOptions) (result *v1.PlanFactory, err error) {
	result = &v1.PlanFactory{}
	err = c.client.Get().
		Resource("plans").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Plans that match those selectors.
func (c *plans) List(opts metav1.ListOptions) (result *v1.PlanFactoryList, err error) {
	result = &v1.PlanFactoryList{}
	err = c.client.Get().
		Resource("plans").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested plans.
func (c *plans) Watch(opts metav1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource("plans").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched plan.
func (c *plans) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.PlanFactory, err error) {
	result = &v1.PlanFactory{}
	err = c.client.Patch(pt).
		Resource("plans").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
