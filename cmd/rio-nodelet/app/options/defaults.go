/* Copyright (c) 2018 Rio Advancement Inc. */

package options

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"runtime"
	"time"
)

func defaultContainerRuntimeOptions(obj *ContainerRuntimeOptions) {
	dockerEndpoint := ""
	if runtime.GOOS != "windows" {
		dockerEndpoint = "unix:///var/run/docker.sock"
	}
	obj.EnableContainer = true
	obj.ContainerRuntime = "docker"
	obj.DockerEndpoint = dockerEndpoint
	obj.DockershimRootDirectory = "/var/lib/dockershim"
	obj.DockerExecHandlerName = "native"
	obj.ImagePullProgressDeadline = metav1.Duration{Duration: 1 * time.Minute}
	obj.RktAPIEndpoint = defaultRktAPIServiceEndpoint
	obj.ExperimentalDockershim = false
}

func defaultMachineRuntimeOptions(obj *MachineRuntimeOptions) {
	obj.EnableMachine = true
	obj.MachineRuntime = "virtlet"
	obj.MachineContextDirectory = "/var/lib/rioos/context"
	obj.LibvirtEndpoint = "qemu:///system"
}
