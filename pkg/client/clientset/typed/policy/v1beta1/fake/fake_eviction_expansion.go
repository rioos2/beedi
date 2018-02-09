// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	policy "gitlab.com/rioos/beedi/pkg/apis/policy/v1beta1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeEvictions) Evict(eviction *policy.Eviction) error {
	action := core.GetActionImpl{}
	action.Verb = "post"
	action.Namespace = c.ns
	action.Resource = schema.GroupVersionResource{Group: "", Version: "", Resource: "pods"}
	action.Subresource = "eviction"
	_, err := c.Fake.Invokes(action, eviction)
	return err
}
