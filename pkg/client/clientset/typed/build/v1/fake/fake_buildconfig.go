package fake

import (
	"io"
	"net/url"

	v1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeBuildConfigs implements BuildConfigInterface
type FakeBuildConfigs struct {
	Fake *FakeBuildV1
	ns   string
}

var buildconfigsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "buildconfigs"}

var buildconfigsKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "BuildConfig"}

func (c *FakeBuildConfigs) Create(buildconfig *v1.BuildConfig) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootCreateAction(buildconfigsResource, buildconfig), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) Update(buildconfig *v1.BuildConfig) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootUpdateAction(buildconfigsResource, buildconfig), &v1.BuildConfig{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) UpdateStatus(buildconfig *v1.BuildConfig) (*v1.BuildConfig, error) {
	obj, err := c.Fake.
		Invokes(core.NewRootUpdateSubresourceAction(buildconfigsResource, "status", buildconfig), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) Delete(name string) error {
	_, err := c.Fake.
		Invokes(core.NewRootDeleteAction(buildconfigsResource, name), &v1.BuildConfig{})

	return err
}

func (c *FakeBuildConfigs) DeleteCollection(options *metav1.DeleteOptions, listOptions metav1.ListOptions) error {
	action := core.NewRootDeleteCollectionAction(buildconfigsResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.BuildConfigList{})
	return err
}

func (c *FakeBuildConfigs) Get(name string) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootGetAction(buildconfigsResource, name), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) GetByAssemblyFactory(name string) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootGetAction(buildconfigsResource, name), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) List(opts metav1.ListOptions) (result *v1.BuildConfigList, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootListAction(buildconfigsResource, buildconfigsKind, opts), &v1.BuildConfigList{})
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

// Watch returns a watch.Interface that watches the requested buildconfigs.
func (c *FakeBuildConfigs) Watch(opts metav1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(core.NewRootWatchAction(buildconfigsResource, opts))

}

// Patch applies the patch and returns the patched buildconfig.
func (c *FakeBuildConfigs) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.BuildConfig, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootPatchSubresourceAction(buildconfigsResource, name, data, subresources...), &v1.BuildConfig{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v1.BuildConfig), err
}

func (c *FakeBuildConfigs) Instantiate(request *v1.BuildRequest) (result *v1.Build, err error) {
	build := &v1.Build{}
	return build, nil
}

func (c *FakeBuildConfigs) InstantiateBinary(request *v1.BinaryBuildRequestOptions, r io.Reader) (result *v1.Build, err error) {
	build := &v1.Build{}
	return build, nil
}

func (c *FakeBuildConfigs) WebHookURL(name string, trigger *v1.BuildTriggerPolicy) (*url.URL, error) {
	url := &url.URL{}
	return url, nil
}
