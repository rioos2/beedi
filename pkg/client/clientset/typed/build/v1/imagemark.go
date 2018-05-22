package v1

import (
	image "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	
)

// ImageMarksGetter has a method to return a ImageMarkInterface.
// A group's client should implement this interface.
type ImageMarksGetter interface {
	ImageMarks(namespace string) ImageMarkInterface
}

// ImageMarkInterface has methods to work with ImageMark resources.
type ImageMarkInterface interface {
	Create(*image.ImageMark) (*image.ImageMark, error)
	Update(*image.ImageMark) (*image.ImageMark, error)
	Delete(name string, options *v1.DeleteOptions) error
	Get(name string, options v1.GetOptions) (*image.ImageMark, error)
	// List by Build id by default
	List(name string, options v1.ListOptions) (result *image.ImageMarkList, err error)
}

// imageStreamTags implements ImageMarkInterface
type imageStreamTags struct {
	client rest.Interface
	ns     string
}

// newImageMarks returns a ImageMarks
func newImageMarks(c *BuildV1Client, namespace string) *imageStreamTags {
	return &imageStreamTags{
		client: c.RESTClient(),
		ns:     namespace,
	}
}

// Get takes name of the imageStreamTag, and returns the corresponding imageStreamTag object, and an error if there is any.
func (c *imageStreamTags) Get(name string, options v1.GetOptions) (result *image.ImageMark, err error) {
	result = &image.ImageMark{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("imagemarks").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Get takes name of the imageStreamTag, and returns the corresponding imageStreamTag object, and an error if there is any.
func (c *imageStreamTags) List(name string, options v1.ListOptions) (result *image.ImageMarkList, err error) {
	result = &image.ImageMarkList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("imagemarks").
		Name("builds").
		SubResource(name).
		Do().
		Into(result)
	return
}

// Create takes the representation of a imageStreamTag and creates it.  Returns the server's representation of the imageStreamTag, and an error, if there is any.
func (c *imageStreamTags) Create(imageStreamTag *image.ImageMark) (result *image.ImageMark, err error) {
	result = &image.ImageMark{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("imagemarks").
		Body(imageStreamTag).
		Do().
		Into(result)
	return
}

// Update takes the representation of a imageStreamTag and updates it. Returns the server's representation of the imageStreamTag, and an error, if there is any.
func (c *imageStreamTags) Update(imageStreamTag *image.ImageMark) (result *image.ImageMark, err error) {
	result = &image.ImageMark{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("imagemarks").
		Name(imageStreamTag.Name).
		Body(imageStreamTag).
		Do().
		Into(result)
	return
}

// Delete takes name of the imageStreamTag and deletes it. Returns an error if one occurs.
func (c *imageStreamTags) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("imagemarks").
		Name(name).
		Body(options).
		Do().
		Error()
}
