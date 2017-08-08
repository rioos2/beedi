// Copyright (c) 2017 RioCorp Inc.

package v1beta1

import (
	authorizationapi "k8s.io/api/authorization/v1beta1"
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
