// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	// "github.com/golang/glog"
)

// ServicesGetter has a method to return a ServiceInterface.
// A group's client should implement this interface.
type ServicesGetter interface {
	Services() ServiceInterface
}

// ServiceInterface has methods to work with Service resources.
type ServiceInterface interface {
	Create(*v1.Service) (*v1.Service, error)
	Update(*v1.Service) (*v1.Service, error)
	UpdateStatus(*v1.Service) (*v1.Service, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.Service, error)
	List(opts meta_v1.ListOptions) (*v1.ServiceList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Service, err error)
	ServiceExpansion
}

// services implements ServiceInterface
type services struct {
	client rest.Interface
	ns     string
}

// newServices returns a Services
func newServices(c *CoreV1Client) *services {
	return &services{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a service and creates it.  Returns the server's representation of the service, and an error, if there is any.
func (c *services) Create(service *v1.Service) (result *v1.Service, err error) {
	result = &v1.Service{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("services").
		Body(service).
		Do().
		Into(result)
	return
}

// Update takes the representation of a service and updates it. Returns the server's representation of the service, and an error, if there is any.
func (c *services) Update(service *v1.Service) (result *v1.Service, err error) {
	result = &v1.Service{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("services").
		Name(service.Name).
		Body(service).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *services) UpdateStatus(service *v1.Service) (result *v1.Service, err error) {
	result = &v1.Service{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("services").
		Name(service.Name).
		SubResource("status").
		Body(service).
		Do().
		Into(result)
	return
}

// Delete takes name of the service and deletes it. Returns an error if one occurs.
func (c *services) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("services").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *services) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("services").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the service, and returns the corresponding service object, and an error if there is any.
func (c *services) Get(name string, options meta_v1.GetOptions) (result *v1.Service, err error) {
	// result = &v1.Service{}
	// err = c.client.Get().
	// 	Namespace(c.ns).
	// 	Resource("services").
	// 	Name(name).
	// 	VersionedParams(&options, scheme.ParameterCodec).
	// 	Do().
	// 	Into(result)
	// return
	return fakeResultGet(), nil
}

func fakeResultGet() *v1.Service {
	return &v1.Service{
		Id: "837333970164162560",
		TypeMeta: metav1.TypeMeta{
			Kind:       "Service",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        "xyz",
			Namespace:   "rioo",
			UID:         "",
			CreatedAt:   "",
			ClusterName: "",
		},
		Spec: v1.ServiceSpec{
			Selector: map[string]string{
				"rioos_assembly_factory_id": "1010101",
			},
			Type:           v1.ServiceTypeLoadBalancer,
			LoadBalancerIP: "",
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
		},
		Status: v1.ServiceStatus{
			Phase:      v1.ServiceInitialized,
			Message:    "",
			Reason:     "",
			Conditions: []v1.ServiceCondition{},
		},
	}
}

// List takes label and field selectors, and returns the list of Services that match those selectors.
func (c *services) List(opts meta_v1.ListOptions) (result *v1.ServiceList, err error) {
	// result = &v1.ServiceList{}
	// err = c.client.Get().
	// 	Namespace(c.ns).
	// 	Resource("services").
	// 	VersionedParams(&opts, scheme.ParameterCodec).
	// 	Do().
	// 	Into(result)
	// return
	return fakeResult(), nil
}

func fakeResult() *v1.ServiceList {

	return &v1.ServiceList{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ServiceList",
			APIVersion: "v1",
		},
		ListMeta: metav1.ListMeta{
			SelfLink:        "abc",
			ResourceVersion: "xyz",
		},
		Items: []v1.Service{{
			TypeMeta: metav1.TypeMeta{
				Kind:       "Service",
				APIVersion: "v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:        "xyz",
				Namespace:   "rioo",
				UID:         "",
				CreatedAt:   "",
				ClusterName: "",
			},
			Id: "837333970164162560",
			Spec: v1.ServiceSpec{
				Selector: map[string]string{
					"rioos_assembly_factory_id": "1010101",
				},
				Type:           v1.ServiceTypeLoadBalancer,
				LoadBalancerIP: "",
				Names:          map[string]string{},
				ExternalNames:  map[string]string{},
			},
			Status: v1.ServiceStatus{
				Phase:      v1.ServiceInitialized,
				Message:    "",
				Reason:     "",
				Conditions: []v1.ServiceCondition{},
			},
		},
		},
	}
}

// Watch returns a watch.Interface that watches the requested services.
func (c *services) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Namespace(c.ns).
		Resource("services").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched service.
func (c *services) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Service, err error) {
	result = &v1.Service{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("services").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
