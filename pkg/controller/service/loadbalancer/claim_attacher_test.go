/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer

import (
  clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
  "testing"
)

var (
	provider string     = "vulcand"
)

func TestGoodFrontEndservice(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca := NewClaimAttacher(fakeAranClient, provider, getTestServiceWithFrontEndReady(t))
		if err := ca.Attach(); err != nil {
			t.Errorf("Went wrong while calling attach mtd and service condition : ServiceWithFrontEndReady")
		}
}

func TestGoodBackEndservice(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca := NewClaimAttacher(fakeAranClient, provider, getTestServiceWithNeedToUpdateBackend(t))
		if err := ca.Attach(); err != nil {
			t.Errorf("Went wrong while calling attach mtd and service condition : ServiceWithNeedToUpdateBackend")
		}
}

func TestFrontEndServiceWithCreatedCondition(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca := NewClaimAttacher(fakeAranClient, provider, getTestServiceWithFrontEndCreated(t))
		if err := ca.Attach(); err != nil {
			t.Errorf("Went wrong while calling attach mtd and service condition : ServiceWithFrontEndCreated")
		}
}

func TestBackEndServiceWithCreatedCondition(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca := NewClaimAttacher(fakeAranClient, provider, getTestServiceWithBackEndCreated(t))
		if err := ca.Attach(); err != nil {
			t.Errorf("Went wrong while calling attach mtd and service condition : ServiceWithBackEndCreated")
		}
}

func TestServiceBothReadyCondition(t *testing.T) {
	fakeAranClient := &fake.Clientset{}
	ca := NewClaimAttacher(fakeAranClient, provider, getTestServiceBothReady(t))
		if err := ca.Attach(); err != nil {
			t.Errorf("Went wrong while calling attach mtd and service condition : Both ready condition")
		}
}
