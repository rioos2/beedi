/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package runtime

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/api/v1/ref"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

var ImplicitContainerPrefix string = "implicitly required container "

// GenerateContainerRef returns an *v1.ObjectReference which references the given container
// within the given pod. Returns an error if the reference can't be constructed or the
// container doesn't actually belong to the pod.
//
// This function will return an error if the provided Pod does not have a selfLink,
// but we expect selfLink to be populated at all call sites for the function.
func GenerateContainerRef(assembly *v1.Assembly, container *v1.Container) (*v1.ObjectReference, error) {
	fieldPath, err := fieldPath(assembly, container)
	if err != nil {
		// TODO: figure out intelligent way to refer to containers that we implicitly
		// start (like the pod infra container). This is not a good way, ugh.
		fieldPath = ImplicitContainerPrefix + container.Name
	}
	ref, err := ref.GetPartialReference(api.Scheme, assembly, fieldPath)
	if err != nil {
		return nil, err
	}
	return ref, nil
}

// fieldPath returns a fieldPath locating container within pod.
// Returns an error if the container isn't part of the pod.
func fieldPath(assembly *v1.Assembly, container *v1.Container) (string, error) {
	// for i := range pod.Spec.Containers {
	// 	here := &pod.Spec.Containers[i]
	// 	if here.Name == container.Name {
	// 		if here.Name == "" {
	// 			return fmt.Sprintf("spec.containers[%d]", i), nil
	// 		} else {
	// 			return fmt.Sprintf("spec.containers{%s}", here.Name), nil
	// 		}
	// 	}
	// }
	// for i := range pod.Spec.InitContainers {
	// 	here := &pod.Spec.InitContainers[i]
	// 	if here.Name == container.Name {
	// 		if here.Name == "" {
	// 			return fmt.Sprintf("spec.initContainers[%d]", i), nil
	// 		} else {
	// 			return fmt.Sprintf("spec.initContainers{%s}", here.Name), nil
	// 		}
	// 	}
	// }
	return "", fmt.Errorf("container %#v not found in pod %#v", container, assembly)
}
