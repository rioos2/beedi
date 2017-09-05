/*
Copyright 2016 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package nodelet

import (
	"fmt"
	"net"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/configmap"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/secret"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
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

func (kvh *nodeletVolumeHost) GetPodVolumeDir(podUID types.UID, pluginName string, volumeName string) string {
	return kvh.nodelet.getPodVolumeDir(podUID, pluginName, volumeName)
}

func (kvh *nodeletVolumeHost) GetPodPluginDir(podUID types.UID, pluginName string) string {
	return kvh.nodelet.getPodPluginDir(podUID, pluginName)
}

func (kvh *nodeletVolumeHost) GetKubeClient() clientset.Interface {
	return kvh.nodelet.kubeClient
}

func (kvh *nodeletVolumeHost) NewWrapperMounter(
	volName string,
	spec volume.Spec,
	pod *v1.Pod,
	opts volume.VolumeOptions) (volume.Mounter, error) {
	// The name of wrapper volume is set to "wrapped_{wrapped_volume_name}"
	wrapperVolumeName := "wrapped_" + volName
	if spec.Volume != nil {
		spec.Volume.Name = wrapperVolumeName
	}

	return kvh.nodelet.newVolumeMounterFromPlugins(&spec, pod, opts)
}

func (kvh *nodeletVolumeHost) NewWrapperUnmounter(volName string, spec volume.Spec, podUID types.UID) (volume.Unmounter, error) {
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
