package loadbalancer

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	clientv1 "k8s.io/api/core/v1"
	nv1 "k8s.io/api/networking/v1"
)

type backend struct {
	ch *claimHandler
	subsets map[string]endpoints.EndpointsFlattener
	clientset clientset.Interface
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEnd(claim_handler *claimHandler) LoadbalancerClaimr {
	repack, err := endpoints.NewRepackEndpoints(claim_handler.clientset).Repack(claim_handler.service.Id, nv1.NetworkPrivateTypes)

	if err != nil {
		return nil
	}

	// if usables == nil {
	// 	return nil
	// }
// usables := []clientv1.EndpointAddress{}
	return &backend{
		ch: claim_handler,
		subsets: repack,
		clientset: claim_handler.clientset,
	}
}

func (b *backend) ExecClaim() (bool, error) {
	switch b.ch.service.Status.Phase {
	case clientv1.ServiceNeedToUpdateBackend:
		backEnd, err := b.ch.lb.NewBackend(ConvertServiceToResource(b.ch.service.Spec.LoadBalancerIP))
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
