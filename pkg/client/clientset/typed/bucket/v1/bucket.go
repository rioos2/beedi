// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
)

// BucketsGetter has a method to return a BucketInterface.
// A group's client should implement this interface.
type BucketsGetter interface {
	Buckets() BucketInterface
}

// BucketInterface has methods to work with Bucket resources.
type BucketInterface interface {
	Create(*bucketv1.Bucket) (*bucketv1.Bucket, error)
	Update(*bucketv1.Bucket) (*bucketv1.Bucket, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*bucketv1.Bucket, error)
	GetStorageUrl(id string, options meta_v1.GetOptions, subresources ...string) (*bucketv1.BucketAccessor, error)
	ListByAccount(account string, opts meta_v1.ListOptions) (*bucketv1.BucketList, error)
	List(opts meta_v1.ListOptions) (*bucketv1.BucketList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *bucketv1.Bucket, err error)
}

// buckets implements BucketInterface
type buckets struct {
	client rest.Interface
	ns     string
}

// newBuckets returns a Buckets
func newBuckets(c *BucketV1Client) *buckets {
	return &buckets{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a bucket and creates it.  Returns the server's representation of the bucket, and an error, if there is any.
func (c *buckets) Create(bucket *bucketv1.Bucket) (result *bucketv1.Bucket, err error) {
	result = &bucketv1.Bucket{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("accounts").
		Name(bucket.Account).
		SubResource("buckets").
		Body(bucket).
		Do().
		Into(result)
	return
}

// Update takes the representation of a bucket and updates it. Returns the server's representation of the bucket, and an error, if there is any.
func (c *buckets) Update(bucket *bucketv1.Bucket) (result *bucketv1.Bucket, err error) {
	result = &bucketv1.Bucket{}
	err = c.client.Put().
		Namespace("").
		Resource("buckets").
		Name(bucket.Id).
		Body(bucket).
		Do().
		Into(result)
	return
}

// Delete takes name of the bucket and deletes it. Returns an error if one occurs.
func (c *buckets) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("buckets").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *buckets) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("buckets").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the bucket, and returns the corresponding bucket object, and an error if there is any.
func (c *buckets) Get(name string, options meta_v1.GetOptions) (result *bucketv1.Bucket, err error) {
	result = &bucketv1.Bucket{}
	err = c.client.Get().
		Resource("buckets").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

func (c *buckets) GetStorageUrl(id string, options meta_v1.GetOptions, subresources ...string) (result *bucketv1.BucketAccessor, err error) {
	//accounts/{id}/buckets/{name}/files/{name}/download
	result = &bucketv1.BucketAccessor{}
	err = c.client.Get().
		Resource("accounts").
		Name(id).
		SubResource(subresources...).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Buckets that match those selectors.
func (c *buckets) ListByAccount(account string, opts meta_v1.ListOptions) (result *bucketv1.BucketList, err error) {
	result = &bucketv1.BucketList{}
	err = c.client.Get().
		Resource("accounts").
		Name(account).
		SubResource("buckets").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Buckets that match those selectors.
func (c *buckets) List(opts meta_v1.ListOptions) (result *bucketv1.BucketList, err error) {
	result = &bucketv1.BucketList{}
	err = c.client.Get().
		Resource("buckets").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested buckets.
func (c *buckets) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Namespace(c.ns).
		Resource("buckets").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched bucket.
func (c *buckets) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *bucketv1.Bucket, err error) {
	result = &bucketv1.Bucket{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("buckets").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}
