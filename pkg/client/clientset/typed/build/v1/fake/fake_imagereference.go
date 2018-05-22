package fake

import (
	image "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	core "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeImageReferences implements ImageReferenceInterface
type FakeImageReferences struct {
	Fake *FakeBuildV1
	ns   string
}

var imagestreamsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "imagereferences"}

var imagestreamsKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "ImageReference"}

// Get takes name of the imageStream, and returns the corresponding imageStream object, and an error if there is any.
func (c *FakeImageReferences) Get(name string, options v1.GetOptions) (result *image.ImageReference, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(imagestreamsResource, c.ns, name), &image.ImageReference{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageReference), err
}

func (c *FakeImageReferences) GetByConfig(name string, opts meta_v1.GetOptions) (result *image.ImageReference, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(imagestreamsResource, c.ns, name), &image.ImageReference{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageReference), err
}

// List takes label and field selectors, and returns the list of ImageReferences that match those selectors.
func (c *FakeImageReferences) List(opts v1.ListOptions) (result *image.ImageReferenceList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(imagestreamsResource, imagestreamsKind, c.ns, opts), &image.ImageReferenceList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &image.ImageReferenceList{}
	for _, item := range obj.(*image.ImageReferenceList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested imageStreams.
func (c *FakeImageReferences) Watch(opts v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(imagestreamsResource, c.ns, opts))

}

// Create takes the representation of a imageStream and creates it.  Returns the server's representation of the imageStream, and an error, if there is any.
func (c *FakeImageReferences) Create(imageStream *image.ImageReference) (result *image.ImageReference, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(imagestreamsResource, c.ns, imageStream), &image.ImageReference{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageReference), err
}

// Update takes the representation of a imageStream and updates it. Returns the server's representation of the imageStream, and an error, if there is any.
func (c *FakeImageReferences) Update(imageStream *image.ImageReference) (result *image.ImageReference, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(imagestreamsResource, c.ns, imageStream), &image.ImageReference{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageReference), err
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclient:noStatus comment above the type to avoid generating UpdateStatus().
func (c *FakeImageReferences) UpdateStatus(imageStream *image.ImageReference) (*image.ImageReference, error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateSubresourceAction(imagestreamsResource, "status", c.ns, imageStream), &image.ImageReference{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageReference), err
}

// Delete takes name of the imageStream and deletes it. Returns an error if one occurs.
func (c *FakeImageReferences) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(imagestreamsResource, c.ns, name), &image.ImageReference{})

	return err
}

// DeleteCollection deletes a collection of objects.
func (c *FakeImageReferences) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(imagestreamsResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &image.ImageReferenceList{})
	return err
}

// Patch applies the patch and returns the patched imageStream.
func (c *FakeImageReferences) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *image.ImageReference, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(imagestreamsResource, c.ns, name, data, subresources...), &image.ImageReference{})

	if obj == nil {
		return nil, err
	}
	return obj.(*image.ImageReference), err
}

// Secrets takes label and field selectors, and returns the list of Secrets that match those selectors.
func (c *FakeImageReferences) Secrets(imageStreamName string, opts v1.ListOptions) (result *core.SecretList, err error) {
	// obj, err := c.Fake.
	// 	Invokes(testing.NewListSubresourceAction(imagestreamsResource, imageStreamName, "secrets", imagestreamsKind, c.ns, opts), &core.SecretList{})
	//
	// if obj == nil {
	// 	return nil, err
	// }
	s := &core.SecretList{}
	return s, nil
}
