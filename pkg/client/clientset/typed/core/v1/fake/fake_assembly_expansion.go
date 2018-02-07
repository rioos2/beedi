// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	policy "gitlab.com/rioos/beedi/pkg/apis/policy/v1beta1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeAssemblys) PatchStatus(assemblyName string, data []byte) (*v1.Assembly, error) {
	obj, err := c.Fake.Invokes(
		core.NewRootPatchSubresourceAction(assemblysResource, assemblyName, data, "status"), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}

	return obj.(*v1.Assembly), err
}

func (c *FakeAssemblys) Bind(binding *v1.Binding) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = podsResource
	action.Subresource = "bindings"
	action.Object = binding

	_, err := c.Fake.Invokes(action, binding)
	return err
}

func (c *FakeAssemblys) Evict(eviction *policy.Eviction) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = podsResource
	action.Subresource = "eviction"
	action.Object = eviction

	_, err := c.Fake.Invokes(action, eviction)
	return err
}
