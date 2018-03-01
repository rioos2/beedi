// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	serializer "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer"
)

type BuildV1Interface interface {
	RESTClient() rest.Interface
	BuildsGetter
	BuildConfigsGetter
	ImageStreamsGetter
	ImageStreamTagsGetter
}

// BuildV1Client is used to interact with features provided by the storage.k8s.io group.
type BuildV1Client struct {
	restClient rest.Interface
}

func (c *BuildV1Client) Builds() BuildInterface {
	return newBuilds(c)
}

func (c *BuildV1Client) BuildConfigs() BuildConfigInterface {
	return newBuildConfigs(c)
}

func (c *BuildV1Client) ImageStreams(namespace string) ImageStreamInterface {
	return newImageStreams(c, namespace)
}

func (c *BuildV1Client) ImageStreamTags(namespace string) ImageStreamTagInterface {
	return newImageStreamTags(c, namespace)
}

// NewForConfig creates a new BuildV1Client for the given config.
func NewForConfig(c *rest.Config) (*BuildV1Client, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &BuildV1Client{client}, nil
}

// NewForConfigOrDie creates a new BuildV1Client for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *BuildV1Client {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new BuildV1Client for the given RESTClient.
func New(c rest.Interface) *BuildV1Client {
	return &BuildV1Client{c}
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
func (c *BuildV1Client) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}
