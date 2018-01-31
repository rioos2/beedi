/* Copyright (c) 2017 RioCorp Inc. */

package app

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/pkg/events"
	"gitlab.com/rioos/beedi/pkg/events/utils"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	"gitlab.com/rioos/beedi/pkg/gulpd/assemblyup"
	"gitlab.com/rioos/beedi/pkg/gulpd/bootstrap"
	"net/http"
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
		ctx.ClientBuilder.ClientOrDie("bootstrap"), ctx.Options.SecurityOptions))
}

func toMap(notifies map[string]rest.Notifier, rootdir string) events.EventsConfigMap {
	glog.Infof("nodifiers %#v", notifies)
	em := make(events.EventsConfigMap)
	for provider, d := range notifies {
		if d.Enabled {
			d.Config[constants.ENABLED] = constants.TRUE
		}
		em[utils.EventNotifier(provider)] = d.Config
	}
	em[utils.META] = map[string]string{constants.DIR: rootdir}
	return em
}

func startEventsHandler(rioconfig *rest.Config, rootdir string) error {
	if err := events.NewWrap(toMap(rioconfig.Notifiers, rootdir)); err != nil {
		glog.Warningf("event controller failed to start :%s", err)
		return err
	}
	return nil
}
