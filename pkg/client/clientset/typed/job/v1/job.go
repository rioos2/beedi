// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

const (
	resource = "jobs"
)

// JobsGetter has a method to return a JobInterface.
// A group's client should implement this interface.
type JobsGetter interface {
	Jobs() JobInterface
}

// JobInterface has methods to work with Job resources.
type JobInterface interface {
	Create(*v1.Job) (*v1.Job, error)
	UpdateStatus(*v1.Job) (*v1.Job, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	List(opts meta_v1.ListOptions) (*v1.JobList, error)
	ListByNode(opts meta_v1.ListOptions) (result *v1.JobList, err error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	SyncJobCreate(*v1.Job, string) (*v1.Job, error)
	JobExpansion
}

// jobs implements JobInterface
type jobs struct {
	client rest.Interface
}

// newJobs returns a Jobs
func newJobs(c *JobV1Client) *jobs {
	return &jobs{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a job and creates it.  Returns the server's representation of the job, and an error, if there is any.
func (c *jobs) SyncJobCreate(job *v1.Job, serviceAccountName string) (result *v1.Job, err error) {
	result = &v1.Job{}
	err = c.client.Post().
		Resource("serviceaccounts").
		Name(serviceAccountName).
		SubResource(resource).
		Body(job).
		Do().
		Into(result)
	return
}

// Create takes the representation of a job and creates it.  Returns the server's representation of the job, and an error, if there is any.
func (c *jobs) Create(job *v1.Job) (result *v1.Job, err error) {
	result = &v1.Job{}
	err = c.client.Post().
		Resource(resource).
		Body(job).
		Do().
		Into(result)
	return
}

// Delete takes name of the job and deletes it. Returns an error if one occurs.
func (c *jobs) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource(resource).
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *jobs) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource(resource).
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// List takes label and field selectors, and returns the list of Jobs that match those selectors.
func (c *jobs) List(opts meta_v1.ListOptions) (result *v1.JobList, err error) {
	result = &v1.JobList{}
	err = c.client.Get().
		Resource(resource).
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

func (c *jobs) ListByNode(options meta_v1.ListOptions) (result *v1.JobList, err error) {
	result = &v1.JobList{}
	err = c.client.Get().
		Resource(resource).
		SubResource("node").
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested jobs.
func (c *jobs) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Resource(resource).
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *jobs) UpdateStatus(job *v1.Job) (result *v1.Job, err error) {
	result = &v1.Job{}
	err = c.client.Put().
		Resource(resource).
		Name(string(job.Id)).
		SubResource("status").
		Body(job).
		Do().
		Into(result)
	return
}
