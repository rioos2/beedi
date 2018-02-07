// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
)

type SelfSubjectAccessReviewExpansion interface {
	Create(sar *authorizationapi.SelfSubjectAccessReview) (result *authorizationapi.SelfSubjectAccessReview, err error)
}

func (c *selfSubjectAccessReviews) Create(sar *authorizationapi.SelfSubjectAccessReview) (result *authorizationapi.SelfSubjectAccessReview, err error) {
	result = &authorizationapi.SelfSubjectAccessReview{}
	err = c.client.Post().
		Resource("selfsubjectaccessreviews").
		Body(sar).
		Do().
		Into(result)
	return
}
