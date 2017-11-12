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
		ctx.Options.ClusterName,
	)
	if err != nil {
		glog.Errorf("Failed to start service controller: %v", err)
		return false, nil
	}
	go serviceController.Run(ctx.Stop, int(ctx.Options.ConcurrentServiceSyncs))
	return true, nil
}
