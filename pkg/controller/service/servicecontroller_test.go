/*
 Copyright (c) 2017 RioCorp Inc.
*/

package service

import (
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const region = "us-central"

func newService(name string, uid types.UID, serviceType v1.ServiceType) *v1.Service {
	return &v1.Service{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"}, Spec: v1.ServiceSpec{Type: serviceType}}
}

//Wrap newService so that you dont have to call default argumetns again and again.
func defaultExternalService() *v1.Service {

	return newService("external-balancer", types.UID("123"), v1.ServiceTypeLoadBalancer)

}

func alwaysReady() bool { return true }

func newController() (*ServiceController, *fake.Clientset) {
	// client := fake.NewSimpleClientset()
	client := &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(client, controller.NoResyncPeriodFunc())
	serviceInformer := informerFactory.Core().V1().Services()

	controller, _ := New("vulcand", "powerdns", "http://localhost:5555", client, serviceInformer, "test-cluster")
	controller.serviceListerSynced = alwaysReady
	controller.eventRecorder = record.NewFakeRecorder(100)

	controller.init()
	client.ClearActions() // ignore any client calls made in init()

	return controller, client
}

func TestCreateExternalLoadBalancer(t *testing.T) {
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
								Status: v1.ConditionTrue,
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
								Status: v1.ConditionTrue,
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
								Status: v1.ConditionTrue,
							},
						},
					},
			},
		},
	}

	for _, item := range table.Items {
		controller, _ := newController()
		if err := controller.checkService(&item); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	}
}

/*
func TestSyncService(t *testing.T) {

	var controller *ServiceController
	var cloud *fakecloud.FakeCloud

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
				controller, cloud, _ = newController()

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
		 We cannot open this test case as syncService(key) currently runtime.HandleError(err) and suppresses frequently occurring errors
		{
			testName: "if an invalid service is synced",
			key: "somethingelse",
			updateFn: func() {
				controller, cloud, _ = newController()
				srv := controller.cache.getOrCreate("external-balancer")
				srv.state = defaultExternalService()
			},
			expectedErr: fmt.Errorf("Service somethingelse not in cache even though the watcher thought it was. Ignoring the deletion."),
		},

		//TODO: see if we can add a test for valid but error throwing service, its difficult right now because synCService() currently runtime.HandleError
		{
			testName: "if valid service",
			key:      "external-balancer",
			updateFn: func() {
				testSvc := defaultExternalService()
				controller, cloud, _ = newController()
				controller.enqueueService(testSvc)
				svc := controller.cache.getOrCreate("external-balancer")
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
*/
