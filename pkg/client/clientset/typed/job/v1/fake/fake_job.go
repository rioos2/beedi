// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeJobs implements JobInterface
type FakeJobs struct {
	Fake *FakeJobV1
}

var jobsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "jobs"}

var jobsKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Job"}

func (c *FakeJobs) SyncJobCreate(job *v1.Job, serviceAccountName string) (result *v1.Job, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(jobsResource, job), &v1.Job{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Job), err

}

func (c *FakeJobs) Create(job *v1.Job) (result *v1.Job, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(jobsResource, job), &v1.Job{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Job), err
}

func (c *FakeJobs) Update(job *v1.Job) (result *v1.Job, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(jobsResource, job), &v1.Job{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Job), err
}

func (c *FakeJobs) UpdateStatus(job *v1.Job) (result *v1.Job, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(jobsResource, job), &v1.Job{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Job), err
}

func (c *FakeJobs) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(jobsResource, name), &v1.Job{})
	return err
}

func (c *FakeJobs) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(jobsResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.JobList{})
	return err
}

func (c *FakeJobs) Get(name string, options meta_v1.GetOptions) (result *v1.Job, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(jobsResource, name), &v1.Job{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Job), err
}

func (c *FakeJobs) List(opts meta_v1.ListOptions) (result *v1.JobList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(jobsResource, jobsKind, opts), &v1.JobList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.JobList{}
	for _, item := range obj.(*v1.JobList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeJobs) ListByNode(opts meta_v1.ListOptions) (result *v1.JobList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(jobsResource, jobsKind, opts), &v1.JobList{})
	if obj == nil {
		return nil, err
	}

	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.JobList{}
	for _, item := range obj.(*v1.JobList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

// Watch returns a watch.Interface that watches the requested jobs.
func (c *FakeJobs) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(jobsResource, opts))
}

// Patch applies the patch and returns the patched job.
func (c *FakeJobs) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Job, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(jobsResource, name, data, subresources...), &v1.Job{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Job), err
}
