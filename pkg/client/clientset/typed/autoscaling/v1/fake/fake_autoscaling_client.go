// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeAutoscalingv1 struct {
	*testing.Fake
}

func (c *FakeAutoscalingv1) HorizontalScalers() v1.HorizontalScalerInterface {
	return &FakeHorizontalScalers{c, ""}
}

func (c *FakeAutoscalingv1) VerticalScalings() v1.VerticalScalingInterface {
	return &FakeVerticalScalings{c, ""}
}

func (c *FakeAutoscalingv1) Assemblysmetrics() v1.AssemblysmetricInterface {
	return &FakeAssemblysmetric{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAutoscalingv1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
