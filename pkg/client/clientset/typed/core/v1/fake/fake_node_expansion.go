// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeNodes) PatchStatus(nodeName string, data []byte) (*v1.Node, error) {
	obj, err := c.Fake.Invokes(
		core.NewRootPatchSubresourceAction(nodesResource, nodeName, data, "status"), &v1.Node{})
	if obj == nil {
		return nil, err
	}

	return obj.(*v1.Node), err
}
