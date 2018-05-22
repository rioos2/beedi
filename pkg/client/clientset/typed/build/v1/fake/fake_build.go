package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeBuilds implements BuildInterface
type FakeBuilds struct {
	Fake *FakeBuildV1
	ns   string
}

var buildsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "builds"}

var buildsKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Build"}

func (c *FakeBuilds) Create(build *v1.Build) (result *v1.Build, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootCreateAction(buildsResource, build), &v1.Build{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Build), err
}

func (c *FakeBuilds) Update(build *v1.Build) (result *v1.Build, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootUpdateAction(buildsResource, build), &v1.Build{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Build), err
}

func (c *FakeBuilds) UpdateStatus(build *v1.Build) (*v1.Build, error) {
	obj, err := c.Fake.
		Invokes(core.NewRootUpdateSubresourceAction(buildsResource, "status", build), &v1.Build{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Build), err
}

func (c *FakeBuilds) Delete(name string, options * meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(core.NewRootDeleteAction(buildsResource, name), &v1.Build{})

	return err
}

func (c *FakeBuilds) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := core.NewRootDeleteCollectionAction(buildsResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.BuildList{})
	return err
}

func (c *FakeBuilds) Get(name string) (result *v1.Build, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootGetAction(buildsResource, name), &v1.Build{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Build), err
}

func (c *FakeBuilds) ListByConfig(name string, opts meta_v1.ListOptions) (result *v1.BuildList, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootListAction(buildsResource, buildsKind, opts), &v1.BuildList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := core.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.BuildList{}
	for _, item := range obj.(*v1.BuildList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeBuilds) List(opts meta_v1.ListOptions) (result *v1.BuildList, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootListAction(buildsResource, buildsKind, opts), &v1.BuildList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := core.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.BuildList{}
	for _, item := range obj.(*v1.BuildList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested builds.
func (c *FakeBuilds) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(core.NewRootWatchAction(buildsResource, opts))

}

// Patch applies the patch and returns the patched build.
func (c *FakeBuilds) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Build, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootPatchSubresourceAction(buildsResource, name, data, subresources...), &v1.Build{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Build), err
}
