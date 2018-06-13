package volumes

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
)

type GitVolume struct {
	apiclient clientset.Interface
}

func NewGitVolume(apiclient clientset.Interface, volumeSrc []MultiVolumes) *NewGitVolume {
	&NewGitVolume{
		apiclient: apiclient,
		volumeSrc: volumeSrc,
	}
}
func (v *NewGitVolume) BuildVolumes() error {
}
