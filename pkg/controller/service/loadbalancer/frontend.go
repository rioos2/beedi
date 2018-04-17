/* Copyright (c) 2018 Rio Advancement Inc. */

package loadbalancer

import (
	"github.com/golang/glog"
	serviceutil "gitlab.com/rioos/beedi/pkg/api/v1/service"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

type frontend struct {
	ch *claimHandler
}

//Used to claim a loadbalancer frontend or backend.
func NewFrontEnd(claim_handler *claimHandler) LoadbalancerClaimr {
	return &frontend{
		ch: claim_handler,
	}
}

/// This claim executes to create a new backed only. The  same id of the backend created is provided to the frontend.
/// At this proint nothing is attached in the loadbalancer. It just readies everything for the backed to be added.
/// Upon adding the frontend/backend, the id is stored in the Service.Spec.Selector[LoadBalancerBackendId]
func (b *frontend) ExecClaim() (*ClaimResult, error) {

	for _, condition := range b.ch.service.Status.Conditions {
		switch {
		case condition.ConditionType == clientv1.ServiceFrontEndReady && condition.Status == clientv1.ConditionTrue:
			resource := ConvertServiceToResource(b.ch.service.Spec.LoadBalancerIP)

			backEnd, err := b.ch.lb.NewBackend(resource)
			if err != nil {
				return nil, err
			}
			if err = b.ch.lb.UpsertBackend(backEnd); err != nil {
				return nil, err
			}

			frontEnd, err := b.ch.lb.NewFrontend(resource)
			if err != nil {
				return nil, err
			}
			if err = b.ch.lb.UpsertFrontend(frontEnd); err != nil {
				return nil, err
			}

			return &ClaimResult{result: backEnd.GetID()}, nil

		default:
			glog.Infof("Skip frontend attach claim")
			return nil, nil
		}
	}
	return nil, nil
}

//Update the current condition to false, and the next condition as true
func (b *frontend) PostExecClaim() serviceutil.ServiceConditionPairs {
	return serviceutil.ServiceConditionPairs{
		Current: clientv1.ServiceCondition{
			ConditionType: clientv1.ServiceFrontEndReady,
			Status:        clientv1.ConditionFalse,
			Reason:        "ServiceFrontEndReady",
			Message:       "Frontend ready for " + b.ch.service.Spec.LoadBalancerIP,
		},
		ToUpdate: clientv1.ServiceCondition{
			ConditionType: clientv1.ServiceFrontEndCreated,
			Status:        clientv1.ConditionTrue,
			Reason:        "ServiceFrontEndCreated",
			Message:       "Frontend created for " + b.ch.service.Spec.LoadBalancerIP,
		},
	}
}
