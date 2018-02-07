// Copyright (c) 2018 Rio Advancement Inc.

package unversioned

import (
	"gitlab.com/rioos/beedi/pkg/api"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	// Import solely to initialize client auth plugins.
	_ "gitlab.com/rioos/beedi/rio.io/client-go/plugin/pkg/client/auth"
)

const (
	legacyAPIPath  = "/api"
	defaultAPIPath = "/apis"
)

// SetRioosDefaults sets default values on the provided client config for accessing the
// Rioos API or returns an error if any of the defaults are impossible or invalid.
// TODO: this method needs to be split into one that sets defaults per group, expected to be fix in PR "Refactoring clientcache.go and helper.go #14592"
func SetRioosDefaults(config *restclient.Config) error {
	if config.APIPath == "" {
		config.APIPath = legacyAPIPath
	}
	// TODO chase down uses and tolerate nil
	if config.GroupVersion == nil {
		config.GroupVersion = &schema.GroupVersion{}
	}
	if config.NegotiatedSerializer == nil {
		config.NegotiatedSerializer = api.Codecs
	}
	return restclient.SetRioosDefaults(config)
}

func setGroupDefaults(groupName string, config *restclient.Config) error {
	config.APIPath = defaultAPIPath
	if config.UserAgent == "" {
		config.UserAgent = restclient.DefaultRioosUserAgent()
	}
	if config.GroupVersion == nil || config.GroupVersion.Group != groupName {
		g, err := api.Registry.Group(groupName)
		if err != nil {
			return err
		}
		copyGroupVersion := g.GroupVersion
		config.GroupVersion = &copyGroupVersion
	}
	if config.NegotiatedSerializer == nil {
		config.NegotiatedSerializer = api.Codecs
	}
	return nil
}
