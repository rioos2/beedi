/* Copyright (c) 2018 Rio Advancement Inc. */

package dns

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
)

var (
	provider string = "powerdns"
	endpoint string = "http://localhost:8081"
	apikey   string = "rioos_api_key"
)

func TestDnsRecordService(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca, err := NewClaimAttacher(fakeAranClient, provider, endpoint, apikey, getTestServiceDnsInitialized(t))
	if err = ca.Attach(); err != nil {
		t.Errorf("Went wrong while calling attach and service condition : ServiceWithDnsInitialized")
	}
}
