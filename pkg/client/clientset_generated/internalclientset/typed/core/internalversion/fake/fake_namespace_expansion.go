// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/api"
	core "k8s.io/client-go/testing"
)

func (c *FakeNamespaces) Finalize(namespace *api.Namespace) (*api.Namespace, error) {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = namespacesResource
	action.Subresource = "finalize"
	action.Object = namespace

	obj, err := c.Fake.Invokes(action, namespace)
	if obj == nil {
		return nil, err
	}

	return obj.(*api.Namespace), err
}
