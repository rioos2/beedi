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
	service Service
	lb      LoadBalancer
}

//Used to claim a loadbalancer frontend or backend.
func NewClaimAttacher(provider string, service *clientv1.Service) *ClaimAttacher {
	return &claimHandler{
		service: service,
		lb:      util.LoadProvider(provider, service.Spec.LoadBalancerIP),
	}
}

func (c *claimHandler) Attach() error {
	var err Error
	for i, claim := range newClaimInitializers(c) {
		if status, err = claim(); err != nil {
			//SetStatus(status)
		}
		//do you want to write error ?
	}
	if err != nil {

	}
}

// newClaimInitializers is a public map of named loadbalancer claim groups
func newClaimInitializers() map[string]InitClaimFunc {
	lbclaims := map[string]InitClaimFunc{}
	controllers["frontend"] = loadClaimForFrontEnd
	controllers["backend"] = loadClaimForBackEnd
	return lbclaims
}

func loadClaimForFrontEnd(c *claimHandler) (bool, error) {
	loadbalancer.NewFrontendClaim(c).Claim()
}

func loadClaimForBackEnd(c *claimHandler) (bool, error) {
	loadbalancer.NewBackEndClaim(c).Claim()
}
