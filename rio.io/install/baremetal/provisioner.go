/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/rio.io/install"
	"gitlab.com/rioos/beedi/rio.io/install/packages/common"
)

const (
	LVM            = "lvm"
	CEPH           = "ceph"
	DefaultCluster = "default"
)

var mainHostProvisioner *hostManager

func init() {
	mainHostProvisioner = &hostManager{}
	install.Register(apihelpers.RioOSNinjaInstaller, mainHostProvisioner)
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

func (m hostManager) installerToCustomSetup(ins *apihelpers.Installer) *common.CustomSetup {
	var packages []string

	actions := []*action.Action{
		&ApplicationStatusAction,
	}

	for _, p := range ins.Packages {
		packages = append(packages, p.Name)
	}

	c := &common.CustomSetup{
		Host:       ins.Host,
		Username:   ins.Username,
		Password:   ins.Password,
		PrivateKey: ins.PrivateKey,
		Repos:      ins.Repos,
		Packages:   apihelpers.SliceToMapFlag(packages),
	}
	return c
}

func (m hostManager) Install(ins *apihelpers.Installer) error {
	actions := []*action.Action{
		&AddReposAction,
		&CustomPackagesInstallAction,
	}

	pipeline := action.NewPipeline(actions...)

	c.ClientHostName = ins.HostName
	args := runActionsArgs{
		common: m.installerToCustomSetup(ins),
	}

	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for application install host %s - %s", ins.Host, err)
		return err
	}

	return nil
}

func (m hostManager) Info(ins *apihelpers.HostAccessor) (*apihelpers.HostInfo, error) {
	glog.V(4).Infof("Getting node information")
	actions := []*action.Action{
		&GetNodeInfosAction,
	}
	pipeline := action.NewPipeline(actions...)
	c := &common.CustomSetup{
		Host:       ins.Host,
		Password:   ins.Password,
		Username:   ins.Username,
		PrivateKey: ins.PrivateKey,
	}
	args := runActionsArgs{
		common:  c,
		outputs: map[string]string{},
	}
	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return nil, err
	}
	hinfo, err := install.ParserHostInfoTemplate(c.OutputString())
	if err != nil {
		return nil, err
	}
	return hinfo, nil
}

func (m hostManager) Status(ins *apihelpers.Installer) ([]apihelpers.Status, error) {
	packages := []string{}
	actions := []*action.Action{
		&ApplicationStatusAction,
	}

	pipeline := action.NewPipeline(actions...)
	c := m.installerToCustomSetup(ins)
	args := runActionsArgs{
		common: c,
	}

	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for application status host %s - %s", ins.Host, err)
		return nil, err
	}

	for _, p := range ins.Packages {
		packages = append(packages, p.Name)
	}

	statuses, err := install.ParseStatusTemplate(packages, c.OutputString())
	if err != nil {
		glog.Errorf("error on parse status application status host %s - %s", ins.Host, err)
		return nil, err
	}
	return statuses, nil
}

func (m hostManager) UnInstall(ins *apihelpers.Installer) error {
	actions := []*action.Action{
		&ApplicationStatusAction,
	}
	pipeline := action.NewPipeline(actions...)
	args := runActionsArgs{
		common: m.installerToCustomSetup(ins),
	}
	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for application status host %s - %s", ins.Host, err)
		return err
	}

	return nil
}

func (m hostManager) SetupConfig(ins *apihelpers.Installer) error {
	glog.V(4).Infof("Generate configuration file")
	actions := []*action.Action{
		&GenerateConfigFileAction,
	}
	pipeline := action.NewPipeline(actions...)

	c := &common.CustomSetup{
		Host:          ins.Host,
		Password:      ins.Password,
		Username:      ins.Username,
		PrivateKey:    ins.PrivateKey,
		ConfigPath:    ins.ConfigPath,
		ConfigContent: ins.ConfigContent,
	}

	args := runActionsArgs{
		common:  c,
		outputs: map[string]string{},
	}

	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}
	return nil
}

func (m hostManager) LifeCycle(ins *apihelpers.Installer) error {
	glog.V(4).Infof("Perform life cycle actions")
	actions := []*action.Action{
		&ApplicationLifeCycleAction,
	}
	pipeline := action.NewPipeline(actions...)

	rep := &common.CustomSetup{
		Host:       ins.Host,
		Password:   ins.Password,
		Username:   ins.Username,
		PrivateKey: ins.PrivateKey,
		Packages:   ins.Packages,
		Actions:    ins.Actions,
	}

	args := runActionsArgs{
		common:  rep,
		outputs: map[string]string{},
	}

	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", rep.Host, err)
		return err
	}
	return nil
}
