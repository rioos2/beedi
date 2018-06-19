/*  Copyright (c) 2018 Rio Advancement Inc. */

package node

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	pkgversion "gitlab.com/rioos/beedi/pkg/version"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/install"
	"time"
)

func (nc *NodeController) installNewNode(node *v1.Node) error {
	var err error
	startTime := time.Now()
	defer func() {
		if err != nil {
			node.Status.Phase = v1.NodeInstallFailed
			// node.Status.Reason = reason
			// node.Status.Message = err.Error()
			nc.updateNodeStatus(node, nil)
		}
		glog.V(4).Infof("Finished installation of node  %q (%v)", node.Id, time.Now().Sub(startTime))
	}()

	secretId := node.Labels[v1.RioOSNodeSecretID]
	username := node.Labels[v1.RioOSNodeSudoUser]
	version := node.Labels[v1.RioOSNodeVersion]
	release := node.Labels[v1.RioOSNodePackageRelease]
	secret, err := nc.aranClient.CoreV1().Secrets(node.Namespace).Get(secretId, metav1.GetOptions{})
	if err != nil {
		return err
	}

	mn, err := install.Get(apihelpers.RioOSDefaultIntallManager)
	if err != nil {
		return err
	}
	manager, ok := mn.(install.RioOSInstaller)
	if !ok {
		return fmt.Errorf("Unable to perform rbd actions as no Urknall provisioner for the storage (%s) was found.", apihelpers.RioOSDefaultIntallManager)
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

	if len(release) <= 0 {
		release = "testing"
	}

	if len(version) <= 0 {
		version = pkgversion.Get().Release()
	}

	packageName := "rioos_nodelet"
	ins := &apihelpers.Installer{
		HostAccessor: accessor,
		Repos: map[string]string{
			packageName: fmt.Sprintf("deb [arch=%s] https://get.rioos.xyz/repo/rioos/aventura/%s/%s  aventura %s",
				hinfo.Architecture, version, release, release),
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
		if status.PackageName == packageName &&
			(status.Status == apihelpers.ActiveRunning ||
				status.Status == apihelpers.ActiveDead) {
			installed = true
		}
	}

	if !installed {
		cond := &v1.NodeCondition{
			Type:   v1.NodeInstallComplete,
			Status: v1.ConditionTrue,
		}
		err = manager.Install(ins)
		if err != nil {
			cond.Status = v1.ConditionFalse
			return err
		}
		nc.updateNodeStatus(node, cond)
	}

	ins.LifeCycleAction = []string{"stop", "start"}
	err = manager.LifCycle(ins)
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
