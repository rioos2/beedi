/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer

import (
	"testing"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns"
)

func getServiceWithNeedToUpdateBackends(t *testing.T) LoadbalancerClaimr {
	_, fp := getFakeProvider(t)
	fakeAranClient := &fake.Clientset{}
	return &backend{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceWithNeedToUpdateBackend(t),
			lb:        fp,
		},
		subsets: dns.NewTestEndpointsFlattenerMap(t),
	}
}

func getServiceWithNeedToUpdateBackendWithoutSelector(t *testing.T) LoadbalancerClaimr {
	_, fp := getFakeProvider(t)
	fakeAranClient := &fake.Clientset{}
	return &backend{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceWithoutSelector(t),
			lb:        fp,
		},
		subsets: dns.NewTestEndpointsFlattenerMap(t),
	}
}

func wrongServerProvider(t *testing.T) LoadbalancerClaimr {
	_, fp := getFakeProviderNotWorking(t)
	fakeAranClient := &fake.Clientset{}
	return &backend{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceWithNeedToUpdateBackend(t),
			lb:        fp,
		},
		subsets: dns.NewTestEndpointsFlattenerMap(t),
	}
}

func TestNewBackEndInstance(t *testing.T) {
	f := getServiceWithNeedToUpdateBackends(t)
	if f == nil {
		t.Errorf("NewBackEnd instance not found")
	}
}

func TestServerUpsertWithWrongProvider(t *testing.T) {
	f := wrongServerProvider(t)

	if f == nil {
		t.Errorf("NewBackEnd instance not found")
	}

	if _, err := f.ExecClaim(); err != nil {
		t.Errorf("Went wrong while server upserting ERR:%s", err)
	}
}

func TestServiceSelectorIsEmpty(t *testing.T) {
	f := getServiceWithNeedToUpdateBackendWithoutSelector(t)

	if f == nil {
		t.Errorf("NewBackEnd instance not found")
	}

	if _, err := f.ExecClaim(); err != nil {
		t.Errorf("Went wrong while server upserting ERR:%s", err)
	}
}

func TestServiceSelectorHasBackEndID(t *testing.T) {
	f := getServiceWithNeedToUpdateBackends(t)

	if f == nil {
		t.Errorf("NewBackEnd instance not found")
	}

	if _, err := f.ExecClaim(); err != nil {
		t.Errorf("Went wrong while server upserting ERR:%s", err)
	}

	if newStatus, _ := f.PostExecClaim(); clientv1.ServiceBackEndCreated != newStatus {
		t.Errorf("Backend status isn't updated")
	}
}
