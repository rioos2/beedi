// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/apis/extensions"
	core "k8s.io/client-go/testing"
)

func (c *FakeDeployments) Rollback(deploymentRollback *extensions.DeploymentRollback) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = deploymentsResource
	action.Subresource = "rollback"
	action.Object = deploymentRollback

	_, err := c.Fake.Invokes(action, deploymentRollback)
	return err
}
