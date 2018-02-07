/*Copyright (c) 2018 Rio Advancement Inc.*/

package storlet

import (
	"fmt"
	"net"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

func newMount(mounterPath string) mount.Interface {
	return mount.New(mounterPath)
}

// VolumeHost interface implementation for StorletPoolManager.

var _ vol.VolumeHost = &StorletPoolManager{}

func (ctrl *StorletPoolManager) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StorletPoolManager) GetAssemblyVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletPoolManager) GetAssemblyPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (ctrl *StorletPoolManager) GetPodVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletPoolManager) GetPodPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (ctrl *StorletPoolManager) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StorletPoolManager) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StorletPoolManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorletPoolManager) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID string) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StorletPoolManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorletPoolManager) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StorletPoolManager) GetMounter() mount.Interface {
	return newMount("")
}

func (ctrl *StorletPoolManager) GetWriter() io.Writer {
	return nil
}

func (ctrl *StorletPoolManager) GetHostName() string {
	return ""
}

func (ctrl *StorletPoolManager) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("StorletPoolManager.GetHostIP() is not implemented")
}

func (ctrl *StorletPoolManager) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *StorletPoolManager) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in StorletPoolManager")
	}
}

func (adc *StorletPoolManager) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in StorletPoolManager")
	}
}

func (ctrl *StorletPoolManager) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in StorletPoolManager")
}

//

// VolumeHost interface implementation for StorletHanshakeManager.

var _ vol.VolumeHost = &StorletHanshakeManager{}

func (ctrl *StorletHanshakeManager) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetAssemblyVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetAssemblyPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetPodVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetPodPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (ctrl *StorletHanshakeManager) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StorletHanshakeManager) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StorletHanshakeManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorletHanshakeManager) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID string) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StorletHanshakeManager.NewWrapperMounter is not implemented")
}

func (ctrl *StorletHanshakeManager) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StorletHanshakeManager) GetMounter() mount.Interface {
	return newMount("")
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

// VolumeHost interface implementation for StorletConnectorServer.

var _ vol.VolumeHost = &StorletConnectorServer{}

func (ctrl *StorletConnectorServer) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *StorletConnectorServer) GetAssemblyVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletConnectorServer) GetAssemblyPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (ctrl *StorletConnectorServer) GetPodVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *StorletConnectorServer) GetPodPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (ctrl *StorletConnectorServer) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *StorletConnectorServer) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("StorletConnectorServer.NewWrapperMounter is not implemented")
}

func (ctrl *StorletConnectorServer) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID string) (vol.Unmounter, error) {
	return nil, fmt.Errorf("StorletConnectorServer.NewWrapperMounter is not implemented")
}

func (ctrl *StorletConnectorServer) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *StorletConnectorServer) GetMounter() mount.Interface {
	return newMount("")
}

func (ctrl *StorletConnectorServer) GetWriter() io.Writer {
	return nil
}

func (ctrl *StorletConnectorServer) GetHostName() string {
	return ""
}

func (ctrl *StorletConnectorServer) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("StorletConnectorServer.GetHostIP() is not implemented")
}

func (ctrl *StorletConnectorServer) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *StorletConnectorServer) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in StorletConnectorServer")
	}
}

func (adc *StorletConnectorServer) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in StorletConnectorServer")
	}
}

func (ctrl *StorletConnectorServer) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in StorletConnectorServer")
}
