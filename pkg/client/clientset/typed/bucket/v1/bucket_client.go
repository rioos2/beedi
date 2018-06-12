/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	serializer "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer"
)

type BucketV1Interface interface {
	RESTClient() rest.Interface
	BucketsGetter
	RemoteFiles
}

// BucketV1Client is used to interact with features provided by the storage.k8s.io group.
type BucketV1Client struct {
	restClient rest.Interface
}

func (c *BucketV1Client) Buckets() BucketInterface {
	return newBuckets(c)
}

func (c *BucketV1Client) Downloaders() DownloaderInterface {
	return newDownloader(c)
}

func (c *BucketV1Client) Uploaders() UploaderInterface {
	return newUploader(c)
}

// NewForConfig creates a new BucketV1Client for the given config.
func NewForConfig(c *rest.Config) (*BucketV1Client, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &BucketV1Client{client}, nil
}

// NewForConfigOrDie creates a new BucketV1Client for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *BucketV1Client {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new BucketV1Client for the given RESTClient.
func New(c rest.Interface) *BucketV1Client {
	return &BucketV1Client{c}
}

func setConfigDefaults(config *rest.Config) error {
	gv := v1.SchemeGroupVersion
	config.GroupVersion = &gv
	config.APIPath = "/apis"
	config.NegotiatedSerializer = serializer.DirectCodecFactory{CodecFactory: scheme.Codecs}

	if config.UserAgent == "" {
		config.UserAgent = rest.DefaultRioosUserAgent()
	}

	return nil
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *BucketV1Client) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}
