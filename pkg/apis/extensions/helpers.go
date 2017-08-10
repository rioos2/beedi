// Copyright (c) 2017 RioCorp Inc.

package extensions

import (
	"strings"
)

// SysctlsFromPodSecurityPolicyAnnotation parses an annotation value of the key
// SysctlsSecurityPolocyAnnotationKey into a slice of sysctls. An empty slice
// is returned if annotation is the empty string.
func SysctlsFromPodSecurityPolicyAnnotation(annotation string) ([]string, error) {
	if len(annotation) == 0 {
		return []string{}, nil
	}

	return strings.Split(annotation, ","), nil
}

// PodAnnotationsFromSysctls creates an annotation value for a slice of Sysctls.
func PodAnnotationsFromSysctls(sysctls []string) string {
	return strings.Join(sysctls, ",")
}
