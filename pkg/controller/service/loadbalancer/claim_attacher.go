/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer

import (
	"fmt"

	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
)

type InitClaimFunc func(c *claimHandler) LoadbalancerClaimr

type LoadbalancerClaimr interface {
	ExecClaim() (*ClaimResult, error)
	PostExecClaim() (corev1.ServiceCondition, corev1.ServiceCondition)
}

type ClaimAttacher interface {
	Attach() error
}

type claimHandler struct {
	clientset clientset.Interface
	service   *corev1.Service
	lb        providers.LoadBalancer
}

type ClaimResult struct {
	result string
}

//Used to claim a loadbalancer frontend or backend.
func NewClaimAttacher(clientset clientset.Interface, provider string, service *corev1.Service) ClaimAttacher {
	loadbalancer, _ := LoadProvider(provider, service.Spec.LoadBalancerIP)
	return &claimHandler{
		clientset: clientset,
		service:   service,
		lb:        loadbalancer,
	}
}

func (c *claimHandler) Attach() error {
	for _, runclaim := range newClaimInitializers() {
		cl := runclaim(c)
		result, err := cl.ExecClaim()
		if err != nil {
			return err
		}
		if result != nil {
			c.setStatus(result, cl.PostExecClaim())
		}
	}
	return nil
}

func (c *claimHandler) setStatus(out *ClaimResult, conditions corev1.ServiceCondition) error {
	newCondition, oldCondition := conditions

	if len(out.result) > 0 {
		c.service.Spec.Selector[corev1.LoadBalancerBackendId] = out.result
	}

	done := len(out.result > 0) && service.UpdateServiceCondition(oldCondition) && service.UpdateServiceCondition(newCondition)

	if done {
		_, err := c.clientset.CoreV1().Services().Update(c.service)

		if err != nil {
			return fmt.Errorf("Service not updated, err:%s", err)
		}
	}

	return nil
}

// newClaimInitializers is a public map of named loadbalancer claim groups
func newClaimInitializers() map[string]InitClaimFunc {
	lbclaims := map[string]InitClaimFunc{}
	lbclaims["frontend"] = loadClaimForFrontEnd
	lbclaims["backend"] = loadClaimForBackEnd
	return lbclaims
}

func loadClaimForFrontEnd(c *claimHandler) LoadbalancerClaimr {
	return NewFrontEnd(c)
}

func loadClaimForBackEnd(c *claimHandler) LoadbalancerClaimr {
	return NewBackEnd(c)
}
