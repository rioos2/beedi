/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
	"testing"
)

func getFakeProviderAccess(t *testing.T) ZoneAccess {
	return ZoneAccess{
		name:     "powerdns",
		endpoint: "http://172.17.0.3:8081",
	}
}

func getFakeProviderAccessBad(t *testing.T) ZoneAccess {
	return ZoneAccess{
		name:     "power",
		endpoint: "http://172.17.0.3:8081",
	}
}

// func getTestService(t *testing.T) *clientv1.Service {
// 	Names := make(map[string]string)
// 	Names["ASM001"] = "dns.megam.io"
// 	service := &clientv1.Service{
// 		Spec: clientv1.ServiceSpec{
// 			Selector:       map[string]string{},
// 			Names:          Names,
// 			ExternalNames:  map[string]string{},
// 			LoadBalancerIP: "http://172.17.0.3:8081",
// 			Type:           clientv1.ServiceTypeExternalName,
// 		},
// 		Status: clientv1.ServiceStatus{
// 			Conditions: []clientv1.ServiceCondition{{
// 				ConditionType: clientv1.ServiceDnsInitializing,
// 			},
// 			},
// 		},
// 	}
// 	return service
// }

func getTestServiceDnsInitialized(t *testing.T) *clientv1.Service {
	Names := make(map[string]string)
	Names["ASM001"] = "dns.megam.io"
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          Names,
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://172.17.0.3:8081",
			Type:           clientv1.ServiceTypeExternalName,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{{
				ConditionType: clientv1.ServiceDnsInitialized,
				Status:        clientv1.ConditionTrue,
			},
			},
		},
	}
	return service
}
