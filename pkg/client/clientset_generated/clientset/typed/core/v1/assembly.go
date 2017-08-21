// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/scheme"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	watch "k8s.io/apimachinery/pkg/watch"
	rest "k8s.io/client-go/rest"
	"fmt"
)

var count int = 0
// AssemblysGetter has a method to return a AssemblyInterface.
// A group's client should implement this interface.
type AssemblysGetter interface {
	Assemblys() AssemblyInterface
}

// AssemblyInterface has methods to work with Assembly resources.
type AssemblyInterface interface {
	Create(*v1.Assembly) (*v1.Assembly, error)
	Update(*v1.Assembly) (*v1.Assembly, error)
	UpdateStatus(*v1.Assembly) (*v1.Assembly, error)
	Delete(name string, options *metav1.DeleteOptions) error
	DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error
	Get(name string, options metav1.GetOptions) (*v1.Assembly, error)
	List(opts metav1.ListOptions) (*v1.AssemblyList, error)
	Watch(opts metav1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Assembly, err error)
	AssemblyExpansion
}

// assemblys implements AssemblyInterface
type assemblys struct {
	client rest.Interface
	ns     string
}

// newAssemblys returns a Assemblys
func newAssemblys(c *CoreV1Client) *assemblys {
	return &assemblys{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a assembly and creates it.  Returns the server's representation of the assembly, and an error, if there is any.
func (c *assemblys) Create(assembly *v1.Assembly) (result *v1.Assembly, err error) {
	result = &v1.Assembly{}
	err = c.client.Post().
		Resource("assemblys").
		Body(assembly).
		Do().
		Into(result)
	return
}

// Update takes the representation of a assembly and updates it. Returns the server's representation of the assembly, and an error, if there is any.
func (c *assemblys) Update(assembly *v1.Assembly) (result *v1.Assembly, err error) {
	result = &v1.Assembly{}
	err = c.client.Put().
		Resource("assemblys").
		Name(assembly.Name).
		Body(assembly).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *assemblys) UpdateStatus(assembly *v1.Assembly) (result *v1.Assembly, err error) {
	result = &v1.Assembly{}
	err = c.client.Put().
		Resource("assemblys").
		Name(assembly.Name).
		SubResource("status").
		Body(assembly).
		Do().
		Into(result)
	return
}

// Delete takes name of the assembly and deletes it. Returns an error if one occurs.
func (c *assemblys) Delete(name string, options *metav1.DeleteOptions) error {
	return c.client.Delete().
		Resource("assemblys").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *assemblys) DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error {
	return c.client.Delete().
		Resource("assemblys").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the assembly, and returns the corresponding assembly object, and an error if there is any.
func (c *assemblys) Get(name string, options metav1.GetOptions) (result *v1.Assembly, err error) {
	result = &v1.Assembly{}
	err = c.client.Get().
		Resource("assemblys").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Assemblys that match those selectors.
func (c *assemblys) List(opts metav1.ListOptions) (result *v1.AssemblyList, err error) {
	fmt.Println("*******assemblys***************List***********************")
	// result = &v1.AssemblyList{}
	// err = c.client.Get().
	// 	Resource("assemblys").
	// 	VersionedParams(&opts, scheme.ParameterCodec).
	// 	Do().
	// 	Into(result)

    err = nil
		result = &v1.AssemblyList{
			TypeMeta: metav1.TypeMeta{
				Kind: "default",
				APIVersion: "v1",
			},
			ListMeta: metav1.ListMeta{
				SelfLink: "/api/v1/assemblys",
				ResourceVersion: "0",
			},
			Items: []v1.Assembly{
				v1.Assembly{
					ObjectMeta: metav1.ObjectMeta{
						Name:      fmt.Sprintf("ASM001-%d", count),
						Namespace: "default",
					},
          ParentId: "AMS002",
					Status: v1.AssemblyStatus{
             InstanceID: "sdfghjklasdfghjk",
						 Phase: v1.AssemblyPending,
					},
				},
			},
		}
		count++
	return
}

// Watch returns a watch.Interface that watches the requested assemblys.
func (c *assemblys) Watch(opts metav1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Resource("assemblys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched assembly.
func (c *assemblys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Assembly, err error) {
	result = &v1.Assembly{}
	err = c.client.Patch(pt).
		Resource("assemblys").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
