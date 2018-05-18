/* Copyright (c) 2018 Rio Advancement Inc. */

// Package libvirttest provides a mock libvirt server for RPC testing.
package fakemanager

import (
	// "encoding/binary"
	// "net"
	// "sync/atomic"

	"fmt"
	// "os"
	// "path/filepath"
	// "time"

	// "github.com/golang/glog"
	// "github.com/jonboulle/clockwork"
	// libvirtxml "github.com/libvirt/libvirt-go-xml"
	// rioapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	// flexvolume "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/libvirttools/flexvolume"
	// "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	fakevirt "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
)

// MockLibvirt provides a mock libvirt server for testing.

type MockLibvirt struct {
	Conn       virt.VirtDomainConnection
	libvirtUri string
	Fail       bool
	serial     uint32
}

// New creates a new mock Libvirt server.
func NewFakeLibvirtManager(libvirtUri string) *MockLibvirt {
	conn := fakevirt.NewFakeDomainConnection(nil)

	m := &MockLibvirt{
		Conn:       conn,
		libvirtUri: libvirtUri,
	}

	return m
}

func (m *MockLibvirt) StartMachine(vmId string) error {
	return nil
}

func (v *MockLibvirt) Stop(in rioruntime.InstanceID) error {
	return nil
}

func (v *MockLibvirt) Start(in rioruntime.InstanceID) error {
	return nil
}

func (v *MockLibvirt) Reboot(in rioruntime.InstanceID) error {
	return nil
}

func (v *MockLibvirt) ForceStop(in rioruntime.InstanceID) error {
	return nil
}

func (v *MockLibvirt) CreateMachine(in *rioruntime.MachineConfig) (string, error) {
	return in.DomainUUID, nil
}

func (v *MockLibvirt) DeleteMachine(in *rioruntime.MachineConfig) error {
	return nil
}

func (v *MockLibvirt) ResizeMachine(config *rioruntime.MachineConfig) error {
	return nil
}

func (v *MockLibvirt) GetAssemblys(all bool) ([]*rioruntime.Assembly, error) {
	assemblys := make([]*rioruntime.Assembly, 0)
	return assemblys, nil
}

func (v *MockLibvirt) GetAssemblyStatus(uid, name, account string) (*rioruntime.AssemblyStatus, error) {
	assemblyStatus := &rioruntime.AssemblyStatus{}
	return assemblyStatus, nil
}

func (v *MockLibvirt) ForceDeleteMachine() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) CreateBackup() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) DeleteBackup() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) CreateSnapshot() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) DeleteSnapshot() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) RevertSnapshot() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) AttachNetwork() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) DettachNetwork() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) AttachDisk() error {
	return fmt.Errorf("not yet implemented")
}

func (v *MockLibvirt) DetachDisk() error {
	return fmt.Errorf("not yet implemented")
}
