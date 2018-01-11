// Copyright (c) 2017 RioCorp Inc.

package runtime

import (
	// rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	// "golang.org/x/net/context"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
)

// Machines interface actually manage the Virtualmachines
// Virtualmachine manage tools implementing this interface
// Noe Rio-nodelet support libvirt only
type Machines interface {
	LifeCycle
	Provisioner
	CreateMachine(in *MachineConfig) (string, error)
	DeleteMachine(in *MachineConfig) error
	ForceDeleteMachine() error
	CreateBackup() error
	DeleteBackup() error
	CreateSnapshot() error
	DeleteSnapshot() error
	RevertSnapshot() error
	AttachNetwork() error
	DettachNetwork() error
	AttachDisk() error
	DetachDisk() error
	ResizeMachine(config *MachineConfig) error
}

type VolumeInterface interface {
	CreatePrimaryVolume(in *MachineConfig) (Volume, *sv1.StoragePool, error)
	CreateContextISO(in *MachineConfig) (Volume, error)
}
