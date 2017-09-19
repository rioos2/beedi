// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/settings/internalversion"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeSettings struct {
	*testing.Fake
}

func (c *FakeSettings) PodPresets(namespace string) internalversion.PodPresetInterface {
	return &FakePodPresets{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeSettings) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
