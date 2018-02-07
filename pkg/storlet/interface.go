/* Copyright (c) 2018 Rio Advancement Inc. */

package storlet

import (
	"gitlab.com/rioos/beedi/pkg/apis/storage/v1"
)

type StorageBroadcast interface {
	GetStorageId(stype v1.StorageType) string
	SetStorageId(stype v1.StorageType, ScID string)
}

type StorageManager interface {
	Run(stop <-chan struct{})
}
