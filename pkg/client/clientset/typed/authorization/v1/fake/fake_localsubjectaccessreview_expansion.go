// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeLocalSubjectAccessReviews) Create(sar *authorizationapi.LocalSubjectAccessReview) (result *authorizationapi.LocalSubjectAccessReview, err error) {
	obj, err := c.Fake.Invokes(core.NewCreateAction(authorizationapi.SchemeGroupVersion.WithResource("localsubjectaccessreviews"), c.ns, sar), &authorizationapi.SubjectAccessReview{})
	return obj.(*authorizationapi.LocalSubjectAccessReview), err
}
