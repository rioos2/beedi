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
	PostExecClaim() (corev1.ServiceConditionType, corev1.ServiceConditionType)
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
			newStatus, oldStatus := cl.PostExecClaim()
			c.setStatus(result, newStatus, oldStatus)
		}
	}
	return nil
}

func (c *claimHandler) setStatus(result *ClaimResult, newStatus corev1.ServiceConditionType, oldStatus corev1.ServiceConditionType) error {

	if result.result != "" {
		c.service.Spec.Selector[corev1.LoadBalancerBackendId] = result.result
	}
	for _, condition := range c.service.Status.Conditions {
		if condition.ConditionType == newStatus {
			condition.Status = corev1.ConditionTrue
		}
		if condition.ConditionType == oldStatus {
			condition.Status = corev1.ConditionFalse
		}
	}
	_, err := c.clientset.CoreV1().Services().Update(c.service)
	if err != nil {
		return fmt.Errorf("Service not updated, something went wrong")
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
