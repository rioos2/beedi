/*Copyright 2017 The Rioos Authors.*/

package controller

import (
	"reflect"
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

var (
	productionLabel         = map[string]string{"type": "production"}
	testLabel               = map[string]string{"type": "testing"}
	productionLabelSelector = labels.Set{"type": "production"}.AsSelector()
	testLabelSelector       = labels.Set{"type": "testing"}.AsSelector()
	controllerUID           = "123"
)

func newControllerRef(controller metav1.Object) *metav1.OwnerReference {
	var controllerKind = v1beta1.SchemeGroupVersion.WithKind("Fake")
	blockOwnerDeletion := true
	isController := true
	return &metav1.OwnerReference{
		APIVersion:         controllerKind.GroupVersion().String(),
		Kind:               controllerKind.Kind,
		Name:               "Fake",
		UID:                controller.GetUID(),
		BlockOwnerDeletion: &blockOwnerDeletion,
		Controller:         &isController,
	}
}

func newAssembly(assemblyName string, label map[string]string, owner metav1.Object) *v1.Assembly {
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      assemblyName,
			Labels:    label,
			Namespace: metav1.NamespaceDefault,
		},
		Spec: v1.AssemblySpec{
			Containers: []v1.Container{
				{
					Image: "foo/bar",
				},
			},
		},
	}
	if owner != nil {
		assembly.OwnerReferences = []metav1.OwnerReference{*newControllerRef(owner)}
	}
	return assembly
}

func TestClaimAssemblys(t *testing.T) {
	controllerKind := schema.GroupVersionKind{}
	type test struct {
		name        string
		manager     *AssemblyControllerRefManager
		assemblys        []*v1.Assembly
		filters     []func(*v1.Assembly) bool
		claimed     []*v1.Assembly
		released    []*v1.Assembly
		expectError bool
	}
	var tests = []test{
		{
			name: "Claim assemblys with correct label",
			manager: NewAssemblyControllerRefManager(&FakeAssemblyControl{},
				&v1.ReplicationController{},
				productionLabelSelector,
				controllerKind,
				func() error { return nil }),
			assemblys:    []*v1.Assembly{newAssembly("assembly1", productionLabel, nil), newAssembly("assembly2", testLabel, nil)},
			claimed: []*v1.Assembly{newAssembly("assembly1", productionLabel, nil)},
		},
		func() test {
			controller := v1.ReplicationController{}
			controller.UID = string(controllerUID)
			now := metav1.Now()
			controller.DeletionTimestamp = &now
			return test{
				name: "Controller marked for deletion can not claim assemblys",
				manager: NewAssemblyControllerRefManager(&FakeAssemblyControl{},
					&controller,
					productionLabelSelector,
					controllerKind,
					func() error { return nil }),
				assemblys:    []*v1.Assembly{newAssembly("assembly1", productionLabel, nil), newAssembly("assembly2", productionLabel, nil)},
				claimed: nil,
			}
		}(),
		func() test {
			controller := v1.ReplicationController{}
			controller.UID = string(controllerUID)
			now := metav1.Now()
			controller.DeletionTimestamp = &now
			return test{
				name: "Controller marked for deletion can not claim new assemblys",
				manager: NewAssemblyControllerRefManager(&FakeAssemblyControl{},
					&controller,
					productionLabelSelector,
					controllerKind,
					func() error { return nil }),
				assemblys:    []*v1.Assembly{newAssembly("assembly1", productionLabel, &controller), newAssembly("assembly2", productionLabel, nil)},
				claimed: []*v1.Assembly{newAssembly("assembly1", productionLabel, &controller)},
			}
		}(),
		func() test {
			controller := v1.ReplicationController{}
			controller2 := v1.ReplicationController{}
			controller.UID = string(controllerUID)
			controller2.UID = string("AAAAA")
			return test{
				name: "Controller can not claim assemblys owned by another controller",
				manager: NewAssemblyControllerRefManager(&FakeAssemblyControl{},
					&controller,
					productionLabelSelector,
					controllerKind,
					func() error { return nil }),
				assemblys:    []*v1.Assembly{newAssembly("assembly1", productionLabel, &controller), newAssembly("assembly2", productionLabel, &controller2)},
				claimed: []*v1.Assembly{newAssembly("assembly1", productionLabel, &controller)},
			}
		}(),
		func() test {
			controller := v1.ReplicationController{}
			controller.UID = string(controllerUID)
			return test{
				name: "Controller releases claimed assemblys when selector doesn't match",
				manager: NewAssemblyControllerRefManager(&FakeAssemblyControl{},
					&controller,
					productionLabelSelector,
					controllerKind,
					func() error { return nil }),
				assemblys:    []*v1.Assembly{newAssembly("assembly1", productionLabel, &controller), newAssembly("assembly2", testLabel, &controller)},
				claimed: []*v1.Assembly{newAssembly("assembly1", productionLabel, &controller)},
			}
		}(),
		func() test {
			controller := v1.ReplicationController{}
			controller.UID = string(controllerUID)
			assemblyToDelete1 := newAssembly("assembly1", productionLabel, &controller)
			assemblyToDelete2 := newAssembly("assembly2", productionLabel, nil)
			now := metav1.Now()
			assemblyToDelete1.DeletionTimestamp = &now
			assemblyToDelete2.DeletionTimestamp = &now

			return test{
				name: "Controller does not claim orphaned assemblys marked for deletion",
				manager: NewAssemblyControllerRefManager(&FakeAssemblyControl{},
					&controller,
					productionLabelSelector,
					controllerKind,
					func() error { return nil }),
				assemblys:    []*v1.Assembly{assemblyToDelete1, assemblyToDelete2},
				claimed: []*v1.Assembly{assemblyToDelete1},
			}
		}(),
	}
	for _, test := range tests {
		claimed, err := test.manager.ClaimAssemblys(test.assemblys)
		if test.expectError && err == nil {
			t.Errorf("Test case `%s`, expected error but got nil", test.name)
		} else if !reflect.DeepEqual(test.claimed, claimed) {
			t.Errorf("Test case `%s`, claimed wrong assemblys. Expected %v, got %v", test.name, assemblyToStringSlice(test.claimed), assemblyToStringSlice(claimed))
		}

	}
}

func assemblyToStringSlice(assemblys []*v1.Assembly) []string {
	var names []string
	for _, assembly := range assemblys {
		names = append(names, assembly.Name)
	}
	return names
}
