// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/api"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	core "k8s.io/client-go/testing"
)

func (c *FakePods) Bind(binding *api.Binding) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = podsResource
	action.Subresource = "bindings"
	action.Object = binding

	_, err := c.Fake.Invokes(action, binding)
	return err
}

func (c *FakePods) GetLogs(name string, opts *api.PodLogOptions) *restclient.Request {
	action := core.GenericActionImpl{}
	action.Verb = "get"
	action.Namespace = c.ns
	action.Resource = podsResource
	action.Subresource = "logs"
	action.Value = opts

	_, _ = c.Fake.Invokes(action, &api.Pod{})
	return &restclient.Request{}
}
