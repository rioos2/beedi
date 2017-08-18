/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package helper

import (
	"fmt"
	"strings"

	"gitlab.com/rioos/beedi/pkg/api/helper"
	"k8s.io/api/core/v1"
)


// AddOrUpdateTolerationInAssemblySpec tries to add a toleration to the toleration list in AssemblySpec.
// Returns true if something was updated, false otherwise.
func AddOrUpdateTolerationInAssemblySpec(spec *v1.AssemblySpec, toleration *v1.Toleration) bool {
	assemblyTolerations := spec.Tolerations

	var newTolerations []v1.Toleration
	updated := false
	for i := range assemblyTolerations {
		if toleration.MatchToleration(&assemblyTolerations[i]) {
			if helper.Semantic.DeepEqual(toleration, assemblyTolerations[i]) {
				return false
			}
			newTolerations = append(newTolerations, *toleration)
			updated = true
			continue
		}

		newTolerations = append(newTolerations, assemblyTolerations[i])
	}

	if !updated {
		newTolerations = append(newTolerations, *toleration)
	}

	spec.Tolerations = newTolerations
	return true
}

// AddOrUpdateTolerationInAssembly tries to add a toleration to the assembly's toleration list.
// Returns true if something was updated, false otherwise.
func AddOrUpdateTolerationInAssembly(assembly *v1.Assembly, toleration *v1.Toleration) bool {
	return AddOrUpdateTolerationInAssemblySpec(&assembly.Spec, toleration)
}

func GetAvoidAssemblysFromNodeAnnotations(annotations map[string]string) (v1.AvoidAssemblys, error) {
	var avoidAssemblys v1.AvoidAssemblys
	// if len(annotations) > 0 && annotations[v1.PreferAvoidAssemblysAnnotationKey] != "" {
	// 	err := json.Unmarshal([]byte(annotations[v1.PreferAvoidAssemblysAnnotationKey]), &avoidAssemblys)
	// 	if err != nil {
	// 		return avoidAssemblys, err
	// 	}
	// }
	return avoidAssemblys, nil
}

// SysctlsFromAssemblyAnnotations parses the sysctl annotations into a slice of safe Sysctls
// and a slice of unsafe Sysctls. This is only a convenience wrapper around
// SysctlsFromAssemblyAnnotation.
func SysctlsFromAssemblyAnnotations(a map[string]string) ([]v1.Sysctl, []v1.Sysctl, error) {
	// safe, err := SysctlsFromAssemblyAnnotation(a[v1.SysctlsAssemblyAnnotationKey])
	// if err != nil {
	// 	return nil, nil, err
	// }
	// unsafe, err := SysctlsFromAssemblyAnnotation(a[v1.UnsafeSysctlsAssemblyAnnotationKey])
	// if err != nil {
	// 	return nil, nil, err
	// }
 sysctls := make([]v1.Sysctl, 0)
	return sysctls, sysctls, nil // safe, unsafe, nil
}

// SysctlsFromAssemblyAnnotation parses an annotation value into a slice of Sysctls.
func SysctlsFromAssemblyAnnotation(annotation string) ([]v1.Sysctl, error) {
	if len(annotation) == 0 {
		return nil, nil
	}

	kvs := strings.Split(annotation, ",")
	sysctls := make([]v1.Sysctl, len(kvs))
	for i, kv := range kvs {
		cs := strings.Split(kv, "=")
		if len(cs) != 2 || len(cs[0]) == 0 {
			return nil, fmt.Errorf("sysctl %q not of the format sysctl_name=value", kv)
		}
		sysctls[i].Name = cs[0]
		sysctls[i].Value = cs[1]
	}
	return sysctls, nil
}

// AssemblyAnnotationsFromSysctls creates an annotation value for a slice of Sysctls.
func AssemblyAnnotationsFromSysctls(sysctls []v1.Sysctl) string {
	if len(sysctls) == 0 {
		return ""
	}

	kvs := make([]string, len(sysctls))
	for i := range sysctls {
		kvs[i] = fmt.Sprintf("%s=%s", sysctls[i].Name, sysctls[i].Value)
	}
	return strings.Join(kvs, ",")
}
