// Copyright (c) 2018 Rio Advancement Inc.

package util

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

func GetControllerRef(factory *v1.CommonFactory) *metav1.OwnerReference {
	if len(factory.OwnerReferences) == 0 {
		return nil
	}
	for i := range factory.OwnerReferences {
		ref := &factory.OwnerReferences[i]
		if ref.Controller != nil && *ref.Controller {
			return ref
		}
	}
	return nil
}
