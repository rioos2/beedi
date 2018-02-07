// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeAssemblyFactorys) PatchStatus(assemblyfactoryName string, data []byte) (*v1.AssemblyFactory, error) {
	obj, err := c.Fake.Invokes(
		core.NewRootPatchSubresourceAction(assemblyfactorysResource, assemblyfactoryName, data, "status"), &v1.AssemblyFactory{})
	if obj == nil {
		return nil, err
	}

	return obj.(*v1.AssemblyFactory), err
}
