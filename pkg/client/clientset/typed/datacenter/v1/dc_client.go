// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	serializer "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer"
)

type DatacenterV1Interface interface {
	RESTClient() rest.Interface
	DatacentersGetter
}

// DatacenterV1Client is used to interact with features provided by the datacenter.k8s.io group.
type DatacenterV1Client struct {
	restClient rest.Interface
}

func (c *DatacenterV1Client) Datacenters() DatacenterInterface {
	return newDatacenters(c)
}

// NewForConfig creates a new DatacenterV1Client for the given config.
func NewForConfig(c *rest.Config) (*DatacenterV1Client, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &DatacenterV1Client{client}, nil
}

// NewForConfigOrDie creates a new DatacenterV1Client for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *DatacenterV1Client {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new DatacenterV1Client for the given RESTClient.
func New(c rest.Interface) *DatacenterV1Client {
	return &DatacenterV1Client{c}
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
func (c *DatacenterV1Client) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}
