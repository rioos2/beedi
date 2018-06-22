/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/rio.io/install/packages/ceph"
	"gitlab.com/rioos/beedi/rio.io/install/packages/common"
	"gitlab.com/rioos/beedi/rio.io/install/packages/lvm"
)

type runActionsArgs struct {
	ceph    *ceph.Cephinstall
	common  *common.UrknallTemplates
	lvm     *lvm.Lvminstall
	region  string
	outputs map[string]string
}

var InstallCephclientAction = action.Action{
	Name: "install-ceph-client",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)

		glog.V(4).Infof("Host  (%s) ", args.ceph.Host)
		args.ceph.CephClientInstall = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.CephClientInstall = true
		glog.V(4).Infof("Host [%s] setup with Ceph client ", args.ceph.Host)
		return &args, nil

	},
	Backward: func(ctx action.BWContext) {

	},
}

var InstallLvmAction = action.Action{
	Name: "install-lvm-node",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) ", args.lvm.Host)
		args.lvm.LvmInstall = true
		err := args.lvm.LvmRunner()
		if err != nil {
			return nil, err
		}
		args.lvm.LvmInstall = false
		glog.V(4).Infof("Host [%s] setup with LVM ", args.lvm.Host)
		return &args, nil

	},
	Backward: func(ctx action.BWContext) {

	},
}

var CommonSetupAction = action.Action{
	Name: "custom-host-setup",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) ", args.common.Host)
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		glog.V(4).Infof("Verified [%s] host ", args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var DeletePartitionsLvmAction = action.Action{
	Name: "remove-disk-partitions-lvm",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host (%s) remove disk partitions lvm", args.lvm.Host)
		args.lvm.DeletePartitions = true
		err := args.lvm.LvmRunner()
		if err != nil {
			return nil, err
		}
		args.lvm.DeletePartitions = false
		glog.V(4).Infof("Host [%s] disk's partitions remove for LVM ", args.lvm.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var FormatPartitionLvmAction = action.Action{
	Name: "format-partition",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) format partition", args.lvm.Host)
		args.lvm.FormatPartitions = true
		err := args.lvm.LvmRunner()
		if err != nil {
			return nil, err
		}
		args.lvm.FormatPartitions = false
		glog.V(4).Infof("formated the partitions for LVM on host [%s] ", args.lvm.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var RemoveLvmAction = action.Action{
	Name: "remove-disk-for-lvm",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) remove disk from lvm", args.lvm.Host)
		args.lvm.LvmRemove = true
		err := args.lvm.LvmRunner()
		if err != nil {
			return nil, err
		}
		args.lvm.LvmRemove = false
		glog.V(4).Infof("removed existing LVM on host [%s] ", args.lvm.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var ParseExistLvmAction = action.Action{
	Name: "parse-exist-lvm-infos",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) get lvm infos", args.lvm.Host)
		args.lvm.ParseExistLvm = true
		err := args.lvm.LvmRunner()
		if err != nil {
			return nil, err
		}
		args.lvm.ParseExistLvm = false
		glog.V(4).Infof("removed existing LVM on host [%s] ", args.lvm.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var GetNodeInfosAction = action.Action{
	Name: "get-node-infos",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  %s ", args.common.Host)
		args.common.GetNodeInfo = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.GetNodeInfo = false
		glog.V(4).Infof("Get node [%s] information", args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var ApplicationLifeCycleAction = action.Action{
	Name: "life-cycle-operations",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  %s ", args.common.Host)
		args.common.ApplicationLifeCycle = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.ApplicationLifeCycle = false
		glog.V(4).Infof("Life cycle option performed in node [%s]", args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var GenerateConfigFileAction = action.Action{
	Name: "generate-config-file",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  %s ", args.common.Host)
		args.common.CreateConfig = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.CreateConfig = false
		glog.V(4).Infof("Generated configuration file for node [%s]", args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var ZapDisksAction = action.Action{
	Name: "zap-host-disks",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) zap disks", args.ceph.Host)
		args.ceph.ZapDisks = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.ZapDisks = false
		glog.V(4).Infof("disks zaped for ceph on host [%s] ", args.ceph.ClientIP)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var RemoveCephAction = action.Action{
	Name: "remove-ceph",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) remove ceph", args.ceph.Host)
		args.ceph.RemoveCeph = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.RemoveCeph = false
		glog.V(4).Infof("ceph removed on host [%s] ", args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var AddOsdsAction = action.Action{
	Name: "add-osds-to-cluster",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) add osds to ceph cluster", args.ceph.Host)
		args.ceph.AddOsds = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.AddOsds = false
		args.ceph.OsdsCount = args.ceph.OsdsCount + len(args.ceph.Osds)
		glog.V(4).Infof("Host [%s]osds added to cluster [%s] ", args.ceph.ClientIP, args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var AddDiskPartOsds = action.Action{
	Name: "add-diskpart-osds-to-cluster",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) add disk part to cluster ", args.ceph.Host)
		args.ceph.AddPartitionOsds = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.AddPartitionOsds = false
		args.ceph.OsdsCount = args.ceph.OsdsCount + len(args.ceph.DiskParts)
		glog.V(4).Infof("Host [%s]osds added to cluster [%s] ", args.ceph.ClientIP, args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var CephClusterInstall = action.Action{
	Name: "ceph-cluster-setup",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) ceph cluster setup", args.ceph.Host)
		args.ceph.CephClusterInstall = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.CephClusterInstall = false
		glog.V(4).Infof("new ceph cluster created on host [%s] ", args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var AddOsdsPreAddedHost = action.Action{
	Name: "add-osds-of-existing-hosts",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host (%s) add osds", args.ceph.Host)
		args.ceph.AddOsds = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.AddOsds = false
		glog.V(4).Infof("new ceph cluster created on host [%s] ", args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var SshPasswdAccessToClient = action.Action{
	Name: "enable-passwordless-access-to-cluster",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) enable passwordless access", args.ceph.Host)
		args.ceph.EnableCephAccess = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.EnableCephAccess = false
		glog.V(4).Infof("enable passwordless access to cluster [%s] ", args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var RioOSDatastoreConnWithCeph = action.Action{
	Name: "rioos-ds-conn-using-ceph-auth-key",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) ds connection using ceph auth", args.ceph.Host)
		args.ceph.CephDatastore = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.CephDatastore = false
		glog.V(4).Infof("Establish storage connection to node[%s]", args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var AddReposAction = action.Action{
	Name: "add-repositories-to-host",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) add repos", args.common.Host)
		args.common.AddRepos = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.AddRepos = false
		glog.V(4).Infof("repos added on host [%s] ", args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var CustomPackagesInstallAction = action.Action{
	Name: "custom-packages-install",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host (%s) install packages", args.common.Host)
		args.common.CustomPackagesInstall = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.CustomPackagesInstall = false
		glog.V(4).Infof("install packages (%v) on host [%s] OK", args.common.Packages, args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var CustomPackagesUnInstallAction = action.Action{
	Name: "custom-packages-uninstall",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host (%s) uninstall packages ", args.common.Host)
		args.common.CustomPackagesUnInstall = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.CustomPackagesUnInstall = false
		glog.V(4).Infof("Uninstall packages (%v) on host [%s] OK", args.common.Packages, args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var ApplicationStatusAction = action.Action{
	Name: "application-status",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host (%s) application status", args.common.Host)
		args.common.ApplicationStatus = true
		err := args.common.GeneralSetup()
		if err != nil {
			return nil, err
		}
		args.common.ApplicationStatus = false
		glog.V(4).Infof("install packages (%v) on host [%s] OK", args.common.Packages, args.common.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}

var ZapDiskPartsAction = action.Action{
	Name: "zap-disk-partition-spaces",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(runActionsArgs)
		glog.V(4).Infof("Host  (%s) zap disk partition ", args.ceph.Host)
		args.ceph.ZapDiskPartitions = true
		err := args.ceph.CephInstall()
		if err != nil {
			return nil, err
		}
		args.ceph.ZapDiskPartitions = false
		glog.V(4).Infof("Host [%s]osds added to cluster [%s] ", args.ceph.ClientIP, args.ceph.Host)
		return &args, nil
	},
	Backward: func(ctx action.BWContext) {

	},
}
