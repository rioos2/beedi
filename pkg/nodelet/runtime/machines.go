// Copyright (c) 2018 Rio Advancement Inc.

package runtime

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
)

// Machines interface actually manage the Virtualmachines
// Virtualmachine manage tools implementing this interface
// Noe Rio-nodelet support libvirt only
type Machines interface {
	LifeCycle
	Provisioner
	GetAssemblys(all bool) ([]*Assembly, error)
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
	CreatePrimaryVolume(in *MachineConfig) (*Volume, *sv1.StoragePool, error)
	CreateContextISO(in *MachineConfig) (*Volume, error)
	RemoveVolumes(volumes []v1.Volume) error
	RemoveContextISO(assemblyId string) error
}
