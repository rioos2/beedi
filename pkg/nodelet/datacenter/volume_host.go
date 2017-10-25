/* Copyright (c) 2017 RioCorp Inc. */

package datacenter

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

// VolumeHost interface implementation for DatacenterController.

var _ vol.VolumeHost = &DatacenterController{}

func (ctrl *DatacenterController) GetPluginDir(pluginName string) string {
	return ""
}

func (ctrl *DatacenterController) GetAssemblyVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *DatacenterController) GetAssemblyPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *DatacenterController) GetPodVolumeDir(assemblyUID types.UID, pluginName string, volumeName string) string {
	return ""
}

func (ctrl *DatacenterController) GetPodPluginDir(assemblyUID types.UID, pluginName string) string {
	return ""
}

func (ctrl *DatacenterController) GetAranClient() clientset.Interface {
	return ctrl.aranClient
}

func (ctrl *DatacenterController) NewWrapperMounter(volName string, spec vol.Spec, assembly *v1.Pod, opts vol.VolumeOptions) (vol.Mounter, error) {
	return nil, fmt.Errorf("DatacenterController.NewWrapperMounter is not implemented")
}

func (ctrl *DatacenterController) NewWrapperUnmounter(volName string, spec vol.Spec, assemblyUID types.UID) (vol.Unmounter, error) {
	return nil, fmt.Errorf("DatacenterController.NewWrapperMounter is not implemented")
}

func (ctrl *DatacenterController) GetCloudProvider() cloudprovider.Interface {
	return nil
}

func (ctrl *DatacenterController) GetMounter() mount.Interface {
	return nil
}

func (ctrl *DatacenterController) GetWriter() io.Writer {
	return nil
}

func (ctrl *DatacenterController) GetHostName() string {
	return ""
}

func (ctrl *DatacenterController) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("DatacenterController.GetHostIP() is not implemented")
}

func (ctrl *DatacenterController) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

func (adc *DatacenterController) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return func(_, _ string) (*v1.Secret, error) {
		return nil, fmt.Errorf("GetSecret unsupported in DatacenterController")
	}
}

func (adc *DatacenterController) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return func(_, _ string) (*v1.ConfigMap, error) {
		return nil, fmt.Errorf("GetConfigMap unsupported in DatacenterController")
	}
}

func (ctrl *DatacenterController) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in DatacenterController")
}
//
