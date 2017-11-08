/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
)

var (
	provider string = "powerdns"
	endpoint string = "http://172.17.0.3:8081"
)

func TestDnsRecordService(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca, err := NewClaimAttacher(fakeAranClient, provider, endpoint, getTestServiceDnsInitialized(t))
	fmt.Printf("claim attacher %#v", ca)
	if err = ca.Attach(); err != nil {
		t.Errorf("Went wrong while calling attach mtd and service condition : ServiceWithDnsInitialized")
	}
}

// func TestDnsRecordWithInitializedCondition(t *testing.T) {
// 	fakeAranClient := &fake.Clientset{}
// 	ca := NewClaimAttacher(fakeAranClient, provider, getTestServiceDnsInitialized(t))
// 	if err := ca.Attach(); err != nil {
// 		t.Errorf("Went wrong while calling attach mtd and service condition : ServiceWithDnsCreated")
// 	}
// }
