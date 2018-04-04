/* Copyright (c) 2018 Rio Advancement Inc. */
package urknall

import (
	"time"

	"gitlab.com/rioos/beedi/rio.io/urknall/pubsub"
)

func message(key string, hostname string, taskName string) (msg *pubsub.Message) {
	return &pubsub.Message{Key: key, StartedAt: time.Now(), Hostname: hostname, TaskName: taskName}
}
