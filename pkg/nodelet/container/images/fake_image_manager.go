/*
Copyright 2016 The Rioos Authors.
*/

package images

import (
  "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// imageManager provides the functionalities for image pulling.
type fakeImageManager struct {

}

var _ ImageManager = &fakeImageManager{}

func NewFakeImageManager() ImageManager {
  return &fakeImageManager{}
}

func (f *fakeImageManager) EnsureImageExists(assembly *v1.Assembly, container *v1.Container, pullSecrets []v1.Secret) (string, string, error) {
  return container.Image, "test-image ok", nil
}
