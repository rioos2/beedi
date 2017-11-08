/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	"gitlab.com/rioos/beedi/pkg/api/service"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	_ "gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
)

type associater struct {
	ch      *claimHandler
	subsets map[string]endpoints.EndpointsFlattener
}

//Used to claim a EndpointsFlattener.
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

//Create Dns Record in Dns Provider(powerdns).
func (a *associater) ExecClaim() (bool, error) {
	for _, condition := range a.ch.service.Status.Conditions {
		switch {
		case condition.ConditionType == clientv1.ServiceDnsInitialized && condition.Status == clientv1.ConditionTrue:
			for asm_id, subset := range a.subsets {
				for _, addresses := range subset.Flatten() {
					IPtypes := a.splitIPs(addresses)

					for iptype, addr := range IPtypes {
						fqdn := a.ch.service.Spec.Names[asm_id]
						rec := utils.DnsRecord{
							Fqdn:    fqdn,
							Records: addr,
							Type:    iptype,
							TTL:     nv1.DefaultTimeToLease,
						}

						if provider := getProviderForFQDN(fqdn, a.ch.zonesMap); provider != nil {
							if err := provider.AddRecord(rec); err != nil {
								return false, err
							}
						} else {
							return false, fmt.Errorf("DNS provider not found for %s", fqdn)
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
	return false, nil
}

// Split IPtype to IPs.
func (b *associater) splitIPs(addresses []clientv1.EndpointAddress) map[string][]string {
	IPtypes := make(map[string][]string, 0)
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
func (b *associater) PostExecClaim() service.ServiceConditionPairs {
	return service.ServiceConditionPairs{
		Current: clientv1.ServiceCondition{
			ConditionType: clientv1.ServiceDnsInitialized,
			Status:        clientv1.ConditionFalse,
			Reason:        "ServiceDnsInitialized",
			Message:       "Dns is Initialized",
		},
		ToUpdate: clientv1.ServiceCondition{
			ConditionType: clientv1.DnsCreated,
			Status:        clientv1.ConditionTrue,
			Reason:        "ServiceFrontEndCreated",
			Message:       "Dns Records Created",
		},
	}
}
