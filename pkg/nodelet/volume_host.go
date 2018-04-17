/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	"fmt"
	"net"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/nodelet/configmap"
	"gitlab.com/rioos/beedi/pkg/nodelet/secret"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/volume"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// NewInitializedVolumePluginMgr returns a new instance of
// volume.VolumePluginMgr initialized with nodelets implementation of the
// volume.VolumeHost interface.
//
// nodelet - used by VolumeHost methods to expose nodelet specific parameters
// plugins - used to initialize volumePluginMgr
func NewInitializedVolumePluginMgr(
	nodelet *Nodelet,
	secretManager secret.Manager,
	configMapManager configmap.Manager,
	plugins []volume.VolumePlugin) (*volume.VolumePluginMgr, error) {
	kvh := &nodeletVolumeHost{
		nodelet:          nodelet,
		volumePluginMgr:  volume.VolumePluginMgr{},
		secretManager:    secretManager,
		configMapManager: configMapManager,
	}

	if err := kvh.volumePluginMgr.InitPlugins(plugins, kvh); err != nil {
		return nil, fmt.Errorf(
			"Could not initialize volume plugins for NodeletVolumePluginMgr: %v",
			err)
	}

	return &kvh.volumePluginMgr, nil
}

// Compile-time check to ensure nodeletVolumeHost implements the VolumeHost interface
var _ volume.VolumeHost = &nodeletVolumeHost{}

func (kvh *nodeletVolumeHost) GetPluginDir(pluginName string) string {
	return kvh.nodelet.getPluginDir(pluginName)
}

type nodeletVolumeHost struct {
	nodelet          *Nodelet
	volumePluginMgr  volume.VolumePluginMgr
	secretManager    secret.Manager
	configMapManager configmap.Manager
}

func (kvh *nodeletVolumeHost) GetAssemblyVolumeDir(podUID string, pluginName string, volumeName string) string {
	return kvh.nodelet.getAssemblyVolumeDir(podUID, pluginName, volumeName)
}

func (kvh *nodeletVolumeHost) GetAssemblyPluginDir(podUID string, pluginName string) string {
	return kvh.nodelet.getAssemblyPluginDir(podUID, pluginName)
}

func (kvh *nodeletVolumeHost) GetAranClient() clientset.Interface {
	return kvh.nodelet.aranClient
}

func (kvh *nodeletVolumeHost) NewWrapperMounter(
	volName string,
	spec volume.Spec,
	assembly *v1.Assembly,
	opts volume.VolumeOptions) (volume.Mounter, error) {
	// The name of wrapper volume is set to "wrapped_{wrapped_volume_name}"
	wrapperVolumeName := "wrapped_" + volName
	if spec.Volume != nil {
		spec.Volume.Name = wrapperVolumeName
	}

	return kvh.nodelet.newVolumeMounterFromPlugins(&spec, assembly, opts)
}

func (kvh *nodeletVolumeHost) NewWrapperUnmounter(volName string, spec volume.Spec, podUID string) (volume.Unmounter, error) {
	// The name of wrapper volume is set to "wrapped_{wrapped_volume_name}"
	wrapperVolumeName := "wrapped_" + volName
	if spec.Volume != nil {
		spec.Volume.Name = wrapperVolumeName
	}

	plugin, err := kvh.nodelet.volumePluginMgr.FindPluginBySpec(&spec)
	if err != nil {
		return nil, err
	}

	return plugin.NewUnmounter(spec.Name(), podUID)
}

func (kvh *nodeletVolumeHost) GetCloudProvider() cloudprovider.Interface {
	return kvh.nodelet.cloud
}

func (kvh *nodeletVolumeHost) GetMounter() mount.Interface {
	return kvh.nodelet.mounter
}

func (kvh *nodeletVolumeHost) GetWriter() io.Writer {
	return kvh.nodelet.writer
}

func (kvh *nodeletVolumeHost) GetHostName() string {
	return kvh.nodelet.hostname
}

func (kvh *nodeletVolumeHost) GetHostIP() (net.IP, error) {
	return kvh.nodelet.GetHostIP()
}

func (kvh *nodeletVolumeHost) GetNodeAllocatable() (v1.ResourceList, error) {
	node, err := kvh.nodelet.getNodeAnyWay()
	if err != nil {
		return nil, fmt.Errorf("error retrieving node: %v", err)
	}
	return node.Status.Allocatable, nil
}

func (kvh *nodeletVolumeHost) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return kvh.secretManager.GetSecret
}

func (kvh *nodeletVolumeHost) GetConfigMapFunc() func(namespace, name string) (*v1.ConfigMap, error) {
	return kvh.configMapManager.GetConfigMap
}

func (kvh *nodeletVolumeHost) GetNodeLabels() (map[string]string, error) {
	node, err := kvh.nodelet.GetNode()
	if err != nil {
		return nil, fmt.Errorf("error retrieving node: %v", err)
	}
	return node.Labels, nil
}
