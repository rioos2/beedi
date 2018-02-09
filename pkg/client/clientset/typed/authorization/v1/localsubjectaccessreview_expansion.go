// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
)

type LocalSubjectAccessReviewExpansion interface {
	Create(sar *authorizationapi.LocalSubjectAccessReview) (result *authorizationapi.LocalSubjectAccessReview, err error)
}

func (c *localSubjectAccessReviews) Create(sar *authorizationapi.LocalSubjectAccessReview) (result *authorizationapi.LocalSubjectAccessReview, err error) {
	result = &authorizationapi.LocalSubjectAccessReview{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("localsubjectaccessreviews").
		Body(sar).
		Do().
		Into(result)
	return
}
