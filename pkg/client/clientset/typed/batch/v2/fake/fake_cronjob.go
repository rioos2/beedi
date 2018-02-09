// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v2 "gitlab.com/rioos/beedi/pkg/apis/batch/v2"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeCronJobs implements CronJobInterface
type FakeCronJobs struct {
	Fake *FakeBatchv2
	ns   string
}

var cronjobsResource = schema.GroupVersionResource{Group: "batch", Version: "v2", Resource: "cronjobs"}

var cronjobsKind = schema.GroupVersionKind{Group: "batch", Version: "v2", Kind: "CronJob"}

func (c *FakeCronJobs) Create(cronJob *v2.CronJob) (result *v2.CronJob, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewCreateAction(cronjobsResource, c.ns, cronJob), &v2.CronJob{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.CronJob), err
}

func (c *FakeCronJobs) Update(cronJob *v2.CronJob) (result *v2.CronJob, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateAction(cronjobsResource, c.ns, cronJob), &v2.CronJob{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.CronJob), err
}

func (c *FakeCronJobs) UpdateStatus(cronJob *v2.CronJob) (*v2.CronJob, error) {
	obj, err := c.Fake.
		Invokes(testing.NewUpdateSubresourceAction(cronjobsResource, "status", c.ns, cronJob), &v2.CronJob{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.CronJob), err
}

func (c *FakeCronJobs) Delete(name string, options *v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewDeleteAction(cronjobsResource, c.ns, name), &v2.CronJob{})

	return err
}

func (c *FakeCronJobs) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	action := testing.NewDeleteCollectionAction(cronjobsResource, c.ns, listOptions)

	_, err := c.Fake.Invokes(action, &v2.CronJobList{})
	return err
}

func (c *FakeCronJobs) Get(name string, options v1.GetOptions) (result *v2.CronJob, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewGetAction(cronjobsResource, c.ns, name), &v2.CronJob{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.CronJob), err
}

func (c *FakeCronJobs) List(opts v1.ListOptions) (result *v2.CronJobList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(cronjobsResource, cronjobsKind, c.ns, opts), &v2.CronJobList{})

	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v2.CronJobList{}
	for _, item := range obj.(*v2.CronJobList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested cronJobs.
func (c *FakeCronJobs) Watch(opts v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewWatchAction(cronjobsResource, c.ns, opts))

}

// Patch applies the patch and returns the patched cronJob.
func (c *FakeCronJobs) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.CronJob, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewPatchSubresourceAction(cronjobsResource, c.ns, name, data, subresources...), &v2.CronJob{})

	if obj == nil {
		return nil, err
	}
	return obj.(*v2.CronJob), err
}
