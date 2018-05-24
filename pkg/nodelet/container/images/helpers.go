/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package images

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

// throttleImagePulling wraps rioruntime.ImageService to throttle image
// pulling based on the given QPS and burst limits. If QPS is zero, defaults
// to no throttling.
func throttleImagePulling(imageService rioruntime.ImageService, qps float32, burst int) rioruntime.ImageService {
	if qps == 0.0 {
		return imageService
	}
	return &throttledImageService{
		ImageService: imageService,
		limiter:      flowcontrol.NewTokenBucketRateLimiter(qps, burst),
	}
}

type throttledImageService struct {
	rioruntime.ImageService
	limiter flowcontrol.RateLimiter
}

func (ts throttledImageService) PullImage(image rioruntime.ImageSpec, secrets []v1.Secret) (string, error) {
	if ts.limiter.TryAccept() {
		return ts.ImageService.PullImage(image, secrets)
	}
	return "", fmt.Errorf("pull QPS exceeded.")
}
