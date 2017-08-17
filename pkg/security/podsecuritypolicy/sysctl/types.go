// Copyright (c) 2017 RioCorp Inc.

package sysctl

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// SysctlsStrategy defines the interface for all sysctl strategies.
type SysctlsStrategy interface {
	// Validate ensures that the specified values fall within the range of the strategy.
	Validate(pod *api.Pod) field.ErrorList
}
