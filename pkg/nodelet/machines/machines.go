// Copyright (c) 2017 RioCorp Inc.

package machines

import (	
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"golang.org/x/net/context"	
)


type Machines interface {
	CreateMachine(ctx context.Context, in *runtimeapi.CreateContainerRequest) (*runtimeapi.CreateContainerResponse, error)
	StartMachine(ctx context.Context, in *runtimeapi.StartContainerRequest) (*runtimeapi.StartContainerResponse, error)
	StopMachine(ctx context.Context, in *runtimeapi.StopContainerRequest) (*runtimeapi.StopContainerResponse, error)
	DeleteMachine(ctx context.Context, in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error)
	ForceDeleteMachine(ctx context.Context) error
	ForceStopMachine(ctx context.Context) error
	CreateBackup(ctx context.Context) error
    DeleteBackup(ctx context.Context) error
    CreateSnapshot(ctx context.Context) error
    DeleteSnapshot(ctx context.Context) error
    RevertSnapshot(ctx context.Context) error
    AttachNetwork(ctx context.Context) error
    DettachNetwork(ctx context.Context) error
    AttachDisk(ctx context.Context) error
    DetachDisk(ctx context.Context) error    
}