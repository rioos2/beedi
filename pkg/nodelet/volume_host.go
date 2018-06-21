/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	"fmt"
	"net"
	"path/filepath"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/nodelet/secret"
	"gitlab.com/rioos/beedi/pkg/nodelet/settingmap"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/util/path"
	"gitlab.com/rioos/beedi/pkg/volume"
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
	settingMapManager settingmap.Manager,
	plugins []volume.VolumePlugin) (*volume.VolumePluginMgr, error) {
	nvh := &nodeletVolumeHost{
		nodelet:           nodelet,
		volumePluginMgr:   volume.VolumePluginMgr{},
		secretManager:     secretManager,
		settingMapManager: settingMapManager,
	}

	if err := nvh.volumePluginMgr.InitPlugins(plugins, nvh); err != nil {
		return nil, fmt.Errorf(
			"Could not initialize volume plugins for NodeletVolumePluginMgr: %v",
			err)
	}

	return &nvh.volumePluginMgr, nil
}

// Compile-time check to ensure nodeletVolumeHost implements the VolumeHost interface
var _ volume.VolumeHost = &nodeletVolumeHost{}

func (nvh *nodeletVolumeHost) GetPluginDir(pluginName string) string {
	return nvh.nodelet.getPluginDir(pluginName)
}

type nodeletVolumeHost struct {
	nodelet           *Nodelet
	volumePluginMgr   volume.VolumePluginMgr
	secretManager     secret.Manager
	settingMapManager settingmap.Manager
}

func (nvh *nodeletVolumeHost) GetAssemblyVolumeDir(podUID string, pluginName string, volumeName string) string {
	return nvh.nodelet.getAssemblyVolumeDir(podUID, pluginName, volumeName)
}

func (nvh *nodeletVolumeHost) GetAssemblyPluginDir(podUID string, pluginName string) string {
	return nvh.nodelet.getAssemblyPluginDir(podUID, pluginName)
}

func (nvh *nodeletVolumeHost) GetAranClient() clientset.Interface {
	return nvh.nodelet.aranClient
}

func (nvh *nodeletVolumeHost) NewWrapperMounter(
	volName string,
	spec volume.Spec,
	assembly *v1.Assembly,
	opts volume.VolumeOptions) (volume.Mounter, error) {
	// The name of wrapper volume is set to "wrapped_{wrapped_volume_name}"
	wrapperVolumeName := "wrapped_" + volName
	if spec.Volume != nil {
		spec.Volume.Name = wrapperVolumeName
	}

	return nvh.nodelet.newVolumeMounterFromPlugins(&spec, assembly, opts)
}

func (nvh *nodeletVolumeHost) NewWrapperUnmounter(volName string, spec volume.Spec, podUID string) (volume.Unmounter, error) {
	// The name of wrapper volume is set to "wrapped_{wrapped_volume_name}"
	wrapperVolumeName := "wrapped_" + volName
	if spec.Volume != nil {
		spec.Volume.Name = wrapperVolumeName
	}

	plugin, err := nvh.nodelet.volumePluginMgr.FindPluginBySpec(&spec)
	if err != nil {
		return nil, err
	}

	return plugin.NewUnmounter(spec.Name(), podUID)
}

func (nvh *nodeletVolumeHost) GetCloudProvider() cloudprovider.Interface {
	return nvh.nodelet.cloud
}

func (nvh *nodeletVolumeHost) GetMounter() mount.Interface {
	return nvh.nodelet.mounter
}

func (nvh *nodeletVolumeHost) GetWriter() io.Writer {
	return nvh.nodelet.writer
}

func (nvh *nodeletVolumeHost) GetHostName() string {
	return nvh.nodelet.hostname
}

func (nvh *nodeletVolumeHost) GetHostIP() (net.IP, error) {
	return nvh.nodelet.GetHostIP()
}

func (nvh *nodeletVolumeHost) GetNodeAllocatable() (v1.ResourceList, error) {
	node, err := nvh.nodelet.getNodeAnyWay()
	if err != nil {
		return nil, fmt.Errorf("error retrieving node: %v", err)
	}
	return node.Status.Allocatable, nil
}

func (nvh *nodeletVolumeHost) GetSecretFunc() func(namespace, name string) (*v1.Secret, error) {
	return nvh.secretManager.GetSecret
}

func (nvh *nodeletVolumeHost) GetSettingMapFunc() func(namespace, name string) (*v1.SettingMap, error) {
	return nvh.settingMapManager.GetSettingMap
}

func (nvh *nodeletVolumeHost) WriteSettingsMapReferenceAsFile(referenceId string, setting_map *v1.SettingMap) (string, error) {

	refType := setting_map.Data[v1.RioOSSettingMapType]
	switch refType {
	case v1.RioOSAPIserverStorage:
		prefixpath := filepath.Join(path.GetRioHome(), "storages", "local", referenceId)
		outPath, err := nvh.nodelet.WriteSettingsMapReferenceAsFile(prefixpath, setting_map)
		if err != nil {
			return outPath, fmt.Errorf("Error retrieving remote data: %v", err)
		}
		glog.V(4).Infof("Settings map reference as apiserver storage write at (%s)", outPath)
		return outPath, nil
	case v1.RioOSSettingMapTemplate:
		outPath, err := nvh.nodelet.ExecuteSettingsMapTemplate(referenceId, setting_map)
		if err != nil {
			return outPath, fmt.Errorf("Error retrieving remote data: %v", err)
		}

		glog.V(4).Infof("Settings map reference as apiserver storage write at (%s)", outPath)
		return outPath, nil
	}

	return "", nil
}

func (nvh *nodeletVolumeHost) GetNodeLabels() (map[string]string, error) {
	node, err := nvh.nodelet.GetNode()
	if err != nil {
		return nil, fmt.Errorf("Error retrieving node: %v", err)
	}
	return node.Labels, nil
}
