// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/scheme"
	v2 "k8s.io/api/autoscaling/v1"
	serializer "k8s.io/apimachinery/pkg/runtime/serializer"
	rest "k8s.io/client-go/rest"
)

type Autoscalingv2Interface interface {
	RESTClient() rest.Interface
	HorizontalPodAutoscalersGetter
}

// Autoscalingv2Client is used to interact with features provided by the autoscaling group.
type Autoscalingv2Client struct {
	restClient rest.Interface
}

func (c *Autoscalingv2Client) HorizontalPodAutoscalers(namespace string) HorizontalPodAutoscalerInterface {
	return newHorizontalPodAutoscalers(c, namespace)
}

// NewForConfig creates a new Autoscalingv2Client for the given config.
func NewForConfig(c *rest.Config) (*Autoscalingv2Client, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &Autoscalingv2Client{client}, nil
}

// NewForConfigOrDie creates a new Autoscalingv2Client for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *Autoscalingv2Client {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new Autoscalingv2Client for the given RESTClient.
func New(c rest.Interface) *Autoscalingv2Client {
	return &Autoscalingv2Client{c}
}

func setConfigDefaults(config *rest.Config) error {
	gv := v2.SchemeGroupVersion
	config.GroupVersion = &gv
	config.APIPath = "/apis"
	config.NegotiatedSerializer = serializer.DirectCodecFactory{CodecFactory: scheme.Codecs}

	if config.UserAgent == "" {
		config.UserAgent = rest.DefaultKubernetesUserAgent()
	}

	return nil
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *Autoscalingv2Client) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}
