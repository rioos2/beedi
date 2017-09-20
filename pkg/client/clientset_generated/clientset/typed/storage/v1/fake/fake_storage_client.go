// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/typed/storage/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeStorageV1 struct {
	*testing.Fake
}

func (c *FakeStorageV1) StorageClasses() v1.StorageClassInterface {
	return &FakeStorageClasses{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeStorageV1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
