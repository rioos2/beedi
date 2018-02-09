// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/policy/v1beta1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakePolicyV1beta1 struct {
	*testing.Fake
}

func (c *FakePolicyV1beta1) Evictions(namespace string) v1beta1.EvictionInterface {
	return &FakeEvictions{c, namespace}
}

func (c *FakePolicyV1beta1) PodDisruptionBudgets(namespace string) v1beta1.PodDisruptionBudgetInterface {
	return &FakePodDisruptionBudgets{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakePolicyV1beta1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
