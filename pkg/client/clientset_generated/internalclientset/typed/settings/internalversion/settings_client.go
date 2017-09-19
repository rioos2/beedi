// Copyright (c) 2017 RioCorp Inc.

package internalversion

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
)

type SettingsInterface interface {
	RESTClient() rest.Interface
	PodPresetsGetter
}

// SettingsClient is used to interact with features provided by the settings.k8s.io group.
type SettingsClient struct {
	restClient rest.Interface
}

func (c *SettingsClient) PodPresets(namespace string) PodPresetInterface {
	return newPodPresets(c, namespace)
}

// NewForConfig creates a new SettingsClient for the given config.
func NewForConfig(c *rest.Config) (*SettingsClient, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &SettingsClient{client}, nil
}

// NewForConfigOrDie creates a new SettingsClient for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *SettingsClient {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new SettingsClient for the given RESTClient.
func New(c rest.Interface) *SettingsClient {
	return &SettingsClient{c}
}

func setConfigDefaults(config *rest.Config) error {
	g, err := scheme.Registry.Group("settings.k8s.io")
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
func (c *SettingsClient) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}
