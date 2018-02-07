// Copyright (c) 2018 Rio Advancement Inc.

package apimachinery

import (
	"testing"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
)

func TestAdd(t *testing.T) {
	gm := GroupMeta{
		GroupVersion: schema.GroupVersion{
			Group:   "test",
			Version: "v1",
		},
		GroupVersions: []schema.GroupVersion{{Group: "test", Version: "v1"}},
	}

	gm.AddVersionInterfaces(schema.GroupVersion{Group: "test", Version: "v1"}, nil)
	if e, a := 1, len(gm.InterfacesByVersion); e != a {
		t.Errorf("expected %v, got %v", e, a)
	}

	// GroupVersions is unchanged
	if e, a := 1, len(gm.GroupVersions); e != a {
		t.Errorf("expected %v, got %v", e, a)
	}
}
