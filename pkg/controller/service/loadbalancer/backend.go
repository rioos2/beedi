package loadbalancer

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	clientv1 "k8s.io/api/core/v1"
)

type backend struct {
	ch        *claimHandler
	ips       []clientv1.EndpointAddress
	clientset string
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEnd(claim_handler *claimHandler) LoadbalancerClaimr {
	usables := endpoints.NewUsableEndpoints(claim_handler.clientset, claim_handler.service.Id).FilterReady("")

	if usables == nil {
		return nil
	}

	return &backend{
		ch:        claim_handler,
		ips:       usables,
		clientset: claim_handler.clientset,
	}
}

func (b *backend) ExecClaim() (bool, error) {
	//Rathish. Will the Phase get updated or Conditions ?
	switch b.ch.service.Status.Phase {
	case clientv1.ServiceNeedToUpdateBackend:
		if backEnd, err := b.ch.lb.NewBackend(ConvertServiceToResource(b.ch.service)); err != nil {
			return false, err
		}
		if err := backEnd.UpsertBackEnd(backEnd); err != nil {
			return false, err
		}

		for i, backEndIp := range b.ips {
			//Rathish, update the Server {}
			server := Server{}
			if err = lbBackEnd.UpsertServer(lbBackEnd, server); err != nil {
			}
		}
		return true, nil
	default:
		glog.Infof("Skip backend attach claim")
		return false, nil
	}
}

//send the next status
func (b *backend) PostExecClaim() corev1.ServicePhase {
	return clientv1.ServiceBackendcreated
}
