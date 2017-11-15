/* Copyright (c) 2017 RioCorp Inc. */

package pod

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/configmap"
	"gitlab.com/rioos/beedi/pkg/nodelet/secret"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"reflect"
	"testing"
)

// Stub out mirror client for testing purpose.
func newTestManager() *basicManager {
	secretManager := secret.NewFakeManager()
	configMapManager := configmap.NewFakeManager()
	manager := NewBasicAssemblyManager(secretManager, configMapManager).(*basicManager)
	return manager
}

// Tests that assemblys/maps are properly set after the pod update, and the basic
// methods work correctly.
func TestGetSetAssemblys(t *testing.T) {
	mirrorPod := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         "123456789",
			Name:        "bar",
			Namespace:   "default",
			Annotations: map[string]string{"rioos.io/endpoint": "api"},
		},
	}
	staticPod := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         "123456789",
			Name:        "bar",
			Namespace:   "default",
			Annotations: map[string]string{"rioos.io/endpoint": "api"},
		},
	}

	expectedPods := []*v1.Assembly{
		{
			ObjectMeta: metav1.ObjectMeta{
				UID:         "123456789",
				Name:        "bar",
				Namespace:   "default",
				Annotations: map[string]string{"rioos.io/endpoint": "api"},
			},
		},
		staticPod,
	}
	updates := append(expectedPods, mirrorPod)
	assemblyManager := newTestManager()
	assemblyManager.SetAssemblys(updates)

	// Tests that all regular assemblys are recorded correctly.
	actualPods := assemblyManager.GetAssemblys()
	if len(actualPods) != len(expectedPods) {
		t.Errorf("expected %d assemblys, got %d assemblys; expected assemblys %#v, got assemblys %#v", len(expectedPods), len(actualPods),
			expectedPods, actualPods)
	}
	for _, expected := range expectedPods {
		found := false
		for _, actual := range actualPods {
			if actual.UID == expected.UID {
				if !reflect.DeepEqual(&expected, &actual) {
					t.Errorf("assembly was recorded incorrectly. expect: %#v, got: %#v", expected, actual)
				}
				found = true
				break
			}
		}
		if !found {
			t.Errorf("pod %q was not found in %#v", expected.UID, actualPods)
		}
	}
	// Tests UID translation works as expected.
	if uid := assemblyManager.TranslateAssemblyUID(mirrorPod.UID); uid != staticPod.UID {
		t.Errorf("unable to translate UID %q to the static POD's UID %q s",
			mirrorPod.UID, staticPod.UID)
	}

	// Test the basic Get methods.
	actualPod, ok := assemblyManager.GetAssemblyByFullName("bar_default")
	if !ok || !reflect.DeepEqual(actualPod, staticPod) {
		t.Errorf("unable to get assembly by full name; expected: %#v, got: %#v", staticPod, actualPod)
	}
	actualPod, ok = assemblyManager.GetAssemblyByName("default", "bar")
	if !ok || !reflect.DeepEqual(actualPod, staticPod) {
		t.Errorf("unable to get pod by name; expected: %#v, got: %#v", staticPod, actualPod)
	}

}

func TestDeleteAssemblys(t *testing.T) {
	mirrorPod := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         types.UID("mirror-assembly-uid"),
			Name:        "mirror-static-assembly-name",
			Namespace:   metav1.NamespaceDefault,
			Annotations: map[string]string{"rioos.io/endpoint": "api"},
		},
	}
	staticPod := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:         types.UID("static-assembly-uid"),
			Name:        "mirror-static-assembly-name",
			Namespace:   metav1.NamespaceDefault,
			Annotations: map[string]string{"rioos.io/endpoint": "api"},
		},
	}

	expectedPods := []*v1.Assembly{
		{
			ObjectMeta: metav1.ObjectMeta{
				UID:         types.UID("extra-assembly-uid"),
				Name:        "extra-assembly-name",
				Namespace:   metav1.NamespaceDefault,
				Annotations: map[string]string{"rioos.io/endpoint": "api"},
			},
		},
		staticPod,
	}
	updates := append(expectedPods, mirrorPod)
	assemblyManager := newTestManager()
	assemblyManager.SetAssemblys(updates)

	assemblyManager.DeleteAssembly(staticPod)

	actualPods := assemblyManager.GetAssemblys()

	fmt.Println("---- Actual Pods ----")
	fmt.Printf("%#v \n", actualPods)
	fmt.Println("---- Actual Pods ----")

	if len(actualPods) == len(expectedPods) {
		t.Fatalf("Run DeleteAssembly() error, expected %d assemblys, got %d assemblys; ", len(expectedPods)-1, len(actualPods))
	}

	orphanedMirrorPodNames := assemblyManager.getOrphanedMirrorAssemblyNames()
	expectedOrphanedMirrorPodNameNum := 1
	if len(orphanedMirrorPodNames) != expectedOrphanedMirrorPodNameNum {
		t.Fatalf("Run getOrphanedMirrorPodNames() error, expected %d orphaned mirror assemblys, got %d orphaned mirror assemblys; ", expectedOrphanedMirrorPodNameNum, len(orphanedMirrorPodNames))
	}

	expectedOrphanedMirrorPodName := mirrorPod.Name + "_" + mirrorPod.Namespace
	if orphanedMirrorPodNames[0] != expectedOrphanedMirrorPodName {
		t.Fatalf("Run getOrphanedMirrorPodNames() error, expected orphaned mirror assembly name : %s, got orphaned mirror assembly name %s; ", expectedOrphanedMirrorPodName, orphanedMirrorPodNames[0])
	}
}
