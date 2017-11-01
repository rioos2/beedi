/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer

import (
	"os"
	"path"
	"testing"

	"k8s.io/api/core/v1"
	utiltesting "k8s.io/client-go/util/testing"
)

func getFakeNotDoneClaimHandler(t *testing.T) (string, providers.LoadBalancer) {
	&claimHandler{
		clientset: "",
		service:   getFakeSeviceStatusFronteEndNotDone(),
		lb:        getFakeProvider(),
	}
}

func getFakeDoneClaimHandler(t *testing.T) (string, providers.LoadBalancer) {
	&claimHandler{
		clientset: "",
		service:   getFakeSeviceStatusFrontEndDone(),
		lb:        getFakeProvider(),
	}
}


func TestNewFrontEndInstance(t *testing.T) {
  f =  NewFrontEnd(getFakeNotDoneClaimHandler())
  if f !=nil {
    //errror
  }
}

func TestUpsertFrontEnd(t *testing.T) {
  ch := getFakeNotDoneClaimHandler()

  f =  NewFrontEnd(ch)
  if f !=nil {
    //errror
  }
  u := f.ExecClaim()
  //check the status of u

  //check if upsert is done using GetUpsertFrontEnd() from ch.lb

  p := f.PostExecClaim()
  //check the data in p is as per the status


}


func TestUpsertFrontEndDone(t *testing.T) {
  f =  NewFrontEnd(getFakeDoneClaimHandler())
  if f !=nil {
    //errror
  }

}

func TestUpsertFrontEndDuplicate(t *testing.T) {
  f =  NewFrontEnd(getFakeNotDoneClaimHandler())
  if f !=nil {
    //errror
  }
  f.upsert
  //f.
  //heck if upsert is done ? GetUpsert
}
