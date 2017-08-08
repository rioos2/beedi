// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v2 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/typed/autoscaling/v1"
	rest "k8s.io/client-go/rest"
	testing "k8s.io/client-go/testing"
)

type FakeAutoscalingv2 struct {
	*testing.Fake
}

func (c *FakeAutoscalingv2) HorizontalPodAutoscalers(namespace string) v2.HorizontalPodAutoscalerInterface {
	return &FakeHorizontalPodAutoscalers{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAutoscalingv2) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
