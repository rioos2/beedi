/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
	"testing"
)

func getFakeProvider(t *testing.T) (string, providers.Provider) {
	provider := "powerdns"
	endpoint := "http://172.17.0.3:8081"
	dns, _ := providers.GetProvider(provider, endpoint, "megam.io")
	fmt.Printf("DNS %+v", dns)
	fmt.Println("*****dns*******")
	fmt.Printf("%#v",dns)
	fmt.Println("*****dns*******")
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
