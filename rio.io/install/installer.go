/* Copyright (c) 2018 Rio Advancement Inc. */

package install

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
)

var managers map[string]Provisioner

type Host interface {
}

type Storage interface {
	DeployStorage(*apihelpers.Installer) error
	AddClusterDisks(*apihelpers.Installer, clientset.Interface) error
	HandshakeStorage(*apihelpers.Installer) error
}

type RioOSInstaller interface {
	Install(*apihelpers.Installer) error
	UnInstall(*apihelpers.Installer) error
	Info(*apihelpers.HostAccessor) (apihelpers.HostInfo, error)
	SetupConfig(*apihelpers.Installer) error
	Status(*apihelpers.Installer) ([]apihelpers.Status, error)
	LifCycle(*apihelpers.Installer) error
}

func Get(name string) (Host, error) {
	p, ok := managers[name]
	if !ok {
		return nil, fmt.Errorf("unknown Host server: %q", name)
	}
	return p, nil
}

type Provisioner interface {
}

// Manager returns the current configured manager, as defined in the
// configuration file.
func Manager(managerName string) Provisioner {
	if _, ok := managers[managerName]; !ok {
		managerName = "nop"
	}
	return managers[managerName]
}

// Register registers a new repository manager, that can be later configured
// and used.
func Register(name string, manager Provisioner) {
	if managers == nil {
		managers = make(map[string]Provisioner)
	}
	managers[name] = manager
}

type Status string

func (s Status) String() string {
	return string(s)
}
