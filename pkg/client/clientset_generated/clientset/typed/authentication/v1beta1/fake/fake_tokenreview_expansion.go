// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	authenticationapi "k8s.io/api/authentication/v1beta1"
	core "k8s.io/client-go/testing"
)

func (c *FakeTokenReviews) Create(tokenReview *authenticationapi.TokenReview) (result *authenticationapi.TokenReview, err error) {
	obj, err := c.Fake.Invokes(core.NewRootCreateAction(authenticationapi.SchemeGroupVersion.WithResource("tokenreviews"), tokenReview), &authenticationapi.TokenReview{})
	return obj.(*authenticationapi.TokenReview), err
}
