package events

import (
	"fmt"
	log "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/events/alerts"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
)

// AfterFunc represents a after alert function, that can be registered with
// NewUser function.
type AfterFunc func(evt *Event) error

type AfterFuncs []AfterFunc

type AfterFuncsMap map[alerts.EventAction]AfterFuncs

var notifiers map[constants.Notifier]alerts.Notifier
var Enabler map[constants.Notifier]bool = map[constants.Notifier]bool{constants.SMTP: false, constants.SLACK: false, constants.BILLMGR: false}

type User struct {
	stop chan struct{}
	fns  AfterFuncsMap
}

func NewUser(e EventsConfigMap, fnmap AfterFuncsMap) *User {
	register(e)
	return &User{fns: fnmap}
}

func register(e EventsConfigMap) {
	notifiers = make(map[constants.Notifier]alerts.Notifier)
	notifiers[constants.SMTP] = newMailer(e.Get(constants.SMTP), make(map[string]string, 0))
	notifiers[constants.SLACK] = newSlack(e.Get(constants.SLACK))
	enabler(e)
}

func enabler(e EventsConfigMap) {
	for key, _ := range Enabler {
		if e.Get(key)[constants.ENABLED] == constants.TRUE {
			Enabler[key] = true
		}
	}
}

func IsEnabled(event constants.Notifier) bool {
	return Enabler[event]
}

func newMailer(m map[string]string, n map[string]string) alerts.Notifier {
	return alerts.NewMailer(m, n)
}

func newSlack(m map[string]string) alerts.Notifier {
	return alerts.NewSlack(m)
}

// Watches for new vms, or vms destroyed.
func (self *User) Watch(eventsChannel *EventChannel) error {
	self.stop = make(chan struct{})
	go func() {
		for {
			select {
			case event := <-eventsChannel.channel:
				log.V(4).Infof("user event watcher receives event for action : %v", event.EventAction.String())
				switch {
				case event.Notifier == constants.ALL:
					err := self.alert(event)
					if err != nil {
						log.Warningf("Failed to process watch event: %v", err)
					}
				case event.EventAction == alerts.SENDFILE:
					err := self.notify(event)
					if err != nil {
						log.Warningf("Failed to process watch event: %v", err)
					}
				case event.EventAction == alerts.MESSAGE:
					err := self.notify(event)
					if err != nil {
						log.Warningf("Failed to process watch event: %v", err)
					}
				}
			case <-self.stop:
				log.Info("user watcher exiting")
				return

			}
		}
	}()
	return nil
}

func (self *User) alert(evt *Event) error {
	var err error
	for _, a := range notifiers {
		err = a.Notify(evt.EventAction, evt.EventData)
	}
	if err != nil {
		return err
	}
	return self.after(evt)
}

func (self *User) notify(evt *Event) error {
	var n alerts.Notifier
	var ok bool
	n, ok = notifiers[evt.Notifier]
	if !ok {
		n, ok = notifiers[defaultNotifier]
	}
	if ok {
		return n.Notify(evt.EventAction, evt.EventData)
	}
	return fmt.Errorf("%s notifier not initialized", evt.Notifier)
}

func (self *User) after(evt *Event) error {
	var err error
	perActionfns := self.fns[evt.EventAction]
	for _, fn := range perActionfns {
		err = fn(evt)
	}
	return err
}

func (self *User) Close() {
	if self.stop != nil {
		close(self.stop)
	}
}
