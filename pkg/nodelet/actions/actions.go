/* Copyright (c) 2017 RioCorp Inc. */

package actions

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"time"
)

type RunActionsArgs struct {
	Params            map[string]string
	Provisioner       vol.ProvisionableStoragePlugin
	Storage           *sv1.Storage
	StoragePool       *sv1.StoragePool
	AranClient        clientset.Interface
	Phase             sv1.PhaseType
	Datacenter        *dv1.Datacenter
	NodeIPs           []string
	NodeIDs           []string
	CloneWaitDuration time.Duration
	Assembly          *corev1.Assembly
}

type runtimeParams struct {
	connector         vol.Connector
	aranClient        clientset.Interface
	phase             sv1.PhaseType
	pluginName        string
	assemblyPhase     corev1.AssemblyPhase
	condition         *sv1.Condition
	assemblyCondition *corev1.AssemblyCondition
	assembly          *corev1.Assembly
	nodes             []string
	retryCount        int
	retryInterval     time.Duration
	// VM/ Container storage paramers
	cloneWaitDuration time.Duration
	clonedPath        string
}

var defaultRetryCount int = 3
var defaultRetryInterval time.Duration = 15 * time.Second

//If there is a previous machine created and it has a status, we use that.
// eg: if it we have deployed, then make it created after a machine is created in ONE.
// ****************************************************************
//                     General Actions
// ****************************************************************

var MakeNewConnector = action.Action{
	Name: "make-new-connector",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		conn, err := args.Provisioner.NewConnector(&vol.Spec{Storage: args.Storage, StoragePool: args.StoragePool})
		if err != nil {
			return nil, err
		}
		run := runtimeParams{
			connector:         conn,
			aranClient:        args.AranClient,
			phase:             args.Phase,
			retryCount:        defaultRetryCount,
			retryInterval:     defaultRetryInterval,
			pluginName:        args.Provisioner.GetPluginName(),
			cloneWaitDuration: args.CloneWaitDuration,
			assembly:          args.Assembly,
		}
		glog.V(4).Infof("creating new connector for storage action (%s, %s)OK", args.StoragePool.Name, args.Storage.Type.String())
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

// ****************************************************************
//                     StoragePool Actions
// ****************************************************************

var UpdateStatusStoragePool = action.Action{
	Name: "update-status-scylla",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" update status for storage pool (%s, %s)", args.Storage.Name, args.Storage.Type.String())
		spool := args.StoragePool
		spool.Status.Phase = run.phase
		if err := run.updateStoragePoolStatus(spool, run.condition); err != nil {
			glog.V(4).Infof("failed to update status for storage pool (%s, %s)", args.Storage.Name, args.Storage.Type.String())
		} else {
			glog.V(4).Infof(" update status for storage pool (%s, %s)OK", args.Storage.Name, args.Storage.Type.String())
		}
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var DiskClusterCreate = action.Action{
	Name: "create-disk-cluster",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)", args.StoragePool.Name, args.Storage.Type)
		cond := &sv1.Condition{
			ConditionType: sv1.DiskClusterReady,
			Status:        sv1.ConditionFalse,
		}
		err := run.diskClusterCreate()
		if err != nil {
			// handle error based on condition
			cond.Message = "error creating vm storage storage pool"
			cond.Reason = err.Error()
		} else {
			cond.Status = sv1.ConditionTrue
			cond.Message = "disk cluster created successfully"
		}
		run.phase = sv1.StoragePoolInitialized
		run.condition = cond
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

// ****************************************************************
//                     HandShake Actions
// ****************************************************************

var GrantPoolAccessToNodes = action.Action{
	Name: "grant-access-to-nodes",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)", args.StoragePool.Name, args.Storage.Type)
		err := run.provideAccess(args.NodeIPs)
		if err != nil {
			return nil, err
		}
		run.condition = &sv1.Condition{
			ConditionType: sv1.StoragePoolAccessReady,
			Status:        sv1.ConditionTrue,
			Message:       "storage pool node access provided successfully",
		}
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var UpdateNodesConditionStatus = action.Action{
	Name: "grant-access-to-nodes",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)", args.StoragePool.Name, args.Storage.Type)
		cond := &corev1.NodeCondition{
			Type:    corev1.NodeStorageAccessReady, // ** RioOS ** have to add storage pool ID
			Status:  corev1.ConditionTrue,
			Message: "storage pool access granted",
		}
		var errList []error
		for _, id := range args.NodeIDs {
			err := run.updateNodeCondition(id, cond)
			if err != nil {
				errList = append(errList, err)
				glog.V(4).Infof("failed to update node (%s) status ", id)
			}
		}

		if len(errList) > 0 {
			run.condition = &sv1.Condition{
				ConditionType: sv1.StoragePoolAccessReady,
				Status:        sv1.ConditionTrue,
				Message:       "failed to update node status ",
				Reason:        fmt.Sprintf("Errors : %v", errList),
			}
		}
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var CloneSourceImage = action.Action{
	Name: "create-primary-volume",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)", args.StoragePool.Name, args.Storage.Type)
		cond := &corev1.AssemblyCondition{
			ConditionType: corev1.AssemblyStorageReady,
			Status:        corev1.ConditionFalse,
		}
		clonedPath, err := run.cloneVolume()
		if err != nil {
			// handle error based on condition
			cond.Message = "error creating vm storage storage pool"
			cond.Reason = err.Error()
		} else {
			cond.Status = corev1.ConditionTrue
			cond.Message = "primary storage created successfully"
		}
		run.clonedPath = clonedPath
		run.assemblyPhase = corev1.AssemblyInitialized
		run.assemblyCondition = cond
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var UpdateAssemblyVolume = action.Action{
	Name: "api-update-assembly",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)", args.StoragePool.Name, args.Storage.Type)
		err := run.updateAssemblyVolume()
		if err != nil {
			return nil, err
		}
		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var UpdateAssemblylStatus = action.Action{
	Name: "api-update-assembly-status",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" update assembly status (%s, storage:%v)", run.assembly.Name, args.Storage.Type)
		run.assembly.Status.Phase = run.assemblyPhase
		err := run.updateAssemblyStatus()
		if err != nil {
			return nil, err
		}
		glog.V(4).Infof(" update assembly status (%s, storage:%v)", run.assembly.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}
