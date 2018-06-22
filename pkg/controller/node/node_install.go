/*  Copyright (c) 2018 Rio Advancement Inc. */

package node

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	pkgversion "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/install"
)

func (nc *NodeController) installComputeNinja(node *v1.Node) error {
	var err error
	glog.V(4).Infof("Starting installation of node (%v)", node.Name)
	startTime := time.Now()
	cond := &v1.NodeCondition{
		Type:   v1.NodeInstallInProgress,
		Status: v1.ConditionTrue,
	}
	nc.updateNodeStatus(node, cond)
	defer func() {
		glog.V(4).Infof("Finished installation of node  %q (%v)", node.Id, time.Now().Sub(startTime))
	}()

	secretId := node.Metadata[v1.RioOSNodeSecretID]
	version := node.Metadata[v1.RioOSNodeVersion]
	release := node.Metadata[v1.RioOSNodePackageRelease]

	secret, err := nc.aranClient.CoreV1().Secrets(node.Namespace).Get(secretId, metav1.GetOptions{})
	if err != nil {
		return err
	}

	username := secret.Data[v1.RioOSNodeSudoUser]

	mn, err := install.Get(apihelpers.RioOSNinjaInstaller)
	if err != nil {
		return err
	}

	manager, ok := mn.(install.RioOSInstaller)
	if !ok {
		msg := fmt.Sprintf("Unable to perform rioos-install as no Urknall provisioner for the installer (%s) was found.", apihelpers.RioOSNinjaInstaller)
		return fmt.Errorf(msg)
	}

	accessor := apihelpers.HostAccessor{
		Host:       node.NodeIP,
		Username:   username,
		PrivateKey: secret.PublicKey(),
		PublicKey:  secret.PrivateKey(),
		Password:   secret.Data[v1.RioOSNodePassword],
	}

	hinfo, err := manager.Info(&accessor)
	if err != nil {
		return err
	}
	node.Status.NodeInfo = v1.NodeSystemInfo{
		MachineID:       hinfo.MachineId,
		SystemUUID:      hinfo.SystemUUID,
		KernelVersion:   hinfo.KernelVersion,
		OSImage:         hinfo.OS_Image,
		OperatingSystem: hinfo.OS_Image,
		Architecture:    hinfo.Architecture,
		Bridges:         []v1.Bridge{{Name: "", NetworkTypes: []string{}}},
	}

	node.Status.Capacity[v1.ResourceMemory] = resource.MustParse(hinfo.Memory + "Mi")
	node.Status.Allocatable[v1.ResourceMemory] = resource.MustParse(hinfo.Memory + "Mi")
	node.Status.Capacity[v1.ResourceCPU] = resource.MustParse(strconv.Itoa(hinfo.Cpu))
	node.Status.Allocatable[v1.ResourceCPU] = resource.MustParse(strconv.Itoa(hinfo.Cpu))
	node.Status.Capacity[v1.ResourceStorage] = resource.MustParse("0Gi")
	node.Status.Allocatable[v1.ResourceStorage] = resource.MustParse("0Gi")
	nc.updateNodeStatus(node, cond)

	if len(version) <= 0 {
		version = pkgversion.Get().ReleaseVersion()
	}

	if len(release) <= 0 {
		if strings.Contains(version, "rc") {
			release = v1.RioOSDefaultTestingRelease
		} else {
			release = v1.RioOSDefaultStableRelease
		}
	}

	packageName := v1.RioOSNinjaNodeCompute
	ins := &apihelpers.Installer{
		HostAccessor: accessor,
		Repos: map[string]string{
			packageName: fmt.Sprintf(apihelpers.RioOSRegistryRepos, hinfo.Architecture, version, release, release),
		},
		Packages: []apihelpers.Package{
			{
				Name: packageName,
				Type: apihelpers.SystemD,
			},
		},
		Inputs: map[string]string{},
	}

	statuses, err := manager.Status(ins)
	if err != nil {
		return err
	}

	glog.Infof("Node %s packages [%v] status %v ", hinfo.HostName, ins.Packages, statuses)

	var installed bool
	for _, status := range statuses {
		if status.PackageName == packageName {
			installed = status.Installed
		}
	}

	if !installed {
		err = manager.Install(ins)
	}

	if err != nil {
		return err
	}
	// TODO: have to add settings map create for nodelet at apiserver
	/*
		smapID := node.Metadata[v1.RioOSNodeSettingMapId]
		smap, err := nc.aranClient.CoreV1().SettingMaps("rioos_system").Get(smapID, metav1.GetOptions{})
		if err != nil {
			return err
		}

		ins.ConfigContent = smap.Metadata["rioos_sh_settingmap_data"]
		ins.ConfigPath = smap.Metadata["rioos_sh_settingmap_data"]
		if len(ins.ConfigPath) <= 0 {
			ins.ConfigPath = filepath.Jonin(path.GetRioHome(), "config", "nodelet.config")
		}
		err = manager.SetupConfig(ins)
		if err != nil {
			return err
		}
	*/
	ins.LifeCycleAction = v1.RIOOS_NINJA_POST_RESTART_ACTIONS
	err = manager.LifeCycle(ins)
	if err != nil {
		return err
	}

	return err
}

func (nc *NodeController) updateNodeStatus(node *v1.Node, cond *v1.NodeCondition) error {
	if cond != nil {
		node.RemoveCondition(cond.Type)
		node.Status.Conditions = append(node.Status.Conditions, *cond)
	}
	_, err := nc.aranClient.Core().Nodes().UpdateStatus(node)
	return err
}

func (nc *NodeController) updateNode(node *v1.Node) error {
	_, err := nc.aranClient.Core().Nodes().Update(node)
	return err
}
