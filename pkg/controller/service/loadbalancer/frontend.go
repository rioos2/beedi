package loadbalancer

import (
	"github.com/golang/glog"
	clientv1 "k8s.io/api/core/v1"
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

func (b *frontend) ExecClaim() (bool, error) {
	switch b.ch.service.Status.Phase {
	case clientv1.ServiceFrontendReady:
	  frontEnd, err := b.ch.lb.NewFrontend(ConvertServiceToResource(b.ch.service.Spec.LoadBalancerIP));
			if err != nil {
			return false, err
		}

		if err = b.ch.lb.UpsertFrontend(frontEnd); err != nil {
			return false, err
		}
		return true, nil
	default:
		glog.Infof("Skip frontend attach claim")
		return false, nil
	}
}

//send the next status
func (b *frontend) PostExecClaim() clientv1.ServicePhase {
	return clientv1.ServiceFrontendcreated
}
