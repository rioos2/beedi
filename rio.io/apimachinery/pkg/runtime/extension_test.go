// Copyright (c) 2018 Rio Advancement Inc.

package runtime_test

import (
	"encoding/json"
	"testing"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
)

func TestEmbeddedRawExtensionMarshal(t *testing.T) {
	type test struct {
		Ext runtime.RawExtension
	}

	extension := test{Ext: runtime.RawExtension{Raw: []byte(`{"foo":"bar"}`)}}
	data, err := json.Marshal(extension)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != `{"Ext":{"foo":"bar"}}` {
		t.Errorf("unexpected data: %s", string(data))
	}
}
