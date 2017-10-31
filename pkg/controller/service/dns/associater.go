package dns

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	//"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
	corev1 "k8s.io/api/core/v1"
)

type associater struct {
	ch  *claimHandler
	ips []corev1.EndpointAddress
}

//Used to claim a loadbalancer frontend or backend.
func NewAssociaterClaim(claim_handler *claimHandler) DNSClaimr {
	usables := endpoints.NewUsableEndpoints(claim_handler.clientset, claim_handler.service.Id).FilterReady("")
	if usables == nil {
		return nil
	}

	return &associater{
		ch:  claim_handler,
		ips: usables,
	}
}

func (a *associater) ExecClaim() (bool, error) {
	switch a.ch.service.Status.Phase {
	case corev1.ServiceInitialized:
		dns := a.ch.pr

		/*
				fqdn := a.ch.service.Spec
				for i, backEnd := range a.ips {
					rec := utils.DnsRecord{}
					if err := dns.AddRecord(fqdn.names,"","",86400); err != nil {
		        return nil,err
		      }
				}*/
		return true, nil
	default:
		glog.Infof("Skip dnsassociate claim")
		return false, nil
	}
}

//send the next status
func (b *associater) PostExecClaim() corev1.ServicePhase {
	return corev1.DnsCreated
}

/*func (b *associater) convertAsDnsRecord() []utils.DnsRecord {
	for i, backEnd := range a.ips {
		rec := utils.DnsRecord{}
		if err = dns.AddRecord(fqdn.names,"","",86400); err != nil {
			return nil,err
		}
	}
}*/
