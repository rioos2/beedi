// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	"gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeDeployments) Rollback(deploymentRollback *v1beta1.DeploymentRollback) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = deploymentsResource
	action.Subresource = "rollback"
	action.Object = deploymentRollback

	_, err := c.Fake.Invokes(action, deploymentRollback)
	return err
}
