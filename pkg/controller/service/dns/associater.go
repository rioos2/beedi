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
)

type associater struct {
	ch  *claimHandler
	ips []corev1.EndpointAddress
}

//Used to claim a loadbalancer frontend or backend.
func NewAssociaterClaim(claim_handler *claimHandler) DNSClaimr {
	usables := endpoints.NewUsableEndpoints(claim_handler.clientset).FilterReady()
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
		var IP, name string
		name = a.ch.service.Spec.Name[fdqn]
		lb_IP := a.ch.service.Spec.LoadBalancerIP
		if lb_IP != "" {
			IP = lb_IP
		}
		for _, eip := range a.ips {
			rec := utils.DnsRecord{
				Fqdn:    a.ch.service.Spec.Names[fqdn],
				Records: []string{eip.IP},
				Type:    "A", //this only works for ipv4
				TTL:     DefaultTimeToLease,
			}
			if err := a.ch.pr.AddRecord(rec); err != nil {
				return false, err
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
