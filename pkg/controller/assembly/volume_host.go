/* Copyright (c) 2017 RioCorp Inc. */

package assembly

import (
	"fmt"
	"net"

	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/pkg/util/clone"
	vol "gitlab.com/rioos/beedi/pkg/volume"
)

// VolumeHost interface implementation for AssemblyController.

var _ vol.VolumeHost = &AssemblyController{}

func (ctrl *AssemblyController) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *AssemblyController) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *AssemblyController) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *AssemblyController) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *AssemblyController) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *AssemblyController) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *AssemblyController) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("AssemblyController.NewWrapperMounter is not implemented")
}

func (ctrl *AssemblyController) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("AssemblyController.NewWrapperMounter is not implemented")
}

func (ctrl *AssemblyController) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *AssemblyController) GetMounter() mount.Interface {
	return nil
}

func (ctrl *AssemblyController) GetWriter() io.Writer {
	return nil
}

func (ctrl *AssemblyController) GetHostName() string {
	return ""
}

func (ctrl *AssemblyController) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("AssemblyController.GetHostIP() is not implemented")
}

func (ctrl *AssemblyController) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *AssemblyController) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in AssemblyController")
	}
}

func (adc *AssemblyController) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in AssemblyController")
	}
}

func (ctrl *AssemblyController) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in AssemblyController")
}

//
