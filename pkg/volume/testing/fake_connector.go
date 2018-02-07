/* Copyright (c) 2018 Rio Advancement Inc. */

package testing

import (
	. "gitlab.com/rioos/beedi/pkg/volume"
)

const (
	fakeSourceDir = "/tmp/"
)

type FakeConnector struct {
	path string
}

func (c *FakeConnector) Connect() (bool, error) {
	return true, nil
}

// NewConnector creates a new volume.Mounter from an API specification.
// Ownership of the spec pointer in *not* transferred.
// - spec: The v1.Volume spec
// - pod: The enclosing pod
func (c *FakeConnector) Clone(source, dest, id string) (string, error) {
	return fakeSourceDir, nil
}

func (n *FakeConnector) Remove(source string) error {
	return nil
}

func (c *FakeConnector) IsExist(source string) error {
	return nil
}

func (c *FakeConnector) DiskCluster() error {
	return nil
}

func (c *FakeConnector) GrandAccess(hostIPs []string) error {
	return nil
}

func (c *FakeConnector) RemoveAccess(hostIPs []string) error {
	return nil
}

func (c *FakeConnector) NewImageStore(vol *Spec) (ImageStore, error) {
	return &MockVolume{}, nil
}

// checks storagepool health state
func (c *FakeConnector) HealthState() (bool, string) {
	return true, "Ready"
}

func (c *FakeConnector) DockerRootChange(migrate bool) error {
	return nil
}
