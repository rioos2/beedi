package v1

import (
	image "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	core "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// ImageReferencesGetter has a method to return a ImageReferenceInterface.
// A group's client should implement this interface.
type ImageReferencesGetter interface {
	ImageReferences(namespace string) ImageReferenceInterface
}

// ImageReferenceInterface has methods to work with ImageReference resources.
type ImageReferenceInterface interface {
	Create(*image.ImageReference) (*image.ImageReference, error)
	Update(*image.ImageReference) (*image.ImageReference, error)
	UpdateStatus(*image.ImageReference) (*image.ImageReference, error)
	Delete(name string, options *v1.DeleteOptions) error
	DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error
	Get(name string, options v1.GetOptions) (*image.ImageReference, error)
	GetByConfig(name string, opts v1.GetOptions) (result *image.ImageReference, err error)
	List(opts v1.ListOptions) (*image.ImageReferenceList, error)
	Watch(opts v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *image.ImageReference, err error)
	Secrets(imageStreamName string, opts v1.ListOptions) (*core.SecretList, error)
}

// imageStreams implements ImageReferenceInterface
type imageStreams struct {
	client rest.Interface
	ns     string
}

// newImageReferences returns a ImageReferences
func newImageReferences(c *BuildV1Client, namespace string) *imageStreams {
	return &imageStreams{
		client: c.RESTClient(),
		ns:     namespace,
	}
}

// Get takes name of the imageStream, and returns the corresponding imageStream object, and an error if there is any.
func (c *imageStreams) Get(name string, options v1.GetOptions) (result *image.ImageReference, err error) {
	result = &image.ImageReference{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("imagereferences").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

func (c *imageStreams) GetByConfig(name string, opts v1.GetOptions) (result *image.ImageReference, err error) {
	result = &image.ImageReference{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("imagereferences").
		Name("buildconfigs").
		SubResource(name).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of ImageReferences that match those selectors.
func (c *imageStreams) List(opts v1.ListOptions) (result *image.ImageReferenceList, err error) {
	result = &image.ImageReferenceList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("imagereferences").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested imageStreams.
func (c *imageStreams) Watch(opts v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Namespace(c.ns).
		Resource("imagereferences").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Create takes the representation of a imageStream and creates it.  Returns the server's representation of the imageStream, and an error, if there is any.
func (c *imageStreams) Create(imageStream *image.ImageReference) (result *image.ImageReference, err error) {
	result = &image.ImageReference{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("imagereferences").
		Body(imageStream).
		Do().
		Into(result)
	return
}

// Update takes the representation of a imageStream and updates it. Returns the server's representation of the imageStream, and an error, if there is any.
func (c *imageStreams) Update(imageStream *image.ImageReference) (result *image.ImageReference, err error) {
	result = &image.ImageReference{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("imagereferences").
		Name(imageStream.Name).
		Body(imageStream).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclient:noStatus comment above the type to avoid generating UpdateStatus().

func (c *imageStreams) UpdateStatus(imageStream *image.ImageReference) (result *image.ImageReference, err error) {
	result = &image.ImageReference{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("imagereferences").
		Name(imageStream.Name).
		SubResource("status").
		Body(imageStream).
		Do().
		Into(result)
	return
}

// Delete takes name of the imageStream and deletes it. Returns an error if one occurs.
func (c *imageStreams) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("imagereferences").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *imageStreams) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("imagereferences").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Patch applies the patch and returns the patched imageStream.
func (c *imageStreams) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *image.ImageReference, err error) {
	result = &image.ImageReference{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("imagereferences").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

// Secrets takes image.ImageReference name, label and field selectors, and returns the list of Secrets that match those selectors.
func (c *imageStreams) Secrets(imageStreamName string, opts v1.ListOptions) (result *core.SecretList, err error) {
	result = &core.SecretList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("imagereferences").
		Name(imageStreamName).
		SubResource("secrets").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}
