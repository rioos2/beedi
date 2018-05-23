/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package nodelet

import (
	// "fmt"
	"os"

	"gitlab.com/rioos/beedi/pkg/capabilities"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "gitlab.com/rioos/beedi/pkg/securitycontext"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// Determined whether the specified pod is allowed to use host networking
func allowHostNetwork(pod *v1.Pod) (bool, error) {
	podSource, err := riotypes.GetPodSource(pod)
	if err != nil {
		return false, err
	}
	for _, source := range capabilities.Get().PrivilegedSources.HostNetworkSources {
		if source == podSource {
			return true, nil
		}
	}
	return false, nil
}

// Determined whether the specified pod is allowed to use host networking
func allowHostPID(pod *v1.Pod) (bool, error) {
	podSource, err := riotypes.GetPodSource(pod)
	if err != nil {
		return false, err
	}
	for _, source := range capabilities.Get().PrivilegedSources.HostPIDSources {
		if source == podSource {
			return true, nil
		}
	}
	return false, nil
}

// Determined whether the specified pod is allowed to use host ipc
func allowHostIPC(pod *v1.Pod) (bool, error) {
	podSource, err := riotypes.GetPodSource(pod)
	if err != nil {
		return false, err
	}
	for _, source := range capabilities.Get().PrivilegedSources.HostIPCSources {
		if source == podSource {
			return true, nil
		}
	}
	return false, nil
}

// dirExists returns true if the path exists and represents a directory.
func dirExists(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return s.IsDir()
}

// empty is a placeholder type used to implement a set
type empty struct{}
