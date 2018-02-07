// Copyright (c) 2018 Rio Advancement Inc.

package v1beta1

import (
	certificates "gitlab.com/rioos/beedi/pkg/apis/certificates/v1beta1"
)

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
