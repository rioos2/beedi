package volumes

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
)

type PublicVolume struct {
	apiclient clientset.Interface
}

func NewPublicVolume(apiclient clientset.Interface) *NewPublicVolume {
	&NewPublicVolume{
		apiclient: apiclient,
	}
}
func (v *NewPublicVolume) BuildVolumes() error {
}
