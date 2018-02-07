// Copyright (c) 2018 Rio Advancement Inc.

package util

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// GetUsedPorts returns the used host ports of Assemblys: if 'port' was used, a 'port:true' pair
// will be in the result; but it does not resolve port conflict.
func GetUsedPorts(assemblyfactorys ...*v1.AssemblyFactory) map[int]bool {
	ports := make(map[int]bool)
	for _, _ = range assemblyfactorys {
		// for j := range assembly.Spec.Containers {
		// 	container := &assembly.Spec.Containers[j]
		// 	for k := range container.Ports {
		// 		assemblyPort := &container.Ports[k]
		// 		// "0" is explicitly ignored in AssemblyFitsHostPorts,
		// 		// which is the only function that uses this value.
		// 		if assemblyPort.HostPort != 0 {
		// 			ports[int(assemblyPort.HostPort)] = true
		// 		}
		// 	}
		// }
	}
	return ports
}
