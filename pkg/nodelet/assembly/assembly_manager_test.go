/*Copyright (c) 2018 Rio Advancement Inc.*/

package pod

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/secret"
	"gitlab.com/rioos/beedi/pkg/nodelet/settingmap"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"reflect"
	"testing"
)

// Stub out test client for testing purpose.
func newTestManager() *basicManager {
	secretManager := secret.NewFakeManager()
	settingMapManager := settingmap.NewFakeManager()
	manager := NewBasicAssemblyManager(secretManager, settingMapManager).(*basicManager)
	return manager
}

// Tests that assemblys/maps are properly set after the assembly update, and the basic
// methods work correctly.
func TestGetSetAssemblys(t *testing.T) {
	testAssembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         "987654321",
			Name:        "bar",
			Namespace:   "default",
			Annotations: map[string]string{"rioos.sh/endpoint": "api"},
		},
	}
	staticAssembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         "123456789",
			Name:        "bar",
			Namespace:   "default",
			Annotations: map[string]string{"rioos.sh/endpoint": "api"},
		},
	}

	updates := []*v1.Assembly{
		{
			ObjectMeta: metav1.ObjectMeta{
				UID:         "999999999",
				Name:        "taco",
				Namespace:   "default",
				Annotations: map[string]string{"rioos.sh/endpoint": "api"},
			},
		},
		staticAssembly,
	}
	expectedAssemblys := append(updates, testAssembly)
	assemblyManager := newTestManager()
	assemblyManager.SetAssemblys(expectedAssemblys)

	// Tests that all regular assemblys are recorded correctly.
	actualAssemblys := assemblyManager.GetAssemblys()
	if len(actualAssemblys) != len(expectedAssemblys) {
		t.Errorf("expected %d assemblys, got %d assemblys; expected assemblys %#v, got assemblys %#v", len(expectedAssemblys), len(actualAssemblys),
			expectedAssemblys, actualAssemblys)
	}
	for _, expected := range expectedAssemblys {
		found := false
		for _, actual := range actualAssemblys {
			if actual.UID == expected.UID {
				if !reflect.DeepEqual(&expected, &actual) {
					t.Errorf("assembly was recorded incorrectly. expect: %#v, got: %#v", expected, actual)
				}
				found = true
				break
			}
		}
		if !found {
			t.Errorf("assembly %q was not found in %#v", expected.UID, actualAssemblys)
		}
	}
	// Tests UID translation works as expected.
	// if uid := assemblyManager.TranslateAssemblyUID(testAssembly.UID); uid != staticAssembly.UID {
	// 	t.Errorf("unable to translate UID %q to the static ASSEMBLY's UID %q s",
	// 		testAssembly.UID, staticAssembly.UID)
	// }

	// Test the basic Get methods.
	// actualAssembly, ok := assemblyManager.GetAssemblyByFullName("bar")
	// if !ok || !reflect.DeepEqual(actualAssembly, staticAssembly) {
	// 	t.Errorf("unable to get assembly by full name; expected: %#v, got: %#v", staticAssembly, actualAssembly)
	// }
	// actualAssembly, ok = assemblyManager.GetAssemblyByName("default", "bar")
	// if !ok || !reflect.DeepEqual(actualAssembly, staticAssembly) {
	// 	t.Errorf("unable to get assembly by name; expected: %#v, got: %#v", staticAssembly, actualAssembly)
	// }

}

func TestDeleteAssemblys(t *testing.T) {
	testAssembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         string("extra-assembly-uid"),
			Name:        "extra-assembly-name",
			Namespace:   metav1.NamespaceDefault,
			Annotations: map[string]string{"rioos.sh/endpoint": "api"},
		},
	}
	staticAssembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         string("static-assembly-uid"),
			Name:        "test-static-assembly-name",
			Namespace:   metav1.NamespaceDefault,
			Annotations: map[string]string{"rioos.sh/endpoint": "api"},
		},
	}

	expectedAssemblys := []*v1.Assembly{
		{
			ObjectMeta: metav1.ObjectMeta{
				UID:         string("extra-assembly-uid"),
				Name:        "extra-assembly-name",
				Namespace:   metav1.NamespaceDefault,
				Annotations: map[string]string{"rioos.sh/endpoint": "api"},
			},
		},
		staticAssembly,
	}
	updates := append(expectedAssemblys, testAssembly)
	assemblyManager := newTestManager()
	assemblyManager.SetAssemblys(updates)

	assemblyManager.DeleteAssembly(staticAssembly)

	actualAssemblys := assemblyManager.GetAssemblys()

	if len(actualAssemblys) == len(expectedAssemblys) {
		t.Fatalf("Run DeleteAssembly() error, expected %d assemblys, got %d assemblys; ", len(expectedAssemblys)-1, len(actualAssemblys))
	}
}
