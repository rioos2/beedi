package loadbalancer

import (
	// "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
)

type backend struct {
	ch        *claimHandler
	subsets   map[string]endpoints.EndpointsFlattener
	clientset clientset.Interface
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEnd(claim_handler *claimHandler) LoadbalancerClaimr {
	repack, err := endpoints.NewRepackEndpoints(claim_handler.clientset).Repack(claim_handler.service.Id, nv1.NetworkPrivateTypes)

	if err != nil {
		return nil
	}
	return &backend{
		ch:        claim_handler,
		subsets:   repack,
		clientset: claim_handler.clientset,
	}
}

func (b *backend) ExecClaim() (ClaimResult, error) {
	for _, condition := range b.ch.service.Status.Conditions {
		switch {
		case condition.ConditionType == clientv1.ServiceNeedToUpdateBackend:
			id := b.ch.service.Spec.Selector[LoadBalancerBackendId]

			for asm_id, subset := range a.subsets {
				for port, addresses := range subset.Flatten() {
					for _, address := range addresses {
						server := Server{
							Id:     id,
							port:   port.Port,
							Scheme: port.Protocol,
							IP:     address.IP,
						}

						if err := a.ch.lb.NewServer(); err != nil {
							return nil, err
						}

						if err := a.ch.lb.UpsertServer(server); err != nil {
							return nil, err
						}
					}

				}
			}
			return ClaimResult{}, nil
		default:
			glog.Infof("Skip frontend attach claim")
			return nil, nil
		}
	}
	return nil, nil
}

//send the next status
func (b *backend) PostExecClaim() clientv1.ServiceConditionType {
	return clientv1.ServiceFrontEndCreated
}
