// Copyright (c) 2018 Rio Advancement Inc.

package app

import (
	"testing"
)

func TestSchedulerConfiguratorFailure(t *testing.T) {
	sc := &schedulerConfigurator{
		// policyfile and algorithm are intentionally undefined.
	}
	_, error := sc.Create()
	if error == nil {
		t.Fatalf("Expected error message when creating with incomplete configurator.")
	}
}
