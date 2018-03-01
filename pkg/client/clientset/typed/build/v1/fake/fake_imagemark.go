package fake

import (
	image "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeImageMarks implements ImageMarkInterface
type FakeImageMarks struct {
	Fake *FakeBuildV1
	ns   string
}

var imagestreamtagsResource = schema.GroupVersionResource{Group: "image.openshift.io", Version: "", Resource: "imagestreamtags"}

var imagestreamtagsKind = schema.GroupVersionKind{Group: "image.openshift.io", Version: "", Kind: "ImageMark"}

// Get takes name of the imageStreamTag, and returns the corresponding imageStreamTag object, and an error if there is any.
func (c *FakeImageMarks) Get(name string, options v1.GetOptions) (result *image.ImageMark, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(imagestreamtagsResource, c.ns, name), &image.ImageMark{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageMark), err
}

// Create takes the representation of a imageStreamTag and creates it.  Returns the server's representation of the imageStreamTag, and an error, if there is any.
func (c *FakeImageMarks) Create(imageStreamTag *image.ImageMark) (result *image.ImageMark, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(imagestreamtagsResource, c.ns, imageStreamTag), &image.ImageMark{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageMark), err
}

// Update takes the representation of a imageStreamTag and updates it. Returns the server's representation of the imageStreamTag, and an error, if there is any.
func (c *FakeImageMarks) Update(imageStreamTag *image.ImageMark) (result *image.ImageMark, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(imagestreamtagsResource, c.ns, imageStreamTag), &image.ImageMark{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageMark), err
}

// Delete takes name of the imageStreamTag and deletes it. Returns an error if one occurs.
func (c *FakeImageMarks) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(imagestreamtagsResource, c.ns, name), &image.ImageMark{})

	return err
}
