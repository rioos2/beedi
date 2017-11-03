/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer

import (
	"fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
	"testing"
)

func getFakeProvider(t *testing.T) (string, providers.LoadBalancer) {
	provider := "vulcand"
	lbip := "http://localhost:8182"
	lb, _ := LoadProvider(provider, lbip)
	fmt.Printf("Load balancer %+v", lb)
	return provider, lb
}

/// This provider has a faulty url with a slash at the end.
func getFakeProviderNotWorking(t *testing.T) (string, providers.LoadBalancer) {
	provider := "vulcand"
	lbip := "http://localhost:8182/"
	lb, _ := LoadProvider(provider, lbip)
	fmt.Printf("Load balancer %+v", lb)
	return provider, lb
}

func getTestService(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           "loadbalancer",
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{{
				ConditionType: clientv1.ServiceFrontEndInitializing,
			},
			},
		},
	}
	return service
}

func getTestServiceWithFrontEndReady(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           "loadbalancer",
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceFrontEndReady,
				},
			},
		},
	}
	return service
}

func getTestServiceWithFrontEndCreated(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           "loadbalancer",
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceFrontEndCreated,
				},
			},
		},
	}
	return service
}

func TestCanSupport(t *testing.T) {
	provider, _ := getFakeProvider(t)

	if !(provider == "vulcand") {
		t.Errorf("Provider is vulcand")
	}
}

func TestConvertServiceToResurce(t *testing.T) {
	fakeService := getTestService(t)
	resource := ConvertServiceToResource(fakeService.Spec.LoadBalancerIP)

	if resource == nil {
		fmt.Printf("Went error while try to convert service to resource")
	}
}
