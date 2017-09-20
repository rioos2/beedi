// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/batch/internalversion"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeBatch struct {
	*testing.Fake
}

func (c *FakeBatch) CronJobs(namespace string) internalversion.CronJobInterface {
	return &FakeCronJobs{c, namespace}
}

func (c *FakeBatch) Jobs(namespace string) internalversion.JobInterface {
	return &FakeJobs{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeBatch) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
