// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/typed/autoscaling/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeAutoscalingv1 struct {
	*testing.Fake
}

func (c *FakeAutoscalingv1) HorizontalPodAutoscalers(namespace string) v1.HorizontalPodAutoscalerInterface {
	return &FakeHorizontalPodAutoscalers{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAutoscalingv1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
