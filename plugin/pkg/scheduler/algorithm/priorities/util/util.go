// Copyright (c) 2018 Rio Advancement Inc.

package util

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

func GetControllerRef(assemblyfactory *v1.AssemblyFactory) *metav1.OwnerReference {
	if len(assemblyfactory.OwnerReferences) == 0 {
		return nil
	}
	for i := range assemblyfactory.OwnerReferences {
		ref := &assemblyfactory.OwnerReferences[i]
		if ref.Controller != nil && *ref.Controller {
			return ref
		}
	}
	return nil
}
