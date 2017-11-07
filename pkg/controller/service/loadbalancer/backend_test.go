/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer

import (
  clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
  "testing"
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
 }
}

func getServiceWithNeedToUpdateBackendWithoutSelector(t *testing.T) LoadbalancerClaimr {
 _, fp := getFakeProvider(t)
 fakeAranClient := &fake.Clientset{}
 return &backend{
  ch: &claimHandler{
   clientset: fakeAranClient,
   service:   getTestServiceWithNeedToUpdateBackendWithoutSelector(t),
   lb:        fp,
  },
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

  if done, err := f.ExecClaim(); done == nil && err == nil {
    t.Errorf("Went wrong while server upserting")
  }
}

func TestServiceSelectorIsEmpty(t *testing.T) {
  f := getServiceWithNeedToUpdateBackendWithoutSelector(t)

  if f == nil {
    t.Errorf("NewBackEnd instance not found")
  }

  if done, err := f.ExecClaim(); done == nil && err == nil {
    t.Errorf("Went wrong while server upserting")
  }
}

func TestServiceSelectorHasBackEndID(t *testing.T) {
  f := getServiceWithNeedToUpdateBackends(t)

  if f == nil {
    t.Errorf("NewBackEnd instance not found")
  }

  if done, err := f.ExecClaim(); done != nil && err == nil {
    t.Errorf("Went wrong while server upserting")
  }
}

//success case
func TestServerUpserting(t *testing.T) {
  f := getServiceWithNeedToUpdateBackends(t)
  if f == nil {
    t.Errorf("NewBackEnd instance not found")
  }

  done, _ := f.ExecClaim()
  if done == nil {
    t.Errorf("Went wrong while server upserting")
  }

  if p := f.PostExecClaim(); clientv1.ServiceNeedToUpdateBackend == p {
    t.Errorf("Server status isn't updated")
  }
}
