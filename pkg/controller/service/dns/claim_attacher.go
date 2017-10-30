package dns

import (
	"fmt"
	"github.com/golang/glog"
	clientv1 "k8s.io/api/core/v1"
)

type InitClaimFunc func(c *claimHandler) *DNSClaimr

type DNSClaimr interface {
	ExecClaim() (string, error)
	PostExecClaim() string
}

type ClaimAttacher interface {
	Attach()
}

type claimHandler struct {
	client  string
	service Service
	pr      Provider
}

//Used to claim a loadbalancer frontend or backend.
func NewClaimAttacher(provider string, clientset string, service *clientv1.Service) *ClaimAttacher {
	return &claimHandler{
		clientset: string,
		service:   service,
		pr:        providers.GetProvider(provider, "root_domain_name"),
	}
}

func (c *claimHandler) Attach() error {
	var err Error
	for i, runclaim := range newClaimInitializers(c) {
		cl := runclaim(c)

		if err = cl.ExecClaim(); err != nil {
			return err
		}
		c.setStatus(cl.PostExecClaim)
	}
	return nil
}

func (c *claimHandler) setStatus(status string) error {
	toUpdate := c.service
	//update status in toUpdate
	//c.clientset.Update()
}

// newClaimInitializers is a public map of named dns claim groups
func newClaimInitializers() map[string]InitClaimFunc {
	claims := map[string]InitClaimFunc{}
	claims["associater"] = loadClaimForAssociater
	return claims
}

func loadClaimForAssociater(c *claimHandler) *DNSClaimr {
	dns.NewAssociaterClaim(c)
}
