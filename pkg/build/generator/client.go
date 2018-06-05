/* Copyright (c) 2018 Rio Advancement Inc. */

package generator

import (
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
)

// BuildConfigInstantiator provides methods for instantiating builds from build configs
type BuildConfigInstantiator interface {
	Instantiate(request *buildapi.BuildRequest) (*buildapi.Build, error)
}
