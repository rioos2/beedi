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
	return &backend {
		ch:      claim_handler,
	}
}

func (b *frontend) ExecClaim() (String, error) {
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready: // when ready need update frontend
		genreatedResource := ResourceGenFrontEnd(service)
		obj := lb.NewFrontend(genreatedResource) // Here need to called engine and call frontend
		//check err case
		//update service status
	case clientv1.ServiceNeedtoupdate:
		//call when backend needtoupdatebackend
		//check err case
	default:
		glog.Infof("Service type is empty")
		return nil
	}
	return b.NextStatus(), nil
}

func (b *frontend) NextStatus() {
  return nil
}
