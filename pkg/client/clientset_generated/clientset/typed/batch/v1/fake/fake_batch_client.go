// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/typed/batch/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeBatchV1 struct {
	*testing.Fake
}

func (c *FakeBatchV1) Jobs(namespace string) v1.JobInterface {
	return &FakeJobs{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeBatchV1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
