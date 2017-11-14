// Copyright (c) 2017 RioCorp Inc.

package containers

import (
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
)

type ContainerConverters interface {
	Converters
	ConvertAssemblyToCreateContainer(assembly *corev1.Assembly) *runtimeapi.CreateContainerRequest
}
