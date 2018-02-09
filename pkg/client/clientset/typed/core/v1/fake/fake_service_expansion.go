// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeServices) ProxyGet(scheme, name, port, path string, params map[string]string) restclient.ResponseWrapper {
	return c.Fake.InvokesProxy(core.NewProxyGetAction(servicesResource, c.ns, scheme, name, port, path, params))
}
