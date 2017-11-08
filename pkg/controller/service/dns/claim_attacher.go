/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/api/service"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
)

type InitClaimFunc func(c *claimHandler) DNSClaimr

type DNSClaimr interface {
	ExecClaim() (bool, error)
	PostExecClaim() service.ServiceConditionPairs
}

type ClaimAttacher interface {
	Attach() error
}

type claimHandler struct {
	clientset clientset.Interface
	service   *clientv1.Service
	pr        providers.Provider
}

//Used to Register Dns Provider.
func NewClaimAttacher(clientset clientset.Interface, provider, endpoint string, service *clientv1.Service) (ClaimAttacher, error) {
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

//update the status.
func (c *claimHandler) setStatus(status service.ServiceConditionPairs) error {
	newCondition := &status.Current
	oldCondition := &status.ToUpdate

	done := service.UpdateServiceCondition(&c.service.Status, oldCondition) && service.UpdateServiceCondition(&c.service.Status, newCondition)

	if done {
		_, err := c.clientset.CoreV1().Services().Update(c.service)
		if err != nil {
			return fmt.Errorf("Service not updated, err:%v", err)
		}
	}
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
