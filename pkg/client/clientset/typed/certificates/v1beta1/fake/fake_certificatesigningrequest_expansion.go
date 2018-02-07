// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	certificates "gitlab.com/rioos/beedi/pkg/apis/certificates/v1beta1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func (c *FakeCertificateSigningRequests) UpdateApproval(certificateSigningRequest *certificates.CertificateSigningRequest) (result *certificates.CertificateSigningRequest, err error) {
	obj, err := c.Fake.
		Invokes(core.NewRootUpdateSubresourceAction(certificatesigningrequestsResource, "approval", certificateSigningRequest), &certificates.CertificateSigningRequest{})
	if obj == nil {
		return nil, err
	}
	return obj.(*certificates.CertificateSigningRequest), err
}
