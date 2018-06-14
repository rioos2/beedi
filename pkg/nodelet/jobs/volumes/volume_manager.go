package volumes

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
)

type MultiVolumes interface {
	BuildVolumes() error
}

type VolumeManager struct {
	apiclient clientset.Interface
	volumeSrc []MultiVolumes
}

func NewVolumeManager(apiclient clientset.Interface, volumeSrc []MultiVolumes) *VolumeManager {
	&VolumeManager{
		apiclient: apiclient,
		volumeSrc: volumeSrc,
	}
}
func (v *VolumeManager) RunVolumes() {
}
