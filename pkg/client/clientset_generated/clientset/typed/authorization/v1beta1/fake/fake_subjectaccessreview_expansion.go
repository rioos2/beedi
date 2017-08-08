// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	authorizationapi "k8s.io/api/authorization/v1beta1"
	core "k8s.io/client-go/testing"
)

func (c *FakeSubjectAccessReviews) Create(sar *authorizationapi.SubjectAccessReview) (result *authorizationapi.SubjectAccessReview, err error) {
	obj, err := c.Fake.Invokes(core.NewRootCreateAction(authorizationapi.SchemeGroupVersion.WithResource("subjectaccessreviews"), sar), &authorizationapi.SubjectAccessReview{})
	return obj.(*authorizationapi.SubjectAccessReview), err
}
