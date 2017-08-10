// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	"k8s.io/api/core/v1"
	core "k8s.io/client-go/testing"
)

func (c *FakeAssemblys) PatchStatus(assemblyName string, data []byte) (*v1.Assembly, error) {
	obj, err := c.Fake.Invokes(
		core.NewRootPatchSubresourceAction(assemblysResource, assemblyName, data, "status"), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}

	return obj.(*v1.Assembly), err
}
