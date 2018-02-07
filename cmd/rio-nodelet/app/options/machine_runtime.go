// Copyright (c) 2018 Rio Advancement Inc.

package options

import (
	//"runtime"
	//"time"

	"github.com/spf13/pflag"
	//metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type MachineRuntimeOptions struct {
	// Machine-specific options.

	// Enable machine mode.
	EnableMachine bool

	MachineRuntime string

	MachineContextDirectory string

	LibvirtEndpoint string
}

// NewMachineRuntimeOptions will create a new MachineRuntimeOptions with
// default values.
func NewMachineRuntimeOptions() *MachineRuntimeOptions {
	obj := &MachineRuntimeOptions{}
	defaultMachineRuntimeOptions(obj)
	return obj
}

func (s *MachineRuntimeOptions) AddFlags(fs *pflag.FlagSet) {
	// Machine-specific settings.
	fs.BoolVar(&s.EnableMachine, "enable-machine", s.EnableMachine, "If true the Nodelet will manage virtualmachines (default true).")
	fs.StringVar(&s.MachineRuntime, "machine-runtime", s.MachineRuntime, "The machine runtime to use. Possible values: 'virtlet'.")
	fs.StringVar(&s.LibvirtEndpoint, "libvirt-endpoint", s.LibvirtEndpoint, "The libvirt system endpoint default qemu:///system")
	fs.StringVar(&s.MachineContextDirectory, "machine-context-dir", s.MachineContextDirectory, "Machine runtime context directroy that contains GulpD binary and virtualmachine initialize scripts.")
}
