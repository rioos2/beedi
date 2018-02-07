// Copyright (c) 2018 Rio Advancement Inc.

// TODO: This GetVersion/GetGroup arrangement is temporary and will be replaced
// with a GroupAndVersion type.
package util

import "strings"

func GetVersion(groupVersion string) string {
	s := strings.Split(groupVersion, "/")
	if len(s) != 2 {
		// e.g. return "v1" for groupVersion="v1"
		return s[len(s)-1]
	}
	return s[1]
}

func GetGroup(groupVersion string) string {
	s := strings.Split(groupVersion, "/")
	if len(s) == 1 {
		// e.g. return "" for groupVersion="v1"
		return ""
	}
	return s[0]
}

// GetGroupVersion returns the "group/version". It returns "version" is if group
// is empty. It returns "group/" if version is empty.
func GetGroupVersion(group, version string) string {
	if len(group) == 0 {
		return version
	}
	return group + "/" + version
}
