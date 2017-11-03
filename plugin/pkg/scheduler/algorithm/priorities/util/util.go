// Copyright (c) 2017 RioCorp Inc.

package util

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

func GetControllerRef(assembly *v1.Assembly) *metav1.OwnerReference {
	if len(assembly.OwnerReferences) == 0 {
		return nil
	}
	for i := range assembly.OwnerReferences {
		ref := &assembly.OwnerReferences[i]
		if ref.Controller != nil && *ref.Controller {
			return ref
		}
	}
	return nil
}
