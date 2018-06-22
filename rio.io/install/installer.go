/* Copyright (c) 2018 Rio Advancement Inc. */

package install

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
)

var managers map[string]Provisioner

type Host interface {
}

type Storage interface {
	//Storage server setup to remote storage server
	DeployStorage(*apihelpers.Installer) error
	// Deploy specified storage cluster creation with assemption of storage package already installed
	// for example:- cluster CephOSD disks, LVM disk cluster
	AddClusterDisks(*apihelpers.Installer, clientset.Interface) error
	// Create storage connections between Server storage to client storage
	// distribute storage access credentials to client servers
	HandshakeStorage(*apihelpers.Installer) error
}

type RioOSInstaller interface {
	// Install packageses to remote/local host based on installer arguments
	// with host credentials username/password or id_rsa key
	Install(*apihelpers.Installer) error

	// Uninstll packages on remote/local host
	UnInstall(*apihelpers.Installer) error

	// Get remote/local host server basic information like Hostname, CPU, Memory, Disks and MachineId
	Info(*apihelpers.HostAccessor) (*apihelpers.HostInfo, error)

	// Write configuration file to remote/local host
	SetupConfig(*apihelpers.Installer) error

	// Get specified packages status which install or not and running or dead
	Status(*apihelpers.Installer) ([]apihelpers.Status, error)

	// Perform life cycle operations of packages (stop, start)
	LifeCycle(*apihelpers.Installer) error
}

// Get registred managers with name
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
	glog.Infof("Register new install manager (%s)", name)
	if managers == nil {
		managers = make(map[string]Provisioner)
	}
	managers[name] = manager
}

type Status string

func (s Status) String() string {
	return string(s)
}
