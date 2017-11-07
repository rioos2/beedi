// Copyright (c) 2017 RioCorp Inc.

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
}

// NewMachineRuntimeOptions will create a new MachineRuntimeOptions with
// default values.
func NewMachineRuntimeOptions() *MachineRuntimeOptions {

	return &MachineRuntimeOptions{
		EnableMachine:           true,
        MachineRuntime:          "virtlet",
	}
}

func (s *MachineRuntimeOptions) AddFlags(fs *pflag.FlagSet) {
	// Machine-specific settings.
	fs.BoolVar(&s.EnableMachine, "enable-machine", s.EnableMachine, "If true the Nodelet will manage virtualmachines (default true).")
	fs.StringVar(&s.MachineRuntime, "machine-runtime", s.MachineRuntime, "The machine runtime to use. Possible values: 'virtlet'.")

}
