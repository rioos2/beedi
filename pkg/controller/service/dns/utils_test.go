/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
	"testing"
)

func newAddressSet(port clientv1.EndpointPort, address []clientv1.EndpointAddress) endpoints.EndpointsFlattener {
	return &endpoints.addressSet{
		port: port,
		address: address,
	}
}

func getSubset(t *testing.T) map[string]endpoints.EndpointsFlattener {
	flattened := endpoints.addressSet{}
	flattened = newAddressSet(clientv1.EndpointPort{Port: "111"}, []clientv1.EndpointAddress{clientv1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "192.168.2.100"}})
	return map[nv1.NetworkPrivateIPv4]flattened{}
}

func getFakeProvider(t *testing.T) (string, providers.Provider) {
	provider := "powerdns"
	endpoint := "http://localhost:8081"
	dns, _ := providers.GetProvider(provider, endpoint, "megam.io")
	fmt.Printf("DNS %+v", dns)
	return provider, dns
}

/// This provider name is faulty
func getFakeProviderNotWorking(t *testing.T) (string, providers.Provider) {
	provider := "power"
	endpoint := "http://localhost:8081"
	dns, _ := providers.GetProvider(provider, endpoint, "megam.io")
	fmt.Printf("DNS %+v", dns)
	return provider, dns
}

func getTestService(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8081",
			Type:           clientv1.ServiceTypeExternalName,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{{
				ConditionType: clientv1.ServiceDnsInitializing,
			},
			},
		},
	}
	return service
}

func getTestServiceInitialized(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8081",
			Type:           clientv1.ServiceTypeExternalName,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceDnsInitialized,
				},
			},
		},
	}
	return service
}

func getTestServiceDnsCreated(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8081",
			Type:           clientv1.ServiceTypeExternalName,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.DnsCreated,
				},
			},
		},
	}
	return service
}
