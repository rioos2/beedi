/* Copyright (c) 2017 RioCorp Inc. */

package machines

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

// VolumeHost interface implementation for VirtletManager.

var _ vol.VolumeHost = &VirtletManager{}

func (ctrl *VirtletManager) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *VirtletManager) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *VirtletManager) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *VirtletManager) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *VirtletManager) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *VirtletManager) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *VirtletManager) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("VirtletManager.NewWrapperMounter is not implemented")
}

func (ctrl *VirtletManager) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("VirtletManager.NewWrapperMounter is not implemented")
}

func (ctrl *VirtletManager) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *VirtletManager) GetMounter() mount.Interface {
	return nil
}

func (ctrl *VirtletManager) GetWriter() io.Writer {
	return nil
}

func (ctrl *VirtletManager) GetHostName() string {
	return ""
}

func (ctrl *VirtletManager) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("VirtletManager.GetHostIP() is not implemented")
}

func (ctrl *VirtletManager) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *VirtletManager) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in VirtletManager")
	}
}

func (adc *VirtletManager) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in VirtletManager")
	}
}

func (ctrl *VirtletManager) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in VirtletManager")
}

//
