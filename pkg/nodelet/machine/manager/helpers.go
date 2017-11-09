/* Copyright (c) 2017 RioCorp Inc. */

package machines

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// Assembly must not be nil.
func IsHostNetworkAssembly(assembly *v1.Assembly) bool {
	return true
}

// GetAssemblyFullName returns a name that uniquely identifies a assembly.
func GetAssemblyFullName(assembly *v1.Assembly) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the Instance name format.
	return assembly.GetFullName()
}

// Build the assembly full name from assembly name and domain.
func BuildAssemblyFullName(name, domain string) string {
	return name + "-" + domain
}
