/* Copyright (c) 2017 RioCorp Inc. */

package manager

import (
  "k8s.io/api/core/v1"
)


// Assembly must not be nil.
func IsHostNetworkAssembly(assembly *v1.Assembly) bool {
	return false
}

// GetAssemblyFullName returns a name that uniquely identifies a assembly.
func GetAssemblyFullName(assembly *v1.Assembly) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the Instance name format.
	return assembly.Name + "_" + assembly.Namespace
}

// Build the assembly full name from assembly name and namespace.
func BuildAssemblyFullName(name, namespace string) string {
	return name + "_" + namespace
}
