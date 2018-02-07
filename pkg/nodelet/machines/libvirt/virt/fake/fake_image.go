/* Copyright (c) 2018 Rio Advancement Inc. */

package fake

import (
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
)

type FakeImageManager struct {
	rec  Recorder
	pool *FakeStoragePool
}

func NewFakeImageManager(rec Recorder, storagePool *FakeStoragePool) *FakeImageManager {
	return &FakeImageManager{
		rec:  rec,
		pool: storagePool,
	}
}

func (im *FakeImageManager) GetImageVolume(imageName string) (virt.VirtStorageVolume, error) {
	im.rec.Rec("GetImageVolume", imageName)
	return &FakeStorageVolume{
		rec:  im.rec,
		pool: im.pool,
		name: "fake volume name",
		path: "/fake/volume/path",
	}, nil
}
