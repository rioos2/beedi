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

var _ install.RioOSInstaller = hostManager{}
var _ install.Storage = hostManager{}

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

// installerToCustomSetup converts Installer input values to UrknallTemplates object
// only sets input values form calling fuctions
func (m hostManager) installerToCustomSetup(ins *apihelpers.Installer) *common.UrknallTemplates {
	var packages []string
	var repos string
	for _, p := range ins.Packages {
		packages = append(packages, p.Name)
	}

	for _, r := range ins.Repos {
		if len(r) > 0 {
			repos += r + "; "
		}
	}

	c := &common.UrknallTemplates{
		Host:          ins.Host,
		Username:      ins.Username,
		Password:      ins.Password,
		PrivateKey:    ins.PrivateKey,
		Repos:         repos,
		ConfigPath:    ins.ConfigPath,
		ConfigContent: ins.ConfigContent,
		Packages:      apihelpers.SliceToMapFlag(packages),
		Actions:       apihelpers.SliceToMapFlag(ins.LifeCycleAction),
	}
	return c
}

// Install runs repos add and install packages actions pipeline
// it will run templates AddRepos and CustomPackagesInstall
func (m hostManager) Install(ins *apihelpers.Installer) error {
	actions := []*action.Action{
		&AddReposAction,
		&CustomPackagesInstallAction,
	}

	pipeline := action.NewPipeline(actions...)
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

// Status runs application status actions pipeline
// it will run templates ApplicationStatus
// it is used for get application live stats at target system
// form list of Status struct for each application from response value of Urknall Template
func (m hostManager) Status(ins *apihelpers.Installer) ([]apihelpers.Status, error) {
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
	packages := []string{}
	for _, p := range ins.Packages {
		packages = append(packages, p.Name)
	}

	statuses, err := install.ParseStatusTemplate(packages, c.OutputString())
	if err != nil {
		glog.Errorf("error on parse status application status host %s - %s", ins.Host, err)
		return statuses, err
	}
	return statuses, nil
}

// Info used to get Basic system information of target system like CPU, Memory, Disks
// form HostInfo from response value of Urknall Template
func (m hostManager) Info(ins *apihelpers.HostAccessor) (*apihelpers.HostInfo, error) {
	glog.V(4).Infof("Getting node information")
	actions := []*action.Action{
		&GetNodeInfosAction,
	}
	pipeline := action.NewPipeline(actions...)
	c := m.installerToCustomSetup(&apihelpers.Installer{HostAccessor: *ins})
	args := runActionsArgs{
		common: c,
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

// UnInstall used to run CustomPackagesUnInstall template
// it is used to remove list of applications from target system
func (m hostManager) UnInstall(ins *apihelpers.Installer) error {
	actions := []*action.Action{
		&CustomPackagesUnInstallAction,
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

// SetupConfig used to run CreateConfig template
// it is used to write a file to target system at specified path
func (m hostManager) SetupConfig(ins *apihelpers.Installer) error {
	glog.V(4).Infof("Generate configuration file")
	actions := []*action.Action{
		&GenerateConfigFileAction,
	}
	pipeline := action.NewPipeline(actions...)

	c := m.installerToCustomSetup(ins)
	args := runActionsArgs{
		common: c,
	}

	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}
	return nil
}

// LifeCycle is used to run ApplicationLifeCycle templates
// that is perform package lifecycle operations that stop and start
func (m hostManager) LifeCycle(ins *apihelpers.Installer) error {
	glog.V(4).Infof("Perform life cycle actions")
	actions := []*action.Action{
		&ApplicationLifeCycleAction,
	}
	pipeline := action.NewPipeline(actions...)
	c := m.installerToCustomSetup(ins)

	args := runActionsArgs{
		common: c,
	}

	err := pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}
	return nil
}
