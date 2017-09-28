// Copyright (c) 2017 RioCorp Inc.

// Package app implements a server that runs a set of active
// components.  This includes namespace controllers and  nodes
//
package app

import (
	"fmt"

   "github.com/golang/glog"
   storagecontroller "gitlab.com/rioos/beedi/pkg/controller/volume/storage"

)

func startStorageController(ctx ControllerContext) (bool, error) {
  glog.V(4).Infof("Start storage controller :")
	params := storagecontroller.ControllerParameters{
		RioClient:                 ctx.ClientBuilder.ClientOrDie("storage-controller"),
		SyncPeriod:                ctx.Options.PVClaimBinderSyncPeriod.Duration,
		VolumePlugins:             ProbeControllerVolumePlugins(ctx.Cloud, ctx.Options.VolumeConfiguration),
		Cloud:                     ctx.Cloud,
		ClusterName:               ctx.Options.ClusterName,
		// AssemblyInformer:          ctx.InformerFactory.Core().V1().Assemblys(),
		// AssemblyFactoryInformer:   ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ClassInformer:             ctx.InformerFactory.Storage().V1().Storages(),
		EnableDynamicProvisioning: ctx.Options.VolumeConfiguration.EnableDynamicProvisioning,
	}
	volumeController, volumeControllerErr := storagecontroller.NewController(params)
	if volumeControllerErr != nil {
		return true, fmt.Errorf("failed to construct persistentvolume controller: %v", volumeControllerErr)
	}
	go volumeController.Run(ctx.Stop)
	return true, nil
}
