/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	_ "gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
)

type associater struct {
	ch      *claimHandler
	subsets map[string]endpoints.EndpointsFlattener
}

//Used to claim a loadbalancer frontend or backend.
func NewAssociaterClaim(claim_handler *claimHandler) DNSClaimr {
	repacks, err := endpoints.NewRepackEndpoints(claim_handler.clientset).Repack(claim_handler.service.Id, nv1.NetworkPrivateTypes)
	if err != nil {
		return nil
	}

	return &associater{
		ch:      claim_handler,
		subsets: repacks,
	}
}

func (a *associater) ExecClaim() (bool, error) {
	switch a.ch.service.Status.Phase {
	case corev1.ServiceInitialized:
		for asm_id, subset := range a.subsets {
			for _, addresses := range subset.Flatten() {
				IPtypes := a.convertToIPs(addresses)
				for iptype, addr := range IPtypes {
					rec := utils.DnsRecord{
						Fqdn:    a.ch.service.Spec.Names[asm_id],
						Records: addr,
						Type:    iptype,
						TTL:     nv1.DefaultTimeToLease,
					}
					if err := a.ch.pr.AddRecord(rec); err != nil {
						return false, err
					}
				}
			}
		}
		return true, nil
	default:
		glog.Infof("Skip dnsassociate claim")
		return false, nil
	}
}

func (b *associater) convertToIPs(addresses []corev1.EndpointAddress) map[string][]string {
	var IPtypes map[string][]string
	for _, addr := range addresses {
		if addr.ProtocolVersion == nv1.IP4Version {
			IPtypes[nv1.IP4type] = append(IPtypes[nv1.IP4type], addr.IP)
		} else {
			IPtypes[nv1.IP6type] = append(IPtypes[nv1.IP6type], addr.IP)
		}
	}
	return IPtypes
}

//send the next status
func (b *associater) PostExecClaim() corev1.ServicePhase {
	return corev1.ServiceDnsCreated
}
