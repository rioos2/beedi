/* Copyright (c) 2017 RioCorp Inc. */

package app

import (
	"gitlab.com/rioos/beedi/pkg/gulpd/assemblyup"
	"gitlab.com/rioos/beedi/pkg/gulpd/bootstrap"
	"gitlab.com/rioos/beedi/pkg/events"
	"net/http"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/rest"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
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

func toMap(notifies map[string]rest.Notifier) events.EventsConfigMap {
	em := make(events.EventsConfigMap)
	if d, ok := notifies["slack-notifier"]; ok {
			em[constants.SLACK] = d.Config
	}

	return em
}

func startEventsHandler(rioconfig *rest.Config) error {

	// if boot.securityOptions.SlackChannel != "" {
	// 	os.Setenv("RIOOS_SLACK_USER_ID", boot.securityOptions.SlackChannel)
	// }
	// if boot.securityOptions.SlackApiKey != "" {
	// 	os.Setenv("RIOOS_SLACK_API_KEY", boot.securityOptions.SlackApiKey)
	// }

	if err := events.NewWrap(toMap(rioconfig.Notifiers)); err != nil {
		glog.Warningf("event controller failed to start :%s",err)
		return err
	}
	return nil
}
