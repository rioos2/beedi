/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
)

const (
	LVM_NODE          = "lvm_node"
	LVM_NODE_PACKAGES = "clvm lvm2 kvm"
)

func (m hostManager) predeployLvmStorage(data []byte) error {
	l, isExist, err := digLvmFormat(data)
	if err != nil {
		return err
	}

	actions := make([]*action.Action, 0, 4)

	if isExist {
		actions = append(actions, &ParseExistLvmAction, &RemoveLvmAction)
	}
	actions = append(actions, &DeletePartitionsLvmAction) //, &FormatPartitionLvmAction
	pipeline := action.NewPipeline(actions...)

	args := runActionsArgs{
		lvm: l,
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", l.Host, err)
		return err
	}
	return nil

}

func (m hostManager) deployLvm(data []byte) error {

	actions := []*action.Action{
		&InstallLvmAction,
	}
	pipeline := action.NewPipeline(actions...)

	c, err := digLvm(data)
	if err != nil {
		return err
	}

	args := runActionsArgs{
		lvm: c,
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}
	return nil

}
