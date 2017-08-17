// Copyright (c) 2017 RioCorp Inc.

package v1beta1

import (
	authorizationapi "k8s.io/api/authorization/v1beta1"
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
