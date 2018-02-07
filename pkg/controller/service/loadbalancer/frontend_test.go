/* Copyright (c) 2018 Rio Advancement Inc. */

package loadbalancer

import (
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
)

func getFakeNotDoneClaimHandler(t *testing.T) LoadbalancerClaimr {
	_, fp := getFakeProvider(t)
	fakeAranClient := &fake.Clientset{}
	return &frontend{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceWithFrontEndReady(t),
			lb:        fp,
		},
	}
}

func getFakeDoneClaimHandler(t *testing.T) LoadbalancerClaimr {
	_, fp := getFakeProvider(t)
	fakeAranClient := &fake.Clientset{}
	return &frontend{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceWithFrontEndCreated(t),
			lb:        fp,
		},
	}
}

func wrongProvider(t *testing.T) LoadbalancerClaimr {
	_, fp := getFakeProviderNotWorking(t)
	fakeAranClient := &fake.Clientset{}
	return &frontend{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceWithFrontEndReady(t),
			lb:        fp,
		},
	}
}

func TestNewFrontEndInstance(t *testing.T) {
	f := getFakeNotDoneClaimHandler(t)
	if f == nil {
		t.Errorf("NewFrontEnd instance not found")
	}
}

func TestUpsertBackEndAndFrontEnd(t *testing.T) {
	f := getFakeNotDoneClaimHandler(t)
	if f == nil {
		t.Errorf("NewFrontEnd instance not found")
	}

	if _, err := f.ExecClaim(); err != nil {
		t.Errorf("Went wrong while server upserting ERR:%s", err)
	}

	//Need to update status when call postexecclaim over frontend.go
	if p := f.PostExecClaim(); clientv1.ConditionTrue != p.ToUpdate.Status {
		t.Errorf("Frontend status isn't created")
	}
}

func TestUpsertWithWrongProvider(t *testing.T) {
	f := wrongProvider(t)

	if f == nil {
		t.Errorf("Frontend status isn't created")
	}

	if _, err := f.ExecClaim(); err != nil {
		t.Errorf("Went wrong while server upserting ERR:%s", err)
	}
}

func TestUpsertWithCreatedState(t *testing.T) {
	f := getFakeDoneClaimHandler(t)

	if f == nil {
		t.Errorf("Frontend status isn't created")
	}

	if done, err := f.ExecClaim(); done != nil && err != nil {
		t.Errorf("Went wrong while frontEnd created")
	}
}
