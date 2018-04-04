/* Copyright (c) 2018 Rio Advancement Inc. */

package communicator

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/handler"
)

var managers map[string]Runner

// Runner  interface.
type Runner interface {

	// Stringified version of runner
	String() string

	// Storage operations.
	Run(packages []string, w *handler.WrappedParms) (r Runner, err error)
}

type Run interface {
}

func Get(name string) (Run, error) {
	p, ok := managers[name]
	if !ok {
		return nil, fmt.Errorf("unknown runner : %q", name)
	}
	return p, nil
}

// Manager returns the current configured manager, as defined in the
// configuration file.
func Manager(managerName string) Runner {
	if _, ok := managers[managerName]; !ok {
		managerName = "nop"
	}
	return managers[managerName]
}

// Register registers a new Runner manager, that can be later configured
// and used.
func Register(name string, manager Runner) {
	if managers == nil {
		managers = make(map[string]Runner)
	}
	managers[name] = manager
}
