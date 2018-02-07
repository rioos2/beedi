// Copyright (c) 2018 Rio Advancement Inc.

package announced

import (
	"reflect"
	"testing"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

func TestFactoryRegistry(t *testing.T) {
	regA := make(APIGroupFactoryRegistry)
	regB := make(APIGroupFactoryRegistry)

	if err := regA.AnnounceGroup(&GroupMetaFactoryArgs{
		GroupName:              "foo",
		VersionPreferenceOrder: []string{"v2", "v1"},
		ImportPrefix:           "pkg/apis/foo",
		RootScopedKinds:        sets.NewString("namespaces"),
	}); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if err := regA.AnnounceGroupVersion(&GroupVersionFactoryArgs{
		GroupName:   "foo",
		VersionName: "v1",
	}); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if err := regA.AnnounceGroupVersion(&GroupVersionFactoryArgs{
		GroupName:   "foo",
		VersionName: "v2",
	}); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if err := regB.AnnouncePreconstructedFactory(NewGroupMetaFactory(
		&GroupMetaFactoryArgs{
			GroupName:              "foo",
			VersionPreferenceOrder: []string{"v2", "v1"},
			ImportPrefix:           "pkg/apis/foo",
			RootScopedKinds:        sets.NewString("namespaces"),
		},
		VersionToSchemeFunc{"v1": nil, "v2": nil},
	)); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !reflect.DeepEqual(regA, regB) {
		t.Errorf("Expected both ways of registering to be equivalent, but they were not.\n\n%#v\n\n%#v\n", regA, regB)
	}
}
