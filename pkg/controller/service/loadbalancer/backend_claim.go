package loadbalancer

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
	clientv1 "k8s.io/api/core/v1"
)

type backend struct {
	ch *claimHandler
}

//Used to claim a loadbalancer frontend or backend.
func NewBackEndClaim(claim_handler *claimHandler) *LoadBalancerClaim {
	return &backend{
		ch: claim_handler,
	}
}

func (b *backend) ExecClaim() (String, error) {
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready:
		if lbFrontEndInstance, err := b.ch.lb.NewBackEnd(util.ConvertServiceToResource(b.ch.service)); err != nil {
			return nil, err
		}
		//ips of servers that are ready.
		if err = lbFrontEndInstance.Upsert(ips); err != nil {
			return nil, err
		}
		return b.toUpdateStatus(), nil
	default:
		glog.Infof("Skip backend claim")
		return nil, nil
	}
}

//send the next status
func (b *bacnkend) toUpdateStatus() string {
	return nil
}
