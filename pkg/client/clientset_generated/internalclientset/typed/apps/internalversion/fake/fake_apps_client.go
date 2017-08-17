// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/apps/internalversion"
	rest "k8s.io/client-go/rest"
	testing "k8s.io/client-go/testing"
)

type FakeApps struct {
	*testing.Fake
}

func (c *FakeApps) ControllerRevisions(namespace string) internalversion.ControllerRevisionInterface {
	return &FakeControllerRevisions{c, namespace}
}

func (c *FakeApps) StatefulSets(namespace string) internalversion.StatefulSetInterface {
	return &FakeStatefulSets{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeApps) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
