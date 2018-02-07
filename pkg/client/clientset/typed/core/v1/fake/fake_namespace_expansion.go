// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeNamespaces) Finalize(namespace *v1.Namespace) (*v1.Namespace, error) {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = namespacesResource
	action.Subresource = "finalize"
	action.Object = namespace

	obj, err := c.Fake.Invokes(action, namespace)
	if obj == nil {
		return nil, err
	}

	return obj.(*v1.Namespace), err
}
