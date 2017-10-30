package loadbalancer

import (
	"fmt"
	"github.com/golang/glog"

	clientv1 "k8s.io/api/core/v1"
)

type InitClaimFunc func(c *claimHandler) (bool, error)

type LoadbalancerClaimr interface {
	ExecClaim() (string, error)
}

type ClaimAttacher interface {
	Attach()
}

type claimHandler struct {
	client  string
	service Service
	lb      LoadBalancer
}

//Used to claim a loadbalancer frontend or backend.
func NewClaimAttacher(provider string, clientset string, service *clientv1.Service) *ClaimAttacher {
	return &claimHandler{
		clientset: string,
		service:   service,
		lb:        util.LoadProvider(provider, service.Spec.LoadBalancerIP),
	}
}

func (c *claimHandler) Attach() error {
	var err Error
	for i, runclaim := range newClaimInitializers(c) {
		if status, err = runclaim(c); err != nil {
			c.setStatus(status)
		}
	}
	if err != nil {
		//update errors in status ?
	}
}

func (c *claimHandler) setStatus(status string) error {
	toUpdate := c.service
	//update status in toUpdate
	//c.clientset.Update()
}

// newClaimInitializers is a public map of named loadbalancer claim groups
func newClaimInitializers() map[string]InitClaimFunc {
	lbclaims := map[string]InitClaimFunc{}
	controllers["frontend"] = loadClaimForFrontEnd
	controllers["backend"] = loadClaimForBackEnd
	return lbclaims
}

func loadClaimForFrontEnd(c *claimHandler) (string, error) {
	loadbalancer.NewFrontendClaim(c).Claim()
}

func loadClaimForBackEnd(c *claimHandler) (string, error) {
	loadbalancer.NewBackEndClaim(c).Claim()
}
