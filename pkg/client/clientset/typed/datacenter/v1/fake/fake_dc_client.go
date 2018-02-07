// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/datacenter/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeDatacenterV1 struct {
	*testing.Fake
}

func (c *FakeDatacenterV1) Datacenters() v1.DatacenterInterface {
	return &FakeDatacenters{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeDatacenterV1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
