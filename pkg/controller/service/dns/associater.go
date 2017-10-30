package dns

import (
	"fmt"
	"github.com/golang/glog"
	clientv1 "k8s.io/api/core/v1"
)

type associater struct {
	ch  *claimHandler
	ips []api.EndpointAddress
}

//Used to claim a loadbalancer frontend or backend.
func NewAssociaterClaim(claim_handler *claimHandler) *DNSClaimr {
	usables := NewUsableEndpoints(ch.clientset, ch.service.id).FilterReady()
	if usables == nil {
		return nil
	}

	return &associater {
		ch:  claim_handler,
		ips: usables,
	}
}

func (a *associater) ExecClaim() error {
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready:
		dns := a.ch.pr

  	for i, backEndIp := range a.ips {
			rec := DNSRecord{}
			if err = dns.AddRecord(rec); err != nil {
        return err
      }
		}
		return nil
	default:
		glog.Infof("Skip dnsassociate claim")
		return nil, nil
	}
}

//send the next status
func (b *bacnkend) PostExecClaim() string {
	return "DNSUpdated"
}
