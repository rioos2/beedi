// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	authenticationapi "gitlab.com/rioos/beedi/pkg/apis/authentication/v1"
)

type TokenReviewExpansion interface {
	Create(tokenReview *authenticationapi.TokenReview) (result *authenticationapi.TokenReview, err error)
}

func (c *tokenReviews) Create(tokenReview *authenticationapi.TokenReview) (result *authenticationapi.TokenReview, err error) {
	result = &authenticationapi.TokenReview{}
	err = c.client.Post().
		Resource("tokenreviews").
		Body(tokenReview).
		Do().
		Into(result)
	return
}
