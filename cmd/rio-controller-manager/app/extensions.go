// Copyright (c) 2017 RioCorp Inc.

package app

import (
 "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
 "gitlab.com/rioos/beedi/pkg/controller/assemblycreate"
 replicationcontroller "gitlab.com/rioos/beedi/pkg/controller/replication"
//	"k8s.io/apimachinery/pkg/runtime/schema"
)


func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
  /*if !ctx.AvailableResources[schema.GroupVersionResource{Group: "assemblyfactory", Version: "v1", Resource: "assemblyfactory"}] {
	 if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1", Resource: "assemblyfactory"}] {
	 	return false, nil
	 }*/

	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		assemblyfactory.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}


func startAssemblyCreateController(ctx ControllerContext) (bool, error) {
	/*if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1", Resource: "assemblycreate"}] {
		return false, nil
	}*/
	go assemblycreate.NewAssemblyCreateController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblycreate-controller"),
		assemblycreate.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}

func startReplicationController(ctx ControllerContext) (bool, error) {
	go replicationcontroller.NewReplicationManager(
		ctx.InformerFactory.Core().V1().Pods(),
		ctx.InformerFactory.Core().V1().ReplicationControllers(),
		ctx.ClientBuilder.ClientOrDie("replication-controller"),
		replicationcontroller.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRCSyncs), ctx.Stop)
	return true, nil
}
