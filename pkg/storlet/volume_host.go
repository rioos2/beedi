/* Copyright (c) 2017 RioCorp Inc. */

package storlet

import (
	"fmt"
	"net"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	vol "gitlab.com/rioos/beedi/pkg/volume"
)

// VolumeHost interface implementation for StoreletServer.

var _ vol.VolumeHost = &StoreletServer{}

func (ctrl *StoreletServer) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StoreletServer) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StoreletServer) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StoreletServer) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StoreletServer) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StoreletServer) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StoreletServer) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StoreletServer.NewWrapperMounter is not implemented")
}

func (ctrl *StoreletServer) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StoreletServer.NewWrapperMounter is not implemented")
}

func (ctrl *StoreletServer) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StoreletServer) GetMounter() mount.Interface {
	return nil
}

func (ctrl *StoreletServer) GetWriter() io.Writer {
	return nil
}

func (ctrl *StoreletServer) GetHostName() string {
	return ""
}

func (ctrl *StoreletServer) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("StoreletServer.GetHostIP() is not implemented")
}

func (ctrl *StoreletServer) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *StoreletServer) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in StoreletServer")
	}
}

func (adc *StoreletServer) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in StoreletServer")
	}
}

func (ctrl *StoreletServer) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in StoreletServer")
}
//




// VolumeHost interface implementation for StorletHanshakeManager.

var _ vol.VolumeHost = &StorletHanshakeManager{}

func (ctrl *StorletHanshakeManager) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StorletHanshakeManager) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StorletHanshakeManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorletHanshakeManager) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StorletHanshakeManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorletHanshakeManager) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StorletHanshakeManager) GetMounter() mount.Interface {
	return nil
}

func (ctrl *StorletHanshakeManager) GetWriter() io.Writer {
	return nil
}

func (ctrl *StorletHanshakeManager) GetHostName() string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("StorletHanshakeManager.GetHostIP() is not implemented")
}

func (ctrl *StorletHanshakeManager) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *StorletHanshakeManager) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in StorletHanshakeManager")
	}
}

func (adc *StorletHanshakeManager) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in StorletHanshakeManager")
	}
}

func (ctrl *StorletHanshakeManager) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in StorletHanshakeManager")
}


// VolumeHost interface implementation for StoreletConnectorServer.

var _ vol.VolumeHost = &StoreletConnectorServer{}

func (ctrl *StoreletConnectorServer) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StoreletConnectorServer) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StoreletConnectorServer) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StoreletConnectorServer) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StoreletConnectorServer) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *StoreletConnectorServer) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StoreletConnectorServer) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StoreletConnectorServer.NewWrapperMounter is not implemented")
}

func (ctrl *StoreletConnectorServer) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StoreletConnectorServer.NewWrapperMounter is not implemented")
}

func (ctrl *StoreletConnectorServer) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StoreletConnectorServer) GetMounter() mount.Interface {
	return nil
}

func (ctrl *StoreletConnectorServer) GetWriter() io.Writer {
	return nil
}

func (ctrl *StoreletConnectorServer) GetHostName() string {
	return ""
}

func (ctrl *StoreletConnectorServer) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("StoreletConnectorServer.GetHostIP() is not implemented")
}

func (ctrl *StoreletConnectorServer) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *StoreletConnectorServer) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in StoreletConnectorServer")
	}
}

func (adc *StoreletConnectorServer) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in StoreletConnectorServer")
	}
}

func (ctrl *StoreletConnectorServer) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in StoreletConnectorServer")
}
