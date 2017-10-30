package loadbalancer

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
	clientv1 "k8s.io/api/core/v1"
)

type backend struct {
	ch  *claimHandler
	ips []api.EndpointAddress
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEnd(claim_handler *claimHandler) *LoadBalancerClaim {
	usables := NewUsableEndpoints(ch.clientset, ch.service.id).FilterReady()
	if usables == nil {
		return nil
	}

	return &backend{
		ch:  claim_handler,
		ips: usables,
	}
}

func (b *backend) ExecClaim() (String, error) {
	//Rathish. Will the Phase get updated or Conditions ?
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready:
		if lbBackEnd, err := b.ch.lb.NewBackEnd(util.ConvertServiceToResource(b.ch.service)); err != nil {
			return nil, err
		}
		if err = lbBackEnd.UpsertBackEnd(lbBackEnd); err != nil {
			return nil, err
		}

		for i, backEndIp := range b.ips {
			//Rathish, update the Server {}
			server := Server{}
			if err = lbBackEnd.UpsertServer(lbBackEnd, server); err != nil {
			}
		}
		return b.toUpdateStatus(), nil
	default:
		glog.Infof("Skip backend claim")
		return nil, nil
	}
}

//send the next status
func (b *bacnkend) PostExecClaim() string {
	return LOADBALACER_BACKEND_UPDATED
}
