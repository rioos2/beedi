// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authentication/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeAuthenticationV1 struct {
	*testing.Fake
}

func (c *FakeAuthenticationV1) TokenReviews() v1.TokenReviewInterface {
	return &FakeTokenReviews{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAuthenticationV1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
