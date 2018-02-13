/* Copyright (c) 2018 Rio Advancement Inc. */

package dns

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	"gitlab.com/rioos/beedi/pkg/api/service"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	_ "gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
	"net"
	"strings"
)

type associater struct {
	ch      *claimHandler
	subsets map[string]endpoints.EndpointsFlattener
}

//Used to claim a EndpointsFlattener.
func NewAssociaterClaim(claim_handler *claimHandler) DNSClaimr {
	var factory_id string
	for _, owner := range claim_handler.service.ObjectMeta.GetOwnerReferences() {
		if owner.Kind == "AssemblyFactory" {
			factory_id = owner.UID
		}
	}
	repacks, err := endpoints.NewRepackEndpoints(claim_handler.clientset).Repack(factory_id, nv1.NetworkPrivateTypes)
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
		case condition.ConditionType == corev1.ServiceDnsInitializing && condition.Status == corev1.ConditionTrue:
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
			return true, nil
		}
	}
	return false, nil
}

// Check IPs are Valid also split IPs into particular versions.
func (b *associater) splitIPs(addresses []corev1.EndpointAddress) map[string][]string {
	IPtypes := make(map[string][]string, 0)
	for _, addr := range addresses {
		if addr.ProtocolVersion == nv1.NetworkPrivateIPv4 {
			validIP := net.ParseIP(addr.IP)

			if validIP.To4() == nil {
				fmt.Errorf("%v is not a valid IPv4 address\n", validIP)
			}

			IPtypes[nv1.IP4type] = append(IPtypes[nv1.IP4type], addr.IP)
		} else {

			if strings.Contains(addr.IP, ":") == false {
				fmt.Errorf("%v is not a valid IP address\n", addr.IP)
			}
			validIP := net.ParseIP(addr.IP)
			if validIP.To16() == nil {
				fmt.Errorf("%v is not a valid IP address\n", validIP)
			}
			IPtypes[nv1.IP6type] = append(IPtypes[nv1.IP6type], addr.IP)
		}
	}
	return IPtypes
}

//send the next status
func (b *associater) PostExecClaim() service.ServiceConditionPairs {
	return service.ServiceConditionPairs{
		Current: corev1.ServiceCondition{
			ConditionType: corev1.DnsCreated,
			Status:        corev1.ConditionFalse,
			Reason:        "ServiceDnsCreating",
			Message:       "Dns is creating",
		},
		ToUpdate: corev1.ServiceCondition{
			ConditionType: corev1.DnsCreated,
			Status:        corev1.ConditionTrue,
			Reason:        "ServiceDnsCreated",
			Message:       "Dns records created",
		},
	}
}
