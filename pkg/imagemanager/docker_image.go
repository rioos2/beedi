
/* Copyright (c) 2017 RioCorp Inc. */

package imagemanager

import (
  corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"

)


type dockerImage struct {
  client  libdocker.Interface
}

func NewDockerImageService(dockerClient libdocker.Interface) ImageService {
 return &dockerImage{dockerClient}
}

func (d *dockerImage) PushImage(outpath string, plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error) {
 return "", nil
}

func (d *dockerImage) CreateImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error) {
  return "", nil
}
