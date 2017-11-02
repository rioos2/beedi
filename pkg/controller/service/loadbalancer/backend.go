package loadbalancer

import (
	"github.com/golang/glog"
	// "gitlab.com/rioos/beedi/pkg/api/endpoints"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	// "k8s.io/api/endpoints"
	clientv1 "k8s.io/api/core/v1"
)

type backend struct {
	ch        *claimHandler
	ips       []clientv1.EndpointAddress
	clientset clientset.Interface
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEnd(claim_handler *claimHandler) LoadbalancerClaimr {
	// usables := endpoints.NewUsableEndpoints(claim_handler.clientset, claim_handler.service.Id).FilterReady(claim_handler.service.Id)

	// if usables == nil {
	// 	return nil
	// }
usables := []clientv1.EndpointAddress{}
	return &backend{
		ch:        claim_handler,
		ips:       usables,
		clientset: claim_handler.clientset,
	}
}

func (b *backend) ExecClaim() (bool, error) {
	switch b.ch.service.Status.Phase {
	case clientv1.ServiceNeedToUpdateBackend:
		backEnd, err := b.ch.lb.NewBackend(ConvertServiceToResource(b.ch.service.Spec.LoadBalancerIP));
		if err != nil {
			return false, err
		}
		if err = b.ch.lb.UpsertBackend(backEnd); err != nil {
			return false, err
		}

		return true, nil
	default:
		glog.Infof("Skip backend attach claim")
		return false, nil
	}
}

//send the next status
func (b *backend) PostExecClaim() clientv1.ServicePhase {
	return clientv1.ServiceBackendcreated
}
