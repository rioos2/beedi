// Copyright (c) 2018 Rio Advancement Inc.

// Package app implements a server that runs a set of active
// components.  This includes namespace controllers and  nodes
//
package app

import (
	"github.com/golang/glog"
	assemblyfactory "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
	nodecontroller "gitlab.com/rioos/beedi/pkg/controller/node"
	plancontroller "gitlab.com/rioos/beedi/pkg/controller/planfactory"
	servicecontroller "gitlab.com/rioos/beedi/pkg/controller/service"
	"net"
	// utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	// "gitlab.com/rioos/beedi/pkg/features"
)

func startServiceController(ctx ControllerContext) (bool, error) {
	glog.V(4).Infof("Start service controller :")
	serviceController, err := servicecontroller.New(
		ctx.Options.LoadBalanceProvider,
		ctx.Options.DnsProvider,
		ctx.Options.DnsEndpoint,
		ctx.Options.DnsApiKey,
		//ctx.ClientBuilder.ClientOrDie("service-controller"),
		ctx.Client,
		ctx.InformerFactory.Core().V1().Services(),
		ctx.Options.ClusterName,
	)
	if err != nil {
		glog.Errorf("Failed to start service controller: %v", err)
		return false, nil
	}
	go serviceController.Run(ctx.Stop, 1)
	return true, nil
}

func startNodeController(ctx ControllerContext) (bool, error) {
	_, clusterCIDR, err := net.ParseCIDR(ctx.Options.ClusterCIDR)
	if err != nil {
		glog.Warningf("Unsuccessful parsing of cluster CIDR %v: %v", ctx.Options.ClusterCIDR, err)
	}
	_, serviceCIDR, err := net.ParseCIDR(ctx.Options.ServiceCIDR)
	if err != nil {
		glog.Warningf("Unsuccessful parsing of service CIDR %v: %v", ctx.Options.ServiceCIDR, err)
	}
	nodeController, err := nodecontroller.NewNodeController(
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.InformerFactory.Core().V1().Nodes(),
		// ctx.InformerFactory.Extensions().V1beta1().DaemonSets(),
		// ctx.Cloud,
		//ctx.ClientBuilder.ClientOrDie("node-controller"),
		ctx.Client,
		ctx.Options.AssemblyEvictionTimeout.Duration,
		ctx.Options.NodeEvictionRate,
		ctx.Options.SecondaryNodeEvictionRate,
		ctx.Options.LargeClusterSizeThreshold,
		ctx.Options.UnhealthyZoneThreshold,
		ctx.Options.NodeMonitorGracePeriod.Duration,
		ctx.Options.NodeStartupGracePeriod.Duration,
		ctx.Options.NodeMonitorPeriod.Duration,
		clusterCIDR,
		serviceCIDR,
		int(ctx.Options.NodeCIDRMaskSize),
		ctx.Options.AllocateNodeCIDRs,
		nodecontroller.CIDRAllocatorType(ctx.Options.CIDRAllocatorType),
		ctx.Options.EnableTaintManager,
		true, // utilfeature.DefaultFeatureGate.Enabled(features.TaintBasedEvictions),
	)
	if err != nil {
		return true, err
	}
	go nodeController.Run(ctx.Stop)
	return true, nil
}

func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
	// if !ctx.AvailableResources[schema.GroupVersionResource{Group: "core", Version: "v1", Resource: "assemblyfactory"}] {
	// 	return false, nil
	// }
	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.InformerFactory.Core().V1().Services(),
		//ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		ctx.Client,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}

// func starPlanFactoryController(ctx ControllerContext) (bool, error) {
// 	go plancontroller.NewPlanController(
// 		ctx.InformerFactory.Core().V1().Plans(),
// 		ctx.InformerFactory.Core().V1().Storages(),
// 		ctx.InformerFactory.Core().V1().StoragePools(),
// 		ctx.ClientBuilder.ClientOrDie("planfactory-controller"),
// 	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
// 		return true, nil
// }

func starPlanFactoryController(ctx ControllerContext) (bool, error) {
	go plancontroller.NewPlanController(
		ctx.InformerFactory.Core().V1().Plans(),
		//ctx.ClientBuilder.ClientOrDie("planfactory-controller"),
		ctx.Client,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
