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

// BlockChainFactorysGetter has a method to return a BlockChainFactoryInterface.
// A group's client should implement this interface.
type BlockChainFactorysGetter interface {
	BlockChainFactorys() BlockChainFactoryInterface
}

// BlockChainFactoryInterface has methods to work with BlockChainFactory resources.
type BlockChainFactoryInterface interface {
	Create(*v1.BlockChainFactory) (*v1.BlockChainFactory, error)
	Update(*v1.BlockChainFactory) (*v1.BlockChainFactory, error)
	UpdateStatus(*v1.BlockChainFactory) (*v1.BlockChainFactory, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.BlockChainFactory, error)
	List(opts meta_v1.ListOptions) (*v1.BlockChainFactoryList, error)
	Describe(name string) (result *v1.AssemblyList, err error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.BlockChainFactory, err error)
	// BlockChainFactoryExpansion
}

// blockChainFactorys implements BlockChainFactoryInterface
type blockChainFactorys struct {
	client rest.Interface
}

// newBlockChainFactorys returns a BlockChainFactorys
func newBlockChainFactorys(c *CoreV1Client) *blockChainFactorys {
	return &blockChainFactorys{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a assemblyfactory and creates it.  Returns the server's representation of the assemblyfactory, and an error, if there is any.
func (c *blockChainFactorys) Create(assemblyfactory *v1.BlockChainFactory) (result *v1.BlockChainFactory, err error) {
	result = &v1.BlockChainFactory{}
	err = c.client.Post().
		Resource("blockchainfactorys").
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

// Update takes the representation of a assemblyfactory and updates it. Returns the server's representation of the assemblyfactory, and an error, if there is any.
func (c *blockChainFactorys) Update(assemblyfactory *v1.BlockChainFactory) (result *v1.BlockChainFactory, err error) {
	result = &v1.BlockChainFactory{}
	err = c.client.Put().
		Resource("blockchainfactorys").
		Name(assemblyfactory.Name).
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *blockChainFactorys) UpdateStatus(assemblyfactory *v1.BlockChainFactory) (result *v1.BlockChainFactory, err error) {
	result = &v1.BlockChainFactory{}
	err = c.client.Put().
		Resource("blockchainfactorys").
		Name(assemblyfactory.Id).
		SubResource("status").
		Body(assemblyfactory).
		Do().
		Into(result)
	return
}

//It will gives all assembly data which belongs to that particular assembly ID
func (c *blockChainFactorys) Describe(id string) (result *v1.AssemblyList, err error) {
	result = &v1.AssemblyList{}
	err = c.client.Get().
		Resource("blockchainfactorys").
		Name(id).
		SubResource("describe").
		Do().
		Into(result)
	return
}

// Delete takes name of the assemblyfactory and deletes it. Returns an error if one occurs.
func (c *blockChainFactorys) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("blockchainfactorys").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *blockChainFactorys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("blockchainfactorys").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the assemblyfactory, and returns the corresponding assemblyfactory object, and an error if there is any.
func (c *blockChainFactorys) Get(name string, options meta_v1.GetOptions) (result *v1.BlockChainFactory, err error) {
	result = &v1.BlockChainFactory{}
	err = c.client.Get().
		Resource("blockchainfactorys").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of BlockChainFactorys that match those selectors.
func (c *blockChainFactorys) List(opts meta_v1.ListOptions) (result *v1.BlockChainFactoryList, err error) {
	result = &v1.BlockChainFactoryList{}
	err = c.client.Get().
		Resource("blockchainfactorys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested blockChainFactorys.
func (c *blockChainFactorys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource("blockchainfactorys").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched assemblyfactory.
func (c *blockChainFactorys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.BlockChainFactory, err error) {
	result = &v1.BlockChainFactory{}
	err = c.client.Patch(pt).
		Resource("blockchainfactorys").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
