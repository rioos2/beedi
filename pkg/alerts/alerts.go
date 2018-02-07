/* Copyright (c) 2018 Rio Advancement Inc. */

package alerts

import (
	"gitlab.com/rioos/beedi/pkg/events"
	"gitlab.com/rioos/beedi/pkg/events/alerts"
	"gitlab.com/rioos/beedi/pkg/events/utils"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	"time"
)

type AlertEvent struct {
	Kind            string
	Id              string
	Name            string
	AccountId       string
	Email           string
	Status          utils.Status
	Data            []byte
	FileName        string
	FileExtn        string
	FileTitle       string
	FileDescription string
	Metadata        map[string]string
}

func NewAlertEvent(id, kind string) *AlertEvent {
	return &AlertEvent{Id: id, Kind: kind}
}

func (a *AlertEvent) TriggerFile() error {
	return a.triggerFile(alerts.ACCESS)
}

func (a *AlertEvent) triggerFile(action alerts.EventAction) error {
	mi := make(map[string]string)
	mi[constants.ASSEMBLY_ID] = a.Id
	mi[constants.ACCOUNT_ID] = a.AccountId
	mi[constants.FILE_NAME] = a.FileName
	mi[constants.FILE_TYPE] = a.FileExtn
	mi[constants.FILE_DESCRIPTION] = a.FileDescription
	mi[constants.FILE_TITLE] = a.FileTitle
	mi[constants.EMAIL] = a.Email
	for k, v := range a.Metadata {
		mi[k] = v
	}
	newEvent := events.NewMulti(
		[]*events.Event{
			&events.Event{
				AccountsId:  a.AccountId,
				EventAction: action,
				Notifier:    constants.ALL,
				EventType:   constants.EventUser,
				EventData:   alerts.EventData{M: mi, B: a.Data},
				Timestamp:   time.Now().Local(),
			},
		})

	return newEvent.Write()
}

func (a *AlertEvent) EventNotify(message string, action alerts.EventAction) error {
	return a.notify(message, action)
}

func (a *AlertEvent) notify(message string, action alerts.EventAction) error {
	mi := make(map[string]string)
	mi["message"] = message
	mi[constants.ASSEMBLY_ID] = a.Id
	mi[constants.ACCOUNT_ID] = a.AccountId
	mi[constants.EMAIL] = a.Email
	for k, v := range a.Metadata {
		mi[k] = v
	}
	newEvent := events.NewMulti(
		[]*events.Event{
			&events.Event{
				AccountsId:  a.AccountId,
				EventAction: action,
				Notifier:    constants.ALL,
				EventType:   constants.EventUser,
				EventData:   alerts.EventData{M: mi},
				Timestamp:   time.Now().Local(),
			},
		})
	return newEvent.Write()
}
