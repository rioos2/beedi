// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	// "fmt"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// SettingMapsGetter has a method to return a SettingMapInterface.
// A group's client should implement this interface.
type SettingMapsGetter interface {
	SettingMaps(namespace string) SettingMapInterface
}

// SettingMapInterface has methods to work with SettingMap resources.
type SettingMapInterface interface {
	Create(*v1.SettingMap) (*v1.SettingMap, error)
	Update(*v1.SettingMap) (*v1.SettingMap, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.SettingMap, error)
	List(opts meta_v1.ListOptions) (*v1.SettingMapList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.SettingMap, err error)
	SettingMapExpansion
}

// settingMaps implements SettingMapInterface
type settingMaps struct {
	client rest.Interface
	ns     string
}

// newSettingMaps returns a SettingMaps
func newSettingMaps(c *CoreV1Client, namespace string) *settingMaps {
	return &settingMaps{
		client: c.RESTClient(),
		ns:     namespace,
	}
}

// Create takes the representation of a settingMap and creates it.  Returns the server's representation of the settingMap, and an error, if there is any.
func (c *settingMaps) Create(settingMap *v1.SettingMap) (result *v1.SettingMap, err error) {
	result = &v1.SettingMap{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("settingsmap").
		Body(settingMap).
		Do().
		Into(result)
	return
}

// Update takes the representation of a settingMap and updates it. Returns the server's representation of the settingMap, and an error, if there is any.
func (c *settingMaps) Update(settingMap *v1.SettingMap) (result *v1.SettingMap, err error) {
	result = &v1.SettingMap{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("settingsmap").
		Name(settingMap.Name).
		Body(settingMap).
		Do().
		Into(result)
	return
}

// Delete takes name of the settingMap and deletes it. Returns an error if one occurs.
func (c *settingMaps) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("settingsmap").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *settingMaps) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("settingsmap").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the settingMap, and returns the corresponding settingMap object, and an error if there is any.
func (c *settingMaps) Get(name string, options meta_v1.GetOptions) (result *v1.SettingMap, err error) {
	result = &v1.SettingMap{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("settingsmap").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of SettingMaps that match those selectors.
func (c *settingMaps) List(opts meta_v1.ListOptions) (result *v1.SettingMapList, err error) {
	result = &v1.SettingMapList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("settingsmap").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested settingMaps.
func (c *settingMaps) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Namespace(c.ns).
		Resource("settingsmap").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched settingMap.
func (c *settingMaps) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.SettingMap, err error) {
	result = &v1.SettingMap{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("settingsmap").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
