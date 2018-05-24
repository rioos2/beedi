/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package images

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"time"
)

type pullResult struct {
	imageRef string
	err      error
}

type imagePuller interface {
	pullImage(rioruntime.ImageSpec, []v1.Secret, chan<- pullResult)
}

var _, _ imagePuller = &parallelImagePuller{}, &serialImagePuller{}

type parallelImagePuller struct {
	imageService rioruntime.ImageService
}

func newParallelImagePuller(imageService rioruntime.ImageService) imagePuller {
	return &parallelImagePuller{imageService}
}

func (pip *parallelImagePuller) pullImage(spec rioruntime.ImageSpec, pullSecrets []v1.Secret, pullChan chan<- pullResult) {
	go func() {
		imageRef, err := pip.imageService.PullImage(spec, pullSecrets)
		pullChan <- pullResult{
			imageRef: imageRef,
			err:      err,
		}
	}()
}

// Maximum number of image pull requests than can be queued.
const maxImagePullRequests = 10

type serialImagePuller struct {
	imageService rioruntime.ImageService
	pullRequests chan *imagePullRequest
}

func newSerialImagePuller(imageService rioruntime.ImageService) imagePuller {
	fmt.Printf("----------- newSerialImagePuller -------------\n")
	imagePuller := &serialImagePuller{imageService, make(chan *imagePullRequest, maxImagePullRequests)}
	go wait.Until(imagePuller.processImagePullRequests, time.Second, wait.NeverStop)
	return imagePuller
}

type imagePullRequest struct {
	spec        rioruntime.ImageSpec
	pullSecrets []v1.Secret
	pullChan    chan<- pullResult
}

func (sip *serialImagePuller) pullImage(spec rioruntime.ImageSpec, pullSecrets []v1.Secret, pullChan chan<- pullResult) {
	fmt.Printf("********* pullImage **********\n")
	sip.pullRequests <- &imagePullRequest{
		spec:        spec,
		pullSecrets: pullSecrets,
		pullChan:    pullChan,
	}
}

func (sip *serialImagePuller) processImagePullRequests() {
	fmt.Printf("********* processImagePullRequests **********\n")
	for pullRequest := range sip.pullRequests {
		imageRef, err := sip.imageService.PullImage(pullRequest.spec, pullRequest.pullSecrets)
		pullRequest.pullChan <- pullResult{
			imageRef: imageRef,
			err:      err,
		}
	}
}
