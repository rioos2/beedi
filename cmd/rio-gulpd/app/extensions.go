// Copyright (c) 2017 RioCorp Inc.

package app

import (
	"gitlab.com/rioos/beedi/pkg/gulpd/assemblyup"
	"gitlab.com/rioos/beedi/pkg/gulpd/bootstrap"
	"net/http"
	// "fmt"
	//	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
)

type mux interface {
	Handle(string, http.Handler)
}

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

func assemblyBootstrap(m mux, id string, ctx ControllerContext) {
	m.Handle("/assembly/bootstrap", bootstrap.Handler(id,
		ctx.ClientBuilder.ClientOrDie("bootstrap")))
}
