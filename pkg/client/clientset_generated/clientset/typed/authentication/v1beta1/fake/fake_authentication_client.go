// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/typed/authentication/v1beta1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeAuthenticationV1beta1 struct {
	*testing.Fake
}

func (c *FakeAuthenticationV1beta1) TokenReviews() v1beta1.TokenReviewInterface {
	return &FakeTokenReviews{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAuthenticationV1beta1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
