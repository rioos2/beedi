/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
)

// func getFakeNotDoneClaimHandler(t *testing.T) DNSClaimr {
// 	fakeAranClient := &fake.Clientset{}
// 	_, fp := getFakeProvider(t)
// 	return &associater{
// 		ch: &claimHandler{
// 			clientset: fakeAranClient,
// 			service:   getTestService(t),
// 			pr:        fp,
// 		},
// 		subsets: NewTestClaimCollector(t),
// 	}
// }

func getFakeDoneClaimHandler(t *testing.T) DNSClaimr {
	_, fp := getFakeProvider(t)
	fmt.Println("----fake provider-----")
	fmt.Printf("%#v",fp)
	fmt.Println("----fake provider-----")
	fakeAranClient := &fake.Clientset{}
	return &associater{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceDnsCreated(t),
			pr:        fp,
		},
		subsets: NewTestClaimCollector(t),
	}
}

// Test faulty provider.
// func wrongProvider(t *testing.T) DNSClaimr {
// 	_, fp := getFakeProviderNotWorking(t)
// 	fakeAranClient := &fake.Clientset{}
// 	return &associater{
// 		ch: &claimHandler{
// 			clientset: fakeAranClient,
// 			service:   getTestServiceInitialized(t),
// 			pr:        fp,
// 		},
// 		subsets: NewTestClaimCollector(t),
// 	}
// }

// func TestNewAssociatorInstance(t *testing.T) {
// 	f := getFakeNotDoneClaimHandler(t)
// 	if f == nil {
// 		t.Errorf("NewAssociator instance not found")
// 	}
// }

func TestDnsRecordCreation(t *testing.T) {
	f := getFakeDoneClaimHandler(t)
	if f == nil {
		t.Errorf("New DnsRecord instance not found")
	}
	done, _ := f.ExecClaim()
	if !done {
		t.Errorf("Went wrong while creating DnsRecord")
	}

	//Need to update status when call postexecclaim over associater.go
	if p := f.PostExecClaim(); clientv1.ServiceDnsCreated == p {
		t.Errorf("DnsRecord status isn't created")
	}
}

// func TestDnsRecordCreationWithWrongProvider(t *testing.T) {
// 	f := wrongProvider(t)
//
// 	if f == nil {
// 		t.Errorf("DnsRecord status isn't created")
// 	}
//
// 	if done, err := f.ExecClaim(); !done && err == nil {
// 		t.Errorf("Dns record already created")
// 	}
// }
