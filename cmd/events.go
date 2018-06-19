/* Copyright (c) 2018 Rio Advancement Inc. */

package cmd

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/pkg/events"
	"gitlab.com/rioos/beedi/pkg/events/utils"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
)

func toMap(notifies map[string]rest.Notifier, rootdir string) events.EventsSettingMap {
	glog.Infof("nodifiers %#v", notifies)
	em := make(events.EventsSettingMap)
	for provider, d := range notifies {
		if d.Enabled {
			d.Config[constants.ENABLED] = constants.TRUE
		}
		em[utils.EventNotifier(provider)] = d.Config
	}

	return em
}

func StartEventsHandler(rioconfig *rest.Config, rootdir string) error {
	if rioconfig.Notifiers == nil || len(rioconfig.Notifiers) <= 0 {
		glog.Warningf("Event configuration credentials not available")
		return nil
	}
	if err := events.NewWrap(toMap(rioconfig.Notifiers, rootdir)); err != nil {
		glog.Warningf("event controller failed to start :%s", err)
		return err
	}
	return nil
}
