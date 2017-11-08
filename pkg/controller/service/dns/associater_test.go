/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	// "fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
)

// Get Provider with Service status Initializing
// func getFakeNotDoneClaimHandler(t *testing.T) DNSClaimr {
// 	fakeAranClient := &fake.Clientset{}
// 	_, fp := getFakeProvider(t)
// 	return &associater{
// 		ch: &claimHandler{
// 			clientset: fakeAranClient,
// 			service:   getTestService(t),
// 			pr:        fp,
// 		},
// 		subsets: NewTestEndpointsFlattenerMap(t),
// 	}
// }

// Get Provider with Service status Initialized
func getFakeDoneClaimHandler(t *testing.T) DNSClaimr {
	_, fp := getFakeProvider(t)
	fakeAranClient := &fake.Clientset{}
	return &associater{
		ch: &claimHandler{
			clientset: fakeAranClient,
			service:   getTestServiceDnsInitialized(t),
			pr:        fp,
		},
		subsets: NewTestEndpointsFlattenerMap(t),
	}
}

// service status is initializing
// func TestNewAssociatorInstance(t *testing.T) {
// 	f := getFakeNotDoneClaimHandler(t)
// 	if f == nil {
// 		t.Errorf("NewAssociator instance not found")
// 	}
// }

// Dns Record Creation with Good provider
func TestDnsRecordCreation(t *testing.T) {
	f := getFakeDoneClaimHandler(t)
	if f == nil {
		t.Errorf("New DnsRecord instance not found")
	}
	done, _ := f.ExecClaim()
	if !done {
		t.Errorf("Went wrong while creating DnsRecord")
	}

	//Need to update status when call postexecclaim over frontend.go
	if p := f.PostExecClaim(); clientv1.ConditionTrue != p.ToUpdate.Status {
		t.Errorf("DnsRecord status is n't created")
	}
}

// Test with wrong provider
// func TestDnsRecordCreationWithWrongProvider(t *testing.T) {
// 	fp, _ := getFakeProviderNotWorking(t)
// 	if fp != nil {
// 		fmt.Errorf("Loaded a wrong provider")
// 	}
// }
