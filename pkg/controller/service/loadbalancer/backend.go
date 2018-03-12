/* Copyright (c) 2018 Rio Advancement Inc. */

package loadbalancer

import (
	"fmt"
	"strconv"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	serviceutil "gitlab.com/rioos/beedi/pkg/api/service"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	rioos "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
)

type backend struct {
	ch        *claimHandler
	subsets   map[string]endpoints.EndpointsFlattener
	clientset clientset.Interface
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEnd(claim_handler *claimHandler) (LoadbalancerClaimr, error) {
	factory_id := claim_handler.service.ParentId()
	repack, err := endpoints.NewRepackEndpoints(claim_handler.clientset).Repack(factory_id, nv1.NetworkPrivateTypes)

	if err != nil {
		return nil, err
	}
	return &backend{
		ch:        claim_handler,
		subsets:   repack,
		clientset: claim_handler.clientset,
	}, nil
}

func (b *backend) ExecClaim() (*ClaimResult, error) {

	for _, condition := range b.ch.service.Status.Conditions {
		switch {
		case condition.ConditionType == clientv1.ServiceNeedToUpdateBackend && condition.Status == clientv1.ConditionTrue:
			id := b.ch.service.Spec.Selector[clientv1.LoadBalancerBackendId]

			serverList := rioos.ServerList{}
			for _, subset := range b.subsets {
				for port, addresses := range subset.Flatten() {
					for _, address := range addresses {
						iport, _ := strconv.Atoi(port.Port)
						server := rioServer(port.Protocol, address.IP, iport)
						serverList = append(serverList, server)
					}
				}
			}
			if len(serverList) == 0 {
				return nil, fmt.Errorf("Server list is empty")
			}
			resource := ConvertServerListToResource(b.ch.service.Spec.LoadBalancerIP, serverList)
			lbserverlist, err := b.ch.lb.NewServers(resource)
			if err != nil {
				return nil, err
			}
			backend, err := b.ch.lb.GetBackend(id)
			if err != nil {
				return nil, err
			}
			for _, srv := range lbserverlist {
				if err := b.ch.lb.UpsertServer(backend, srv); err != nil {
					return nil, err
				}
			}
			return &ClaimResult{result: ""}, nil
		default:
			glog.Infof("Skip backend attach claim")
			return nil, nil
		}
	}
	return nil, nil
}

func (b *backend) PostExecClaim() serviceutil.ServiceConditionPairs {
	return serviceutil.ServiceConditionPairs{
		Current: clientv1.ServiceCondition{
			ConditionType: clientv1.ServiceNeedToUpdateBackend,
			Status:        clientv1.ConditionFalse,
			Reason:        "ServiceNeedToUpdateBackend",
			Message:       "Backend servers are to be updated for " + b.ch.service.Spec.LoadBalancerIP,
		},
		ToUpdate: clientv1.ServiceCondition{
			ConditionType: clientv1.ServiceBackEndCreated,
			Status:        clientv1.ConditionTrue,
			Reason:        "ServiceBackEndCreated",
			Message:       "Backend servers are updated" + b.ch.service.Spec.LoadBalancerIP,
		},
	}

}
