// Copyright (c) 2017 RioCorp Inc.

package app

import (
 "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
 "gitlab.com/rioos/beedi/pkg/controller/assemblycreate"
	"k8s.io/apimachinery/pkg/runtime/schema"
)


func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
 // if !ctx.AvailableResources[schema.GroupVersionResource{Group: "assemblyfactory", Version: "v1", Resource: "assemblyfactory"}] {
	// if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1", Resource: "assemblyfactory/v1"}] {
	// 	return false, nil
	// }

	go assemblyfactory.NewAssemblyFactoryController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		assemblyfactory.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}


func startAssemblyCreateController(ctx ControllerContext) (bool, error) {
	if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1", Resource: "assemblycreate/v1"}] {
		return false, nil
	}
	go assemblycreate.NewAssemblyCreateController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblycreate-controller"),
		assemblycreate.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}
