/* Copyright (c) 2018 Rio Advancement Inc. */

package actions

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"time"
)

type RunActionsArgs struct {
	Params            map[string]string
	Provisioner       vol.ProvisionableStoragePlugin
	Storage           *sv1.Storage
	StoragePool       *sv1.StoragePool
	AranClient        clientset.Interface
	Recorder          record.EventRecorder
	Phase             sv1.PhaseType
	Datacenter        *dv1.Datacenter
	NodeIPs           []string
	NodeIDs           []string
	CloneWaitDuration time.Duration
	CloneImage        string
	VMsize            string
	RemoveImage       string
	AssemblyId        string
	AccountId         string
	AssemblyName      string
	Volumes           *rioruntime.Volumes
}

type runtimeParams struct {
	connector     vol.Connector
	aranClient    clientset.Interface
	phase         sv1.PhaseType
	pluginName    string
	condition     *sv1.Condition
	cloneImage    string
	imageSize     string
	removeImage   string
	assemblyId    string
	accountId     string
	assemblyName  string
	volumes       *rioruntime.Volumes
	nodes         []string
	retryCount    int
	retryInterval time.Duration
	eventRecorder record.EventRecorder
	// VM/ Container storage paramers
	cloneWaitDuration time.Duration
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
			cloneImage:        args.CloneImage,
			imageSize:         args.VMsize,
			removeImage:       args.RemoveImage,
			assemblyId:        args.AssemblyId,
			accountId:         args.AccountId,
			volumes:           args.Volumes,
			eventRecorder:     args.Recorder,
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
			Type:   sv1.DiskClusterReady,
			Status: sv1.ConditionFalse,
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
			Type:    sv1.StoragePoolAccessReady,
			Status:  sv1.ConditionTrue,
			Message: "storage pool node access provided successfully",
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
				Type:    sv1.StoragePoolAccessReady,
				Status:  sv1.ConditionTrue,
				Message: "failed to update node status ",
				Reason:  fmt.Sprintf("Errors : %v", errList),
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
		clonedPath, err := run.cloneVolume()
		if err != nil {
			return run, err
		}

		volume := rioruntime.Volume{
			VolumePath:  clonedPath,
			VolumeId:    len(*run.volumes) + 1,
			VolumeType:  corev1.Device(clonedPath),
			StorageType: run.pluginName,
		}

		*run.volumes = append(*run.volumes, volume)

		glog.V(4).Infof(" create disk cluster for storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var ImageSizeValidation = action.Action{
	Name: "resize-image-validation",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof("Validating image (%s) in storage (%s) (%s)", run.cloneImage, args.StoragePool.Name, args.Storage.Type)
		resized, err := run.validateImageSize()
		if err != nil {
			glog.Warningf("Failed to find the image size (%s) in storage (%s) (%s). err: %v", run.cloneImage, args.StoragePool.Name, args.Storage.Type)
			return run, err
		}
		glog.V(4).Infof("Validated image (%s) size (%s) in storage (%s) (%s) OK", run.cloneImage, resized, args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var ResizeImageVolume = action.Action{
	Name: "resize-image-volume",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		var srcImage string
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof("Resizing image (%s)  in storage (%s) (%s)", run.cloneImage, args.StoragePool.Name, args.Storage.Type)
		for _, val := range *run.volumes {
			srcImage = val.VolumePath
		}
		resized, err := run.resizeVolume(srcImage)
		if err != nil {
			glog.Errorf("Unable to resize the image size (%s) in storage (%s) (%s). err: %v", run.cloneImage, args.StoragePool.Name, args.Storage.Type, err)
			return run, err
		}
		glog.V(4).Infof("Image (%s) resized to (%s) in storage (%s) (%s) successfully", run.cloneImage, resized, args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}

var RemoveStorageVolume = action.Action{
	Name: "remove-storage-volume",
	Forward: func(ctx action.FWContext) (action.Result, error) {
		args := ctx.Params[0].(RunActionsArgs)
		run := ctx.Previous.(runtimeParams)
		glog.V(4).Infof(" remove image from storage pool (%s, storage:%v)", args.StoragePool.Name, args.Storage.Type)
		err := run.removeVolume()
		if err != nil {
			return run, err
		}

		glog.V(4).Infof("  remove image from storage pool (%s, storage:%v)OK", args.StoragePool.Name, args.Storage.Type)
		return run, nil
	},
	Backward: func(ctx action.BWContext) {
	},
}
