// Copyright (c) 2017 RioCorp Inc.

package machines

import (
	nodeinterface "gitlab.com/rioos/beedi/pkg/nodelet/interface"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"golang.org/x/net/context"
)

// Machines interface actually manage the Virtualmachines
// Virtualmachine manage tools implementing this interface
// Noe Rio-nodelet support libvirt only
type Machines interface {
	nodeinterface.Runtime
	CreateMachine(in *nodeinterface.MachineConfig) (string, error)
	DeleteMachine(vmid *nodeinterface.MachineConfig) error
	StartMachine(vmid string) error
	StopMachine(vmid string)  error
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
