package dns

import (
	clientv1 "k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
)

type InitClaimFunc func(c *claimHandler) DNSClaimr

type DNSClaimr interface {
	ExecClaim() (bool, error)
	PostExecClaim() string
}

type ClaimAttacher interface {
	Attach() error
}

type claimHandler struct {
	clientset  string
	service *clientv1.Service
	pr      providers.Provider
}

//Used to claim a loadbalancer frontend or backend.
func NewClaimAttacher(provider string, clientset string, service *clientv1.Service) ClaimAttacher {
  loadedDNS, _ := providers.GetProvider(provider, "root_domain_name")
	return &claimHandler{
		clientset: "testing",
		service:   service,
		pr:        loadedDNS,
	}
}

func (c *claimHandler) Attach() error {
	for i, runclaim := range newClaimInitializers() {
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

func (c *claimHandler) setStatus(status string) error {
	toUpdate := c.service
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
