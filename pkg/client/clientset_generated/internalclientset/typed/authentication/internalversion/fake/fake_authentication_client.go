// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/authentication/internalversion"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeAuthentication struct {
	*testing.Fake
}

func (c *FakeAuthentication) TokenReviews() internalversion.TokenReviewInterface {
	return &FakeTokenReviews{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAuthentication) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
