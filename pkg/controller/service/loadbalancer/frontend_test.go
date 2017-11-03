/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer


import (
	"testing"
 clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
 "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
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

func TestNewFrontEndInstance(t *testing.T) {
  f :=  getFakeNotDoneClaimHandler(t)
  if f !=nil {
    t.Errorf("NewFrontEnd instance not found")
  }
}

func TestUpsertFrontEnd(t *testing.T) {

  f :=  getFakeNotDoneClaimHandler(t)
  if f != nil {
    t.Errorf("NewFrontEnd instance not found")
  }

  done, _ := f.ExecClaim()
  if !done {
   t.Errorf("Went wrong while upserting frontend")
  }

  // t.Errorf("Done result: %+v", done)

  //fe := ch.lb.GetUpsertFrontEnd()
  //check if upsert is done using GetUpsertFrontEnd() from ch.lb

  if p := f.PostExecClaim(); clientv1.ServiceConditionType == p {
   t.Errorf("Frontend status isn't created")
  }
}

func TestUpsertFrontEndDone(t *testing.T) {
  f :=  getFakeDoneClaimHandler(t)

  if f !=nil {
   t.Errorf("Frontend status isn't created")
  }

  if done, err := f.ExecClaim(); !done && err == nil{
   t.Errorf("Already frontEnd created")
  }
}

func TestUpsertFrontEndDuplicate(t *testing.T) {

  f :=  getFakeNotDoneClaimHandler(t)
  if f !=nil {
   t.Errorf("NewFrontEnd instance not found")
  }
  if _, err := f.ExecClaim(); err != nil {
   t.Errorf("Error while doing upserting frontend, Err: %q", err)
  }
}

// func TestUpsertFrontEndDuplicate(t *testing.T) {
//
//   f :=  getFakeNotDoneClaimHandler()
//   if f !=nil {
//    t.Errorf("NewFrontEnd instance not found")
//   }
//   addFrontEnd := f.lb.NewFrontend()
// }
