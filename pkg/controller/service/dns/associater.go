package dns

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	_ "gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
	corev1 "k8s.io/api/core/v1"
)

const (
	DefaultTimeToLease int = 86400
	fqdn string = "InternalName"
	iptype string[]= {"private_ipv4", "public_ipv4", "private_ipv6", "public_ipv6"}
)

type associater struct {
	ch            *claimHandler
	groupAddrsMap []corev1.EndpointAddress
}

//Used to claim a loadbalancer frontend or backend.
func NewAssociaterClaim(claim_handler *claimHandler) DNSClaimr {
	repack := endpoints.NewRepackEndpoints(claim_handler.clientset).Repack(claim_handler.service.Id, iptype)
	if repack == nil {
		return nil
	}

	return &associater{
		ch:            claim_handler,
		groupAddrsMap: repack,
	}
}

func (a *associater) ExecClaim() (bool, error) {
	switch a.ch.service.Status.Phase {
	case corev1.ServiceInitialized:
		for k, v := range a.groupAddrsMap {
			// k private_ipv4 ...
			// v map[corev1.EndpointPort][]corev1.EndpointAddress
			for port, addresses := range v {
				rec := utils.DnsRecord{
					Fqdn:    a.ch.service.Spec.Names[eip.IP],
					Records: []string{eip.IP},
					Type:    "A", //this only works for ipv4
					TTL:     DefaultTimeToLease,
				}
				if err := a.ch.pr.AddRecord(rec); err != nil {
					return false, err
				}
			}
		}
		return true, nil
	default:
		glog.Infof("Skip dnsassociate claim")
		return false, nil
	}
}

//send the next status
func (b *associater) PostExecClaim() corev1.ServicePhase {
	return corev1.ServiceDnsCreated
}
