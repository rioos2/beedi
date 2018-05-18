/*
Copyright 2017 The RioOS.Digital Authors.
*/

package machines

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	fakemanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/manager/fake"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

type FakeVirtManager struct {
	fakeClient clientset.Interface
	runtime    rioruntime.Machines
}

var _ rioruntime.RuntimeMachine = &FakeVirtManager{}
var _ rioruntime.VolumeInterface = &FakeVirtManager{}
var _ rioruntime.Machines = &FakeVirtManager{}

func NewFakeVirtManager(
	fakeClient clientset.Interface,
	libvirtUri string) (rioruntime.Provisioner, error) {
	return &FakeVirtManager{
		fakeClient: fakeClient,
		runtime:    fakemanager.NewFakeLibvirtManager(libvirtUri),
	}, nil
}

func (v *FakeVirtManager) CreateMachine(in *rioruntime.MachineConfig) (string, error) {
	return in.DomainUUID, nil
}

func (v *FakeVirtManager) DeleteMachine(in *rioruntime.MachineConfig) error {
	return nil
}

func (v *FakeVirtManager) Stop(in rioruntime.InstanceID) error {
	return nil
}

func (v *FakeVirtManager) Start(in rioruntime.InstanceID) error {
	return nil
}

func (v *FakeVirtManager) Reboot(in rioruntime.InstanceID) error {
	return nil
}

func (v *FakeVirtManager) GetAssemblys(all bool) ([]*rioruntime.Assembly, error) {
	assemblys := make([]*rioruntime.Assembly, 0)
	return assemblys, nil
}

func (v *FakeVirtManager) GetAssemblyStatus(uid, name, account string) (*rioruntime.AssemblyStatus, error) {
	assemblyStatus := &rioruntime.AssemblyStatus{}
	return assemblyStatus, nil
}

func (v *FakeVirtManager) ForceStop(in rioruntime.InstanceID) error {
	return nil
}

func (v *FakeVirtManager) CreateContextISO(config *rioruntime.MachineConfig) (*rioruntime.Volume, error) {
	volume := &rioruntime.Volume{
		VolumeType: "iso",
		VolumePath: "/tmp/nodelet/context.iso",
		SizeInMB:   int64(1),
	}
	return volume, nil
}

func (v *FakeVirtManager) RemoveContextISO(assemblyId string) error {
	return nil
}

func (v *FakeVirtManager) RemoveVolumes(volumes []v1.Volume) error {
	return nil
}

func (v *FakeVirtManager) CreatePrimaryVolume(config *rioruntime.MachineConfig) (*rioruntime.Volume, *sv1.StoragePool, error) {
	for _, v := range config.Volumes {
		if v.VolumeType == "disk" {
			return &v, nil, nil
		}
	}
	volume := &rioruntime.Volume{}
	spool := &sv1.StoragePool{}
	return volume, spool, nil
}

func (v *FakeVirtManager) ResizeMachine(config *rioruntime.MachineConfig) error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) ForceDeleteMachine() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) CreateBackup() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) DeleteBackup() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) CreateSnapshot() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) DeleteSnapshot() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) RevertSnapshot() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) AttachNetwork() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) DettachNetwork() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) AttachDisk() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) DetachDisk() error {
	return fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) PullImage(image rioruntime.ImageSpec, pullSecrets []v1.Secret) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}

// GetImageRef gets the reference (digest or ID) of the image which has already been in
// the local storage. It returns ("", nil) if the image isn't in the local storage.
func (v *FakeVirtManager) GetImageRef(image rioruntime.ImageSpec) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}

// Gets all images currently on the machine.
func (v *FakeVirtManager) ListImages() ([]rioruntime.Image, error) {
	return nil, fmt.Errorf("not yet implemented")
}

// Removes the specified image.
func (v *FakeVirtManager) RemoveImage(image rioruntime.ImageSpec) error {
	return fmt.Errorf("not yet implemented")
}

// Returns Image statistics.
func (v *FakeVirtManager) ImageStats() (*rioruntime.ImageStats, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) Type() string {
	return ""
}

func (v *FakeVirtManager) Version() (rioruntime.Version, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) APIVersion() (rioruntime.Version, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (v *FakeVirtManager) Status() (*rioruntime.RuntimeStatus, error) {
	return nil, fmt.Errorf("not yet implemented")
}
