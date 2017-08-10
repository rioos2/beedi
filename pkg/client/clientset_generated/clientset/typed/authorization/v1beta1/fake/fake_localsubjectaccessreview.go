// Copyright (c) 2017 RioCorp Inc.

package fake

// FakeLocalSubjectAccessReviews implements LocalSubjectAccessReviewInterface
type FakeLocalSubjectAccessReviews struct {
	Fake *FakeAuthorizationV1beta1
	ns   string
}
