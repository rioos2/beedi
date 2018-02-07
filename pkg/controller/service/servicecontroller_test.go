/*Copyright (c) 2018 Rio Advancement Inc.*/

package service

import (
	"fmt"
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t             *testing.T
	client        *fake.Clientset
	serviceLister []*v1.Service
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}

func newService(name string, uid string, serviceType v1.ServiceType) *v1.Service {
	return &v1.Service{
		Id: "001",
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default"},
		Spec: v1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://localhost:8182",
			Type:           v1.ServiceTypeLoadBalancer,
		},
		Status: v1.ServiceStatus{
			Conditions: []v1.ServiceCondition{
				{
					ConditionType: v1.ServiceFrontEndReady,
					Status:        v1.ConditionTrue,
				},
			},
		},
	}
}

//Wrap newService so that you dont have to call default argumetns again and again.
func defaultExternalService() *v1.Service {

	return newService("external-balancer", string("123"), v1.ServiceTypeLoadBalancer)

}

func alwaysReady() bool { return true }

func (f *fixture) newController() (*ServiceController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	serviceInformer := informerFactory.Core().V1().Services()

	controller, _ := New("vulcand", "powerdns", "http://localhost:8081", "rioos_api_key", f.client, serviceInformer, "test-cluster")
	controller.serviceListerSynced = alwaysReady
	controller.eventRecorder = record.NewFakeRecorder(100)
	for _, s := range f.serviceLister {
		informerFactory.Core().V1().Services().Informer().GetIndexer().Add(s)
	}
	controller.init()
	f.client.ClearActions() // ignore any client calls made in init()

	return controller, f.client, informerFactory
}

func TestServiceHandlingPlan(t *testing.T) {
	Names := make(map[string]string)
	Names["A001"] = "rioos.megam.io"
	Names["A002"] = "demo.megam.io"
	table := &v1.ServiceList{
		Items: []v1.Service{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "no-external-balancer",
					Namespace: "default",
				},
				Id: "001",
				Spec: v1.ServiceSpec{
					Selector:       map[string]string{},
					Names:          map[string]string{},
					ExternalNames:  map[string]string{},
					LoadBalancerIP: "http://localhost:8182",
					Type:           v1.ServiceTypeLoadBalancer,
				},
				Status: v1.ServiceStatus{
					Conditions: []v1.ServiceCondition{
						{
							ConditionType: v1.ServiceFrontEndReady,
							Status:        v1.ConditionTrue,
						},
					},
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "udp-service",
					Namespace: "default",
				},
				Id: "001",
				Spec: v1.ServiceSpec{
					Selector:       map[string]string{},
					Names:          map[string]string{},
					ExternalNames:  map[string]string{},
					LoadBalancerIP: "http://localhost:8182",
					Type:           v1.ServiceTypeLoadBalancer,
				},
				Status: v1.ServiceStatus{
					Conditions: []v1.ServiceCondition{
						{
							ConditionType: v1.ServiceFrontEndReady,
							Status:        v1.ConditionTrue,
						},
					},
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "0001",
					Namespace: "default",
				},
				Id: "001",
				Spec: v1.ServiceSpec{
					Selector:       map[string]string{v1.LoadBalancerBackendId: "e6422d7d-c48a-11e7-b126-2c600cb668d1"},
					Names:          map[string]string{},
					ExternalNames:  map[string]string{},
					LoadBalancerIP: "http://localhost:8182",
					Type:           v1.ServiceTypeLoadBalancer,
				},
				Status: v1.ServiceStatus{
					Conditions: []v1.ServiceCondition{
						{
							ConditionType: v1.ServiceNeedToUpdateBackend,
							Status:        v1.ConditionTrue,
						},
					},
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "ExternalDns",
					Namespace: "default",
				},
				Id: "A001",
				Spec: v1.ServiceSpec{
					Selector:       map[string]string{},
					Names:          Names,
					ExternalNames:  map[string]string{},
					LoadBalancerIP: "http://localhost:8081",
					Type:           v1.ServiceTypeExternalName,
				},
				Status: v1.ServiceStatus{
					Conditions: []v1.ServiceCondition{{
						ConditionType: v1.ServiceDnsInitialized,
						Status:        v1.ConditionTrue,
					},
					},
				},
			},
		},
	}
	f := newFixture(t)
	for _, item := range table.Items {
		controller, _, _ := f.newController()
		if err := controller.serviceHandlingPlan(&item); err != nil {
			t.Errorf("unexpected error: %#v", err)
		}
	}
}

func TestSyncServiceNotFound(t *testing.T) {
	f := newFixture(t)

	var controller *ServiceController
	testCases := []struct {
		testName   string
		key        string
		updateFn   func()            //Function to manipulate the controller element to simulate error
		expectedFn func(error) error //Expected function if returns nil then test passed, failed otherwise
	}{
		{
			testName: "if an invalid service name is synced",
			key:      "invalid/key/string",
			updateFn: func() {
				controller, _, _ = f.newController()

			},
			expectedFn: func(e error) error {
				//TODO: Expected error is of the format fmt.Errorf("unexpected key format: %q", "invalid/key/string"),
				//TODO: should find a way to test for dependent package errors in such a way that it wont break
				//TODO:	our tests, currently we only test if there is an error.
				//Error should be non-nil
				if e == nil {
					return fmt.Errorf("Expected=unexpected key format: %q, Obtained=nil", "invalid/key/string")
				}
				return nil
			},
		},
		//TODO: see if we can add a test for valid but error throwing service, its difficult right now because synCService() currently runtime.HandleError
		{
			testName: "if valid service",
			key:      "external-balancer",
			updateFn: func() {
				testSvc := defaultExternalService()
				controller, _, _ = f.newController()
				controller.enqueueService(testSvc)
				svc := controller.cache.getOrCreate("/external-balancer")
				svc.state = testSvc
			},
			expectedFn: func(e error) error {
				//error should be nil
				if e != nil {
					return fmt.Errorf("Expected=nil, Obtained=%v", e)
				}
				return nil
			},
		},
	}

	for _, tc := range testCases {

		tc.updateFn()
		obtainedErr := controller.syncService(tc.key)

		//expected matches obtained ??.
		if exp := tc.expectedFn(obtainedErr); exp != nil {
			t.Errorf("%v Error:%v", tc.testName, exp)
		}

		//Post processing, the element should not be in the sync queue.
		_, exist := controller.cache.get(tc.key)
		if exist {
			t.Fatalf("%v working Queue should be empty, but contains %s", tc.testName, tc.key)
		}
	}
}

func TestGoodSyncService(t *testing.T) {

	f := newFixture(t)
	defaultService := defaultExternalService()
	f.serviceLister = append(f.serviceLister, defaultService)

	controller, _, _ := f.newController()
	err := controller.syncService(defaultService.ObjectMeta.Namespace + "/" + defaultService.ObjectMeta.Name)
	if err != nil {
		t.Fatalf("Error while call synSevice, Err:%v", err)
	}
}
