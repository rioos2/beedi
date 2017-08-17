// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/api"
	core "k8s.io/client-go/testing"
)

func (c *FakeNodes) PatchStatus(nodeName string, data []byte) (*api.Node, error) {
	obj, err := c.Fake.Invokes(
		core.NewRootPatchSubresourceAction(nodesResource, nodeName, data, "status"), &api.Node{})
	if obj == nil {
		return nil, err
	}

	return obj.(*api.Node), err
}
