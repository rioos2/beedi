// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	authorizationapi "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
)

// The SubjectAccessReviewExpansion interface allows manually adding extra methods to the AuthorizationInterface.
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
