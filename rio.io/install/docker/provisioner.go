package docker

import (
	"gitlab.com/rioos/beedi/rio.io/install"
)

var mainDockerProvisioner *dockerManager

func init() {
	mainDockerProvisioner = &dockerManager{}
	install.Register("docker", mainDockerProvisioner)
}

type dockerManager struct{}

func (d *dockerManager) HostInfos(data []byte) (*install.HostInfos, error) {
	return nil, nil
}
func (d *dockerManager) GeneralSetup(data []byte) error { return nil }
func (d *dockerManager) MasterCreate(data []byte) ([]byte, error) {
	var a []byte
	return a, nil
}
func (d *dockerManager) MasterInstall(data []byte, typ string) error { return nil }
func (d *dockerManager) MasterNodesConnects(data []byte) error       { return nil }
func (d *dockerManager) OneImagesSetup(data []byte) error            { return nil }
