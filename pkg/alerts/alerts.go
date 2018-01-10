/* Copyright (c) 2017 RioCorp Inc. */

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
	Status          utils.Status
	Data            []byte
	FileName        string
	FileExtn        string
	FileTitle       string
	FileDescription string
}

func NewAlertEvent(id, kind string) *AlertEvent {
	return &AlertEvent{Id: id, Kind: kind}
}

func (a *AlertEvent) TriggerFile() error {
	mi := make(map[string]string)
	mi[constants.ASSEMBLY_ID] = a.Id
	mi[constants.ACCOUNT_ID] = a.AccountId
	mi["filename"] = a.FileName
	mi["file_type"] = a.FileExtn
	mi["file_description"] = a.FileDescription
	mi["file_title"] = a.FileTitle //  "Rio/OS security QR-Code"

	newEvent := events.NewMulti(
		[]*events.Event{
			&events.Event{
				AccountsId:  a.AccountId,
				EventAction: alerts.SLACKFILE,
				EventType:   constants.EventUser,
				EventData:   alerts.EventData{M: mi, B: a.Data},
				Timestamp:   time.Now().Local(),
			},
		})

	return newEvent.Write()
}

func (a *AlertEvent) EventNotify(message string) error {
	mi := make(map[string]string)
	mi["message"] = message
	mi[constants.ASSEMBLY_ID] = a.Id
	mi[constants.ACCOUNT_ID] = a.AccountId

	newEvent := events.NewMulti(
		[]*events.Event{
			&events.Event{
				AccountsId:  a.AccountId,
				EventAction: alerts.STATUS,
				EventType:   constants.EventUser,
				EventData:   alerts.EventData{M: mi},
				Timestamp:   time.Now().Local(),
			},
		})
	return newEvent.Write()
}
