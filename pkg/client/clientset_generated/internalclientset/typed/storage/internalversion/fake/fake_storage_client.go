// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/storage/internalversion"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeStorage struct {
	*testing.Fake
}

func (c *FakeStorage) StorageClasses() internalversion.StorageClassInterface {
	return &FakeStorageClasses{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeStorage) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
