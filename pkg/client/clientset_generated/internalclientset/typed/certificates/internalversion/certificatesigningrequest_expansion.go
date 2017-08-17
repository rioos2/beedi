// Copyright (c) 2017 RioCorp Inc.

package internalversion

import "gitlab.com/rioos/beedi/pkg/apis/certificates"

type CertificateSigningRequestExpansion interface {
	UpdateApproval(certificateSigningRequest *certificates.CertificateSigningRequest) (result *certificates.CertificateSigningRequest, err error)
}

func (c *certificateSigningRequests) UpdateApproval(certificateSigningRequest *certificates.CertificateSigningRequest) (result *certificates.CertificateSigningRequest, err error) {
	result = &certificates.CertificateSigningRequest{}
	err = c.client.Put().
		Resource("certificatesigningrequests").
		Name(certificateSigningRequest.Name).
		Body(certificateSigningRequest).
		SubResource("approval").
		Do().
		Into(result)
	return
}
