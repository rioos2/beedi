/*
Copyright (c) 2018 Rio Advancement Inc.

*/

package runtime

import (
	. "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	ctest "gitlab.com/rioos/beedi/pkg/nodelet/runtime/testing"
	"reflect"
	"testing"
	"time"
)

func compareAssemblys(t *testing.T, expected []*ctest.FakeAssembly, actual []*Assembly) {
	if len(expected) != len(actual) {
		t.Errorf("expected %d assemblys, got %d instead", len(expected), len(actual))
	}
	for i := range expected {
		if !reflect.DeepEqual(expected[i].Assembly, actual[i]) {
			t.Errorf("expected %#v, got %#v", expected[i].Assembly, actual[i])
		}
	}
}

func TestGetAssemblys(t *testing.T) {
	runtime := &ctest.FakeRuntime{}
	expected := []*ctest.FakeAssembly{{Assembly: &Assembly{ID: "1111"}}, {Assembly: &Assembly{ID: "2222"}}, {Assembly: &Assembly{ID: "3333"}}}
	runtime.AssemblyList = expected
	cache := NewTestRuntimeCache(runtime)
	actual, err := cache.GetAssemblys()
	if err != nil {
		t.Errorf("unexpected error %v", err)
	}

	compareAssemblys(t, expected, actual)
}

func TestForceUpdateIfOlder(t *testing.T) {
	runtime := &ctest.FakeRuntime{}
	cache := NewTestRuntimeCache(runtime)

	// Cache old assemblys.
	oldassemblys := []*ctest.FakeAssembly{{Assembly: &Assembly{ID: "1111"}}}
	runtime.AssemblyList = oldassemblys
	cache.UpdateCacheWithLock()

	// Update the runtime to new assemblys.
	newassemblys := []*ctest.FakeAssembly{{Assembly: &Assembly{ID: "1111"}}, {Assembly: &Assembly{ID: "2222"}}, {Assembly: &Assembly{ID: "3333"}}}
	runtime.AssemblyList = newassemblys

	// An older timestamp should not force an update.
	cache.ForceUpdateIfOlder(time.Now().Add(-20 * time.Minute))
	actual := cache.GetCachedAssemblys()
	compareAssemblys(t, oldassemblys, actual)

	// A newer timestamp should force an update.
	cache.ForceUpdateIfOlder(time.Now().Add(20 * time.Second))
	actual = cache.GetCachedAssemblys()
	compareAssemblys(t, newassemblys, actual)
}
