package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeBuildConfigs implements BuildInterface
type FakeBuildConfigs struct {
	Fake *FakeBuildV1
	ns   string
}

var buildsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "builds"}

func (c *FakeBuildConfigs) Create(build *v1.BuildConfig) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewCreateAction(buildsResource, c.ns, build), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) Update(build *v1.BuildConfig) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewUpdateAction(buildsResource, c.ns, build), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) UpdateStatus(build *v1.BuildConfig) (*v1.BuildConfig, error) {
	obj, err := c.Fake.
		Invokes(core.NewUpdateSubresourceAction(buildsResource, "status", c.ns, build), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) Delete(name string, options *metav1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(core.NewDeleteAction(buildsResource, c.ns, name), &v1.BuildConfig{})

	return err
}

func (c *FakeBuildConfigs) DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error {
	action := core.NewDeleteCollectionAction(buildsResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v1.BuildConfigList{})
	return err
}

func (c *FakeBuildConfigs) Get(name string) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewGetAction(buildsResource, c.ns, name), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) List(opts metav1.ListOptions) (result *v1.BuildConfigList, err error) {
	obj, err := c.Fake.
		Invokes(core.NewListAction(buildsResource, c.ns, opts), &v1.BuildConfigList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := core.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.BuildConfigList{}
	for _, item := range obj.(*v1.BuildConfigList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested builds.
func (c *FakeBuildConfigs) Watch(opts metav1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(core.NewWatchAction(buildsResource, c.ns, opts))

}

// Patch applies the patch and returns the patched build.
func (c *FakeBuildConfigs) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewPatchSubresourceAction(buildsResource, c.ns, name, data, subresources...), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}
