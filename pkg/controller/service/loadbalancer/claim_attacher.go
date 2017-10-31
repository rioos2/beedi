package loadbalancer

import (
	corev1 "k8s.io/api/core/v1"
)

type InitClaimFunc func(c *claimHandler) *LoadBalancerClaimr

type LoadbalancerClaimr interface {
	ExecClaim() (bool, error)
	PostExecClaim() corev1.ServicePhase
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
func NewClaimAttacher(provider string, clientset string, service *corev1.Service) *ClaimAttacher {
	return &claimHandler{
		clientset: string,
		service:   service,
		lb:        LoadProvider(provider, service.Spec.LoadBalancerIP),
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
			c.setStatus(cl.PostExecClaim)
		}
	}
	return nil
}

func (c *claimHandler) setStatus(status corev1.ServicePhase) error {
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

func loadClaimForFrontEnd(c *claimHandler) *LoadBalancerClaimr {
	loadbalancer.NewFrontendClaim(c)
}

func loadClaimForBackEnd(c *claimHandler) *LoadBalancerClaimr {
	loadbalancer.NewBackEndClaim(c)
}
