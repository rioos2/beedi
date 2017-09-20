// Copyright (c) 2017 RioCorp Inc.

package internalversion

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
)

type NetworkingInterface interface {
	RESTClient() rest.Interface
	NetworkPoliciesGetter
}

// NetworkingClient is used to interact with features provided by the networking.k8s.io group.
type NetworkingClient struct {
	restClient rest.Interface
}

func (c *NetworkingClient) NetworkPolicies(namespace string) NetworkPolicyInterface {
	return newNetworkPolicies(c, namespace)
}

// NewForConfig creates a new NetworkingClient for the given config.
func NewForConfig(c *rest.Config) (*NetworkingClient, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &NetworkingClient{client}, nil
}

// NewForConfigOrDie creates a new NetworkingClient for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *NetworkingClient {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new NetworkingClient for the given RESTClient.
func New(c rest.Interface) *NetworkingClient {
	return &NetworkingClient{c}
}

func setConfigDefaults(config *rest.Config) error {
	g, err := scheme.Registry.Group("networking.k8s.io")
	if err != nil {
		return err
	}

	config.APIPath = "/apis"
	if config.UserAgent == "" {
		config.UserAgent = rest.DefaultKubernetesUserAgent()
	}
	if config.GroupVersion == nil || config.GroupVersion.Group != g.GroupVersion.Group {
		gv := g.GroupVersion
		config.GroupVersion = &gv
	}
	config.NegotiatedSerializer = scheme.Codecs

	if config.QPS == 0 {
		config.QPS = 5
	}
	if config.Burst == 0 {
		config.Burst = 10
	}

	return nil
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *NetworkingClient) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}
