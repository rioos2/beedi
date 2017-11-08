/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"strings"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
)

type InitClaimFunc func(c *claimHandler) DNSClaimr

type DNSClaimr interface {
	ExecClaim() (bool, error)
	PostExecClaim() corev1.ServiceConditionType
}

type ClaimAttacher interface {
	Attach() error
}

type claimHandler struct {
	clientset clientset.Interface
	service   *corev1.Service
	pr        providers.Provider
}

//Used to Register Dns Provider.
func NewClaimAttacher(clientset clientset.Interface, provider, endpoint string, service *corev1.Service) (ClaimAttacher, error) {
	fqdn := service.Spec.Names
	rootDomainName := []string{}
	for _, name := range fqdn{
		rootDomainName = strings.Split(name, ".")
	}
	fmt.Println()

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

// check status update.
func (c *claimHandler) setStatus(status corev1.ServiceConditionType) error {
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

// To call associaterclaim
func loadClaimForAssociater(c *claimHandler) DNSClaimr {
	return NewAssociaterClaim(c)
}
