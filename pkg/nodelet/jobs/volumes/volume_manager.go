package volumes

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
)

type MuliteVolumes interface {
	BuildVolumes() error
}

type VolumeManager struct {
	apiclient clientset.Interface
	volumeSrc []MuliteVolumes
}
