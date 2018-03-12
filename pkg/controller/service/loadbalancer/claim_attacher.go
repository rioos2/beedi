/* Copyright (c) 2018 Rio Advancement Inc. */

package loadbalancer

import (
	"fmt"

	serviceutil "gitlab.com/rioos/beedi/pkg/api/service"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
)

type InitClaimFunc func(c *claimHandler) (LoadbalancerClaimr, error)

type LoadbalancerClaimr interface {
	ExecClaim() (*ClaimResult, error)
	PostExecClaim() serviceutil.ServiceConditionPairs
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
		cl, err := runclaim(c)
		if err != nil {
			return err
		}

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

func (c *claimHandler) setStatus(out *ClaimResult, conditions serviceutil.ServiceConditionPairs) error {
	newCondition := &conditions.Current
	oldCondition := &conditions.ToUpdate

	if len(out.result) > 0 {
		c.service.Spec.Selector[corev1.LoadBalancerBackendId] = out.result
	}

	done := len(out.result) > 0 && serviceutil.UpdateServiceCondition(&c.service.Status, oldCondition) && serviceutil.UpdateServiceCondition(&c.service.Status, newCondition)

	if done {
		_, err := c.clientset.CoreV1().Services().Update(c.service)

		if err != nil {
			return fmt.Errorf("Service not updated, err:%v", err)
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

func loadClaimForFrontEnd(c *claimHandler) (LoadbalancerClaimr, error) {
	return NewFrontEnd(c), nil
}

func loadClaimForBackEnd(c *claimHandler) (LoadbalancerClaimr, error) {
	backend, err := NewBackEnd(c)
	if err != nil {
		return nil, fmt.Errorf("Failed to get endpoint records %s", err)
	}
	return backend, nil
}
