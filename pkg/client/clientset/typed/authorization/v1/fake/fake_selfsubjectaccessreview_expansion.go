// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeSelfSubjectAccessReviews) Create(sar *authorizationapi.SelfSubjectAccessReview) (result *authorizationapi.SelfSubjectAccessReview, err error) {
	obj, err := c.Fake.Invokes(core.NewRootCreateAction(authorizationapi.SchemeGroupVersion.WithResource("selfsubjectaccessreviews"), sar), &authorizationapi.SelfSubjectAccessReview{})
	return obj.(*authorizationapi.SelfSubjectAccessReview), err
}
