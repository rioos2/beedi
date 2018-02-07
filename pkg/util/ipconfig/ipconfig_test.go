// Copyright (c) 2018 Rio Advancement Inc.

package ipconfig

import (
	"testing"

	"gitlab.com/rioos/beedi/pkg/util/exec"
)

func TestGetDnsSuffixSearchList(t *testing.T) {
	// Simple test
	ipconfigInterface := New(exec.New())

	_, err := ipconfigInterface.GetDnsSuffixSearchList()
	if err != nil {
		t.Errorf("expected success, got %v", err)
	}
}
