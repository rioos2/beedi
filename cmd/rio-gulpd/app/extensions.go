/* Copyright (c) 2018 Rio Advancement Inc. */

package app

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/gulpd/assemblyup"
	"gitlab.com/rioos/beedi/pkg/gulpd/bootstrap"
	"net/http"
)

type mux interface {
	Handle(string, http.Handler)
}

func assemblyUP(ctx ControllerContext) (bool, error) {
	glog.V(4).Infof("Start assembly up controller")
	go assemblyup.NewAssemblyUpController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.Client,
		ctx.Config.UserAccountEmail,
		ctx.Config.AssemblyId,
	).Run()
	return true, nil
}

func assemblyBootstrap(m mux, id string, ctx ControllerContext) {
	m.Handle("/assembly/bootstrap", bootstrap.Handler(id,
		ctx.Client, ctx.Options.SecurityOptions))
}
