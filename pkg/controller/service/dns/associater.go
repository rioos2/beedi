package dns

import (
	"github.com/golang/glog"
	clientv1 "k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service"
)

type associater struct {
	ch  *claimHandler
	ips []clientv1.EndpointAddress
}

//Used to claim a loadbalancer frontend or backend.
func NewAssociaterClaim(claim_handler *claimHandler) DNSClaimr {
	usables := service.NewUsableEndpoints(claim_handler.clientset, claim_handler.service.id).FilterReady()
	if usables == nil {
		return nil
	}

	return &associater {
		ch:  claim_handler,
		ips: usables,
	}
}

func (a *associater) ExecClaim() (bool, error) {
	fqdn := a.ch.service.Spec
	switch service.Status.Phase {
	case clientv1.Service.DNSUpdateReady:
		dns := a.ch.pr

  	for i, backEnd := range a.ips {
			//rajesh create the record
			rec := DNSRecord{}
			if err = dns.AddRecord(fqdn.names,"","",86400); err != nil {
        return nil,err
      }
		}
		return true, nil
	default:
		glog.Infof("Skip dnsassociate claim")
		return false, nil
	}
}

//send the next status
func (b *associater) PostExecClaim() string {
	return corev1.Service.DNSUpdated
}
