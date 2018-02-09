/* Copyright (c) 2018 Rio Advancement Inc. */

package loadbalancer

import (
	"fmt"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
	rioos "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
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
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{{
				ConditionType: clientv1.ServiceFrontEndInitializing,
				Status:        clientv1.ConditionTrue,
			},
			},
		},
	}
	return service
}

func getTestServiceWithFrontEndReady(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceFrontEndReady,
					Status:        clientv1.ConditionTrue,
				},
			},
		},
	}
	return service
}

func getTestServiceBothReady(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceFrontEndReady,
					Status:        clientv1.ConditionTrue,
				},
				{
					ConditionType: clientv1.ServiceNeedToUpdateBackend,
					Status:        clientv1.ConditionTrue,
				},
			},
		},
	}
	return service
}

func getTestServiceWithFrontEndCreated(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceFrontEndCreated,
					Status:        clientv1.ConditionTrue,
				},
			},
		},
	}
	return service
}

func getTestServiceWithNeedToUpdateBackend(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{clientv1.LoadBalancerBackendId: "04078368-c096-11e7-80f8-2c600cb668d1"}, //Backend ip
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceNeedToUpdateBackend,
					Status:        clientv1.ConditionTrue,
				},
			},
		},
	}
	return service
}

func getTestServiceWithBackEndCreated(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{clientv1.LoadBalancerBackendId: "01234"},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceBackEndCreated,
					Status:        clientv1.ConditionTrue,
				},
			},
		},
	}
	return service
}

func getTestServiceWithoutSelector(t *testing.T) *clientv1.Service {
	service := &clientv1.Service{
		Id: "001",
		Spec: clientv1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           clientv1.ServiceTypeLoadBalancer,
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{
				{
					ConditionType: clientv1.ServiceBackEndInitializing,
					Status:        clientv1.ConditionTrue,
				},
			},
		},
	}
	return service
}

func TestCanSupport(t *testing.T) {
	provider, _ := getFakeProvider(t)

	if provider != "vulcand" {
		t.Errorf("Provider is vulcand")
	}
}

func TestConvertServiceToResurce(t *testing.T) {
	fakeService := getTestService(t)
	resource := ConvertServiceToResource(fakeService.Spec.LoadBalancerIP)

	if resource == nil {
		fmt.Printf("Went error while try to convert service to resource")
	}
	if resource.Route.Empty() {
		fmt.Printf("IP not updated on route")
	}
}

func TestConvertServerListToResource(t *testing.T) {
	fakeService := getTestService(t)

	serverList := rioos.ServerList{}
	for i := 0; i < 2; i++ {
		server := rioServer("http", "1.1.1.1", i)
		serverList = append(serverList, server)
	}
	resource := ConvertServerListToResource(fakeService.Spec.LoadBalancerIP, serverList)

	if resource == nil {
		fmt.Printf("Went error while try to convert serviceList to resource")
	}
	if resource.ID() == "" {
		fmt.Printf("Went error while try to convert serviceList to resource")
	}
	if len(resource.Servers()) == 0 {
		fmt.Printf("Went error while try to convert serviceList to resource")
	}

}
