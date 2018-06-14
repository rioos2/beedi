package volumes

import (
	"fmt"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
)

type OpenioVolume struct {
	apiclient clientset.Interface
}

func NewOpenioVolume(apiclient clientset.Interface) *NewOpenioVolume {
	&NewOpenioVolume{
		apiclient: apiclient,
	}
}
func (v *NewOpenioVolume) BuildVolumes() error {

}
