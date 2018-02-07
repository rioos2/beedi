// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeSubjectAccessReviews) Create(sar *authorizationapi.SubjectAccessReview) (result *authorizationapi.SubjectAccessReview, err error) {
	obj, err := c.Fake.Invokes(core.NewRootCreateAction(authorizationapi.SchemeGroupVersion.WithResource("subjectaccessreviews"), sar), &authorizationapi.SubjectAccessReview{})
	return obj.(*authorizationapi.SubjectAccessReview), err
}
