// Copyright (c) 2017 RioCorp Inc.

package internalversion

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization"
)

type SubjectAccessReviewExpansion interface {
	Create(sar *authorizationapi.SubjectAccessReview) (result *authorizationapi.SubjectAccessReview, err error)
}

func (c *subjectAccessReviews) Create(sar *authorizationapi.SubjectAccessReview) (result *authorizationapi.SubjectAccessReview, err error) {
	result = &authorizationapi.SubjectAccessReview{}
	err = c.client.Post().
		Resource("subjectaccessreviews").
		Body(sar).
		Do().
		Into(result)
	return
}
