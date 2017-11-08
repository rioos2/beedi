/* Copyright (c) 2017 RioCorp Inc. */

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

  done, _ := f.ExecClaim()
  if done == nil {
    t.Errorf("Went wrong while upserting frontend")
  }

  //Need to update status when call postexecclaim over frontend.go
  if newStatus, _ := f.PostExecClaim(); clientv1.ServiceFrontEndCreated != newStatus {
    t.Errorf("Frontend status isn't created")
  }
}

func TestUpsertWithWrongProvider(t *testing.T) {
  f := wrongProvider(t)

  if f == nil {
    t.Errorf("Frontend status isn't created")
  }

  if done, err := f.ExecClaim(); done == nil && err == nil {
    t.Errorf("Went wrong while frontEnd created")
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
