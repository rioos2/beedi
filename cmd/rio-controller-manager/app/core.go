// Copyright (c) 2017 RioCorp Inc.

// Package app implements a server that runs a set of active
// components.  This includes namespace controllers and  nodes
//
package app

import (
	"fmt"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/controller/assembly"
	servicecontroller "gitlab.com/rioos/beedi/pkg/controller/service"
	storagecontroller "gitlab.com/rioos/beedi/pkg/controller/volume/storage"
)

func startServiceController(ctx ControllerContext) (bool, error) {
	glog.V(4).Infof("Start service controller :")
	serviceController, err := servicecontroller.New(
		ctx.Options.LoadBalanceProvider,
		ctx.Options.DnsProvider,
		// DnsEndpoint load from config
		ctx.Options.DnsEndpoint,
		ctx.ClientBuilder.ClientOrDie("service-controller"),
		ctx.InformerFactory.Core().V1().Services(),
		ctx.InformerFactory.Core().V1().Nodes(),
		ctx.Options.ClusterName,
	)
	if err != nil {
		glog.Errorf("Failed to start service controller: %v", err)
		return false, nil
	}
	go serviceController.Run(ctx.Stop, int(ctx.Options.ConcurrentServiceSyncs))
	return true, nil
}

func startStorageController(ctx ControllerContext) (bool, error) {
	glog.V(4).Infof("Start storage controller :")
	params := storagecontroller.ControllerParameters{
		RioClient:                 ctx.ClientBuilder.ClientOrDie("storage-controller"),
		SyncPeriod:                ctx.Options.PVClaimBinderSyncPeriod.Duration,
		VolumePlugins:             ProbeControllerVolumePlugins(ctx.Cloud, ctx.Options.VolumeConfiguration),
		Cloud:                     ctx.Cloud,
		ClusterName:               ctx.Options.ClusterName,
		ClassInformer:             ctx.InformerFactory.Storage().V1().StoragePools(),
		EnableDynamicProvisioning: ctx.Options.VolumeConfiguration.EnableDynamicProvisioning,
	}
	volumeController, volumeControllerErr := storagecontroller.NewController(params)
	if volumeControllerErr != nil {
		return true, fmt.Errorf("failed to construct persistentvolume controller: %v", volumeControllerErr)
	}
	go volumeController.Run(ctx.Stop)
	return true, nil
}

func startAssemblyController(ctx ControllerContext) (bool, error) {
	acc, err := assembly.NewAssemblyController(
		ctx.InformerFactory.Core().V1().Assemblys(),
		ProbeControllerVolumePlugins(ctx.Cloud, ctx.Options.VolumeConfiguration),
		ctx.ClientBuilder.ClientOrDie("assembly-controller"),
		assembly.BurstReplicas,
	)
	if err != nil {
		return true, fmt.Errorf("failed to construct assembly controller: %v", err)
	}
	go acc.Run(1, ctx.Stop)
	// ).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
