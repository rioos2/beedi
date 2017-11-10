// Copyright (c) 2017 RioCorp Inc.

package machines

import (	
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"golang.org/x/net/context"	
)

// Machines interface actually manage the Virtualmachines
// Virtualmachine manage tools implementing this interface
// Noe Rio-nodelet support libvirt only
type Machines interface {
	CreateMachine(in *runtimeapi.CreateContainerRequest) (*runtimeapi.CreateContainerResponse, error)
	StartMachine(in *runtimeapi.StartContainerRequest) (*runtimeapi.StartContainerResponse, error)
	StopMachine(in *runtimeapi.StopContainerRequest) (*runtimeapi.StopContainerResponse, error)
	DeleteMachine(in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error)
	ForceDeleteMachine() error
	ForceStopMachine() error
	CreateBackup() error
    DeleteBackup() error
    CreateSnapshot() error
    DeleteSnapshot() error
    RevertSnapshot() error
    AttachNetwork() error
    DettachNetwork() error
    AttachDisk() error
    DetachDisk() error    
}