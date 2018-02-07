// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v2 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/batch/v2"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeBatchv2 struct {
	*testing.Fake
}

func (c *FakeBatchv2) CronJobs(namespace string) v2.CronJobInterface {
	return &FakeCronJobs{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeBatchv2) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
