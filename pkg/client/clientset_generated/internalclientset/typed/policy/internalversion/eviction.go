// Copyright (c) 2017 RioCorp Inc.

package internalversion

import (
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
)

// EvictionsGetter has a method to return a EvictionInterface.
// A group's client should implement this interface.
type EvictionsGetter interface {
	Evictions(namespace string) EvictionInterface
}

// EvictionInterface has methods to work with Eviction resources.
type EvictionInterface interface {
	EvictionExpansion
}

// evictions implements EvictionInterface
type evictions struct {
	client rest.Interface
	ns     string
}

// newEvictions returns a Evictions
func newEvictions(c *PolicyClient, namespace string) *evictions {
	return &evictions{
		client: c.RESTClient(),
		ns:     namespace,
	}
}
