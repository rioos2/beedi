/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/rio.io/install"
	// corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

const (
	LVM            = "lvm"
	CEPH           = "ceph"
	DefaultCluster = "default"
)

var mainHostProvisioner *hostManager

func init() {
	mainHostProvisioner = &hostManager{}
	install.Register(apihelpers.RioOSDefaultInstallManager, mainHostProvisioner)
}

type hostManager struct{}

func (m hostManager) DeployStorage(i *apihelpers.Installer) error {
	glog.V(4).Infof("Initiate storage setup")
	var strg apihelpers.Storage
	if len(i.Storages) == 1 {
		strg = i.Storages[0]
	} else {
		return fmt.Errorf("Storage Cluster setup doesn't support multiple storage types")
	}

	switch strg.Type {
	case LVM:
		if err := m.deployLvm([]byte("")); err != nil {
			return err
		}
	case sv1.RBD, sv1.CEPHOSD:
		if err := m.deployCephCluster(i); err != nil {
			return err
		}
	default:
		return fmt.Errorf("Unsupported storage type %s", strg.Type)
	}
	return nil
}

func (m hostManager) HandshakeStorage(i *apihelpers.Installer) error {
	glog.V(4).Infof("Initiate storage setup")
	var strg apihelpers.Storage
	if len(i.Storages) == 1 {
		strg = i.Storages[0]
	} else {
		return fmt.Errorf("Storage Cluster setup doesn't support multiple storage types")
	}

	switch strg.Type {
	case sv1.RBD, sv1.CEPHOSD:
		if err := m.handshakeClustertoNode(i); err != nil {
			return err
		}
	default:
		return fmt.Errorf("Unsupported storage type %s", strg.Type)
	}
	return nil
}

func (m hostManager) AddClusterDisks(i *apihelpers.Installer, aranClient clientset.Interface) error {
	var strg apihelpers.Storage
	if len(i.Storages) > 0 {
		strg = i.Storages[0]
	} else {
		return fmt.Errorf("Storage list empty")
	}
	switch strg.Type {
	case sv1.RBD, sv1.CEPHOSD:
		if err := m.addCephOSDtoCluster(i, aranClient); err != nil {
			return err
		}
	default:
		return fmt.Errorf("Unsupported storage type %s", strg.Type)
	}
	return nil
	glog.V(4).Infof("ClusterDisks storage setup OK")

	return nil
}

func (m hostManager) Install(*apihelpers.Installer) error {
	return fmt.Errorf("Not yet implemented ")
}

func (m hostManager) Info() (apihelpers.HostInfo, error) {
	return apihelpers.HostInfo{}, fmt.Errorf("Not yet implemented ")
}

func (m hostManager) Status(*apihelpers.Installer) ([]apihelpers.Status, error) {
	return nil, fmt.Errorf("Not yet implemented ")
}

func (m hostManager) UnInstall(*apihelpers.Installer) error {
	return fmt.Errorf("Not yet implemented ")
}

func (m hostManager) SetupConfig(*apihelpers.Installer) error {
	return fmt.Errorf("Not yet implemented ")
}

func (m hostManager) LifCycle(*apihelpers.Installer) error {
	return fmt.Errorf("Not yet implemented ")
}
