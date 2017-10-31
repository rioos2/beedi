package loadbalancer

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/vulcand"
	clientv1 "k8s.io/api/core/v1"
)

type frontend struct {
	ch *claimHandler
}

//Used to claim a loadbalancer frontend or backend.
func NewFrontEnd(claim_handler *claimHandler) *LoadBalancerClaim {
	return &backend{
		ch: claim_handler,
	}
}

func (b *frontend) ExecClaim() (String, error) {
	switch b.ch.service.Status.Phase {
	case clientv1.Service.LoadBalancerReady:
		if  frontEnd, err := b.ch.lb.NewFrontend(util.ConvertServiceToResource(b.ch.service)); err != nil {
			return nil, err
		}

		if err = frontEnd.UpsertFrontend(frontEnd); err != nil {
			return nil, err
		}
		return true, nil
	default:
		glog.Infof("Skip frontend attach claim")
		return false, nil
	}
}

//send the next status
func (b *frontend) PostExecClaim() string {
	return clientv1.Service.LoadBalancerFrontEndUpdated
}
