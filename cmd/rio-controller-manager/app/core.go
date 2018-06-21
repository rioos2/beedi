/* Copyright (c) 2018 Rio Advancement Inc. */

// Package app implements a server that runs a set of active
// components.  This includes namespace controllers and  nodes
//

package app

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	blockchainconfig "gitlab.com/rioos/beedi/pkg/blockchain/network/config"
	"gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger"
	assemblyfactory "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
	nodecontroller "gitlab.com/rioos/beedi/pkg/controller/node"
	plancontroller "gitlab.com/rioos/beedi/pkg/controller/planfactory"
	servicecontroller "gitlab.com/rioos/beedi/pkg/controller/service"
	stacksfactory "gitlab.com/rioos/beedi/pkg/controller/stacksfactory"
	"gitlab.com/rioos/beedi/pkg/util/path"
	_ "gitlab.com/rioos/beedi/rio.io/install/baremetal"

	"net"
)

func startServiceController(ctx ControllerContext) (bool, error) {
	glog.V(4).Infof("Start service controller :")
	serviceController, err := servicecontroller.New(
		ctx.Options.LoadBalanceProvider,
		ctx.Options.DnsProvider,
		ctx.Options.DnsEndpoint,
		ctx.Options.DnsApiKey,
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
		false, // utilfeature.DefaultFeatureGate.Enabled(features.TaintBasedEvictions),
	)
	if err != nil {
		return true, err
	}
	go nodeController.Run(ctx.Stop)
	return true, nil
}

func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.InformerFactory.Core().V1().Services(),
		ctx.Client,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}

func startStacksFactoryController(ctx ControllerContext) (bool, error) {
	managers := map[string]blockchainconfig.GenManager{
		v1.RioOSFabric: hyperledger.NewHyperledgerGenerator(
			ctx.InformerFactory.Core().V1().StacksFactorys(),
			ctx.InformerFactory.Core().V1().AssemblyFactorys(),
			ctx.InformerFactory.Core().V1().Assemblys(),
			ctx.InformerFactory.Core().V1().Services(),
			ctx.Client,
			path.PathWithPrefix(v1.RioOSBlockChainNetworkDir, v1.RioOSFabric),
		),
	}
	go stacksfactory.NewStacksFactoryController(
		ctx.InformerFactory.Core().V1().StacksFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.InformerFactory.Core().V1().Services(),
		ctx.Client,
		blockchainconfig.NewConfigurationGenerator(
			ctx.Client,
			managers,
			path.PathWithPrefix(v1.RioOSBlockChainNetworkDir),
		),
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}

func startPlanFactoryController(ctx ControllerContext) (bool, error) {
	planController, err := plancontroller.NewPlanController(
		ctx.InformerFactory.Core().V1().Plans(),
		ctx.Client,
	)
	if err != nil {
		glog.Errorf("Failed to start planfactory controller: %v", err)
		return false, err
	}
	go planController.Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
