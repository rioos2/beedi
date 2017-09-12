// Copyright (c) 2017 RioCorp Inc.

package app

import (
 "gitlab.com/rioos/beedi/pkg/gulpd/assemblyupdate"
//	"k8s.io/apimachinery/pkg/runtime/schema"
)

func updateUpState(ctx ControllerContext) (bool, error) {
	/*if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1", Resource: "assemblycreate"}] {
		return false, nil
	}*/
	go assemblyupdate.NewAssemblyUpdateController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyupdate-controller"),
	//).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
  ).Run()
	return true, nil
}
