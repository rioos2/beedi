// Copyright (c) 2017 RioCorp Inc.

package app

import (
 "gitlab.com/rioos/beedi/pkg/gulpd/assemblyup"
// "fmt"
//	"k8s.io/apimachinery/pkg/runtime/schema"
)

func assemblyUP(ctx ControllerContext) (bool, error) {
	/*if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1", Resource: "assemblycreate"}] {
		return false, nil
	}*/
	go assemblyup.NewAssemblyUpController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyup-controller"),
	//).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
  ).Run(ctx.Config.AssemblyId)
	return true, nil
}
