// Copyright (c) 2018 Rio Advancement Inc.

package assembly

import (
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// GetContainerStatus extracts the status of container "name" from "statuses".
// It also returns if "name" exists.
func AssemblyFactoryToCommonFactory(af *v1.AssemblyFactory) *v1.CommonFactory {
	common := &v1.CommonFactory{
		TypeMeta:   apihelpers.TypeMeta(af),
		ObjectMeta: af.ObjectMeta,
		Spec:       &CommonFactorySpec{},
		Id:         af.Id,
	}
	if af.Spec != nil {
		common.Spec.Affinity = af.Spec.Affinity
		common.Spec.Tolerations = af.Spec.Tolerations
		common.Spec.NodeSelector = af.Spec.NodeSelector
	}
	return
}
