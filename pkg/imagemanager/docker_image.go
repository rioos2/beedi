/* Copyright (c) 2017 RioCorp Inc. */

package imagemanager

import (
	"fmt"
	"os"
	// corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  dockertypes "github.com/docker/engine-api/types"
	libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
)

type dockerImage struct {
	client libdocker.Interface
}

func NewDockerImageService(dockerClient libdocker.Interface) ImageService {
	return &dockerImage{dockerClient}
}

func (d *dockerImage) PushImage(imagePath string, img *ImageCreateRequest)  error {
  if err := d.loadDockerImage(imagePath); err != nil {
		return err
	}
  	imageName := img.Plan.ImageName()
    // authConfig := dockertypes.AuthConfig{}
  	// if auth != nil {
  	// 	authConfig.Username = auth.Username
  	// 	authConfig.Password = auth.Password
  	// 	authConfig.ServerAddress = auth.ServerAddress
  	// 	authConfig.IdentityToken = auth.IdentityToken
  	// 	authConfig.RegistryToken = auth.RegistryToken
  	// }

    err := d.client.PushImage(imageName, dockertypes.ImagePushOptions{})
  	// if err == nil {
  	// 	resp.Body.Close()
  	// 	return  nil
  	// }
	return  err
}

func (d *dockerImage) loadDockerImage(srcPath string) error {
	file, err := os.Open(srcPath)
	defer file.Close()

	resp, err := d.client.LoadImage(file, false)
	if err == nil {
		resp.Body.Close()
		return nil
	}
	return err
}

func (d *dockerImage) CreateImage(img *ImageCreateRequest) error {
	return fmt.Errorf("create image not implemented for docker image")
}
