/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
)

type InitClaimFunc func(c *claimHandler) DNSClaimr

type DNSClaimr interface {
	ExecClaim() (bool, error)
	PostExecClaim() corev1.ServicePhase
}

type ClaimAttacher interface {
	Attach() error
}

type claimHandler struct {
	clientset clientset.Interface
	service   *corev1.Service
	pr        providers.Provider
}

//Used to claim a loadbalancer frontend or backend.
func NewClaimAttacher(clientset clientset.Interface, provider, endpoint string, service *corev1.Service) (ClaimAttacher, error) {
	loadedDNS, err := providers.GetProvider(provider, endpoint, "root_domain_name")
	return &claimHandler{
		clientset: clientset,
		service:   service,
		pr:        loadedDNS,
	}, err
}

func (c *claimHandler) Attach() error {
	for _, runclaim := range newClaimInitializers() {
		cl := runclaim(c)

		ok, err := cl.ExecClaim()
		if err != nil {
			return err
		}
		if ok {
			c.setStatus(cl.PostExecClaim())
		}
	}
	return nil
}

func (c *claimHandler) setStatus(status corev1.ServicePhase) error {
	//toUpdate := c.service
	//update status in toUpdate
	//c.clientset.Update()
	return nil
}

// newClaimInitializers is a public map of named dns claim groups
func newClaimInitializers() map[string]InitClaimFunc {
	claims := map[string]InitClaimFunc{}
	claims["associater"] = loadClaimForAssociater
	return claims
}

func loadClaimForAssociater(c *claimHandler) DNSClaimr {
	return NewAssociaterClaim(c)
}
