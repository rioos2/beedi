// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/certificates/internalversion"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeCertificates struct {
	*testing.Fake
}

func (c *FakeCertificates) CertificateSigningRequests() internalversion.CertificateSigningRequestInterface {
	return &FakeCertificateSigningRequests{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeCertificates) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}
