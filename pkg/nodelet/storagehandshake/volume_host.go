/* Copyright (c) 2017 RioCorp Inc. */

package storagehandshake

import (
	"fmt"
	"net"

	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// VolumeHost interface implementation for StorageHandshakeManager.

var _ vol.VolumeHost = &StorageHandshakeManager{}

func (ctrl *StorageHandshakeManager) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StorageHandshakeManager) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorageHandshakeManager) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StorageHandshakeManager) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorageHandshakeManager) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StorageHandshakeManager) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StorageHandshakeManager) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StorageHandshakeManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorageHandshakeManager) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StorageHandshakeManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorageHandshakeManager) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StorageHandshakeManager) GetMounter() mount.Interface {
	return nil
}

func (ctrl *StorageHandshakeManager) GetWriter() io.Writer {
	return nil
}

func (ctrl *StorageHandshakeManager) GetHostName() string {
	return ""
}

func (ctrl *StorageHandshakeManager) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("StorageHandshakeManager.GetHostIP() is not implemented")
}

func (ctrl *StorageHandshakeManager) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *StorageHandshakeManager) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in StorageHandshakeManager")
	}
}

func (adc *StorageHandshakeManager) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in StorageHandshakeManager")
	}
}

func (ctrl *StorageHandshakeManager) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in StorageHandshakeManager")
}

//
