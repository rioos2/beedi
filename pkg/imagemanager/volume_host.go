/* Copyright (c) 2018 Rio Advancement Inc. */

package imagemanager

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

// VolumeHost interface implementation for imageManager.

var _ vol.VolumeHost = &imageManager{}

func (im *imageManager) GetPluginDir(pluginName string) string {
	return ""
}

func (im *imageManager) GetAssemblyVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (im *imageManager) GetAssemblyPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (im *imageManager) GetPodVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return ""
}

func (im *imageManager) GetPodPluginDir(assemblyUID string, pluginName string) string {
	return ""
}

func (im *imageManager) GetAranClient() clientset.Interface {
	return im.aranClient
}

func (im *imageManager) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("imageManager.NewWrapperMounter is not implemented")
}

func (im *imageManager) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID string) (vol.Unmounter, error) {
	return nil, fmt.Errorf("imageManager.NewWrapperMounter is not implemented")
}

func (im *imageManager) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (im *imageManager) GetMounter() mount.Interface {
	return newMount("")
}

func (im *imageManager) GetWriter() io.Writer {
	return nil
}

func (im *imageManager) GetHostName() string {
	return ""
}

func (im *imageManager) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("imageManager.GetHostIP() is not implemented")
}

func (im *imageManager) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (im *imageManager) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in imageManager")
	}
}

func (im *imageManager) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in imageManager")
	}
}

func (im *imageManager) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in imageManager")
}
