package loadbalancer

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
	clientv1 "k8s.io/api/core/v1"
)

type frontend struct {
	ch *claimHandler
}

//Used to claim a loadbalancer frontend or backend.
func NewFrontEndClaim(claim_handler *claimHandler) *LoadBalancerClaim {
	return &backend{
		ch: claim_handler,
	}
}

func (b *frontend) ExecClaim() (String, error) {
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready:
		if lbFrontEnd, err := b.ch.lb.NewFrontend(util.ConvertServiceToResource(b.ch.service)); err != nil {
			return nil, err
		}

		if err = lbFrontEnd.UpsertFrontend(lbFrontEnd); err != nil {
			return nil, err
		}
		return b.toUpdateStatus(), nil
	default:
		glog.Infof("Skip frontend claim")
		return nil, nil
	}
}

//send the next status
func (b *frontend) PostExecClaim() string {
	return "LoadbalancerFrontEndUpdated"
}
