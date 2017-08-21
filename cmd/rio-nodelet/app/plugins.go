/*
Copyright 2014 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package app
/*
// This file exists to force the desired plugin implementations to be linked.
import (
	// Credential providers
	_ "gitlab.com/rioos/beedi/pkg/credentialprovider/aws"
	_ "gitlab.com/rioos/beedi/pkg/credentialprovider/azure"
	_ "gitlab.com/rioos/beedi/pkg/credentialprovider/gcp"
	_ "gitlab.com/rioos/beedi/pkg/credentialprovider/rancher"
	// Network plugins
	"gitlab.com/rioos/beedi/pkg/kubelet/network"
	"gitlab.com/rioos/beedi/pkg/kubelet/network/cni"
	"gitlab.com/rioos/beedi/pkg/kubelet/network/kubenet"
	// Volume plugins
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/aws_ebs"
	"gitlab.com/rioos/beedi/pkg/volume/azure_dd"
	"gitlab.com/rioos/beedi/pkg/volume/azure_file"
	"gitlab.com/rioos/beedi/pkg/volume/cephfs"
	"gitlab.com/rioos/beedi/pkg/volume/cinder"
	"gitlab.com/rioos/beedi/pkg/volume/configmap"
	"gitlab.com/rioos/beedi/pkg/volume/downwardapi"
	"gitlab.com/rioos/beedi/pkg/volume/empty_dir"
	"gitlab.com/rioos/beedi/pkg/volume/fc"
	"gitlab.com/rioos/beedi/pkg/volume/flexvolume"
	"gitlab.com/rioos/beedi/pkg/volume/flocker"
	"gitlab.com/rioos/beedi/pkg/volume/gce_pd"
	"gitlab.com/rioos/beedi/pkg/volume/git_repo"
	"gitlab.com/rioos/beedi/pkg/volume/glusterfs"
	"gitlab.com/rioos/beedi/pkg/volume/host_path"
	"gitlab.com/rioos/beedi/pkg/volume/iscsi"
	"gitlab.com/rioos/beedi/pkg/volume/local"
	"gitlab.com/rioos/beedi/pkg/volume/nfs"
	"gitlab.com/rioos/beedi/pkg/volume/photon_pd"
	"gitlab.com/rioos/beedi/pkg/volume/portworx"
	"gitlab.com/rioos/beedi/pkg/volume/projected"
	"gitlab.com/rioos/beedi/pkg/volume/quobyte"
	"gitlab.com/rioos/beedi/pkg/volume/rbd"
	"gitlab.com/rioos/beedi/pkg/volume/scaleio"
	"gitlab.com/rioos/beedi/pkg/volume/secret"
	"gitlab.com/rioos/beedi/pkg/volume/storageos"
	"gitlab.com/rioos/beedi/pkg/volume/vsphere_volume"
	// Cloud providers
	_ "gitlab.com/rioos/beedi/pkg/cloudprovider/providers"
)

// ProbeVolumePlugins collects all volume plugins into an easy to use list.
// PluginDir specifies the directory to search for additional third party
// volume plugins.
func ProbeVolumePlugins(pluginDir string) []volume.VolumePlugin {
	allPlugins := []volume.VolumePlugin{}

	// The list of plugins to probe is decided by the kubelet binary, not
	// by dynamic linking or other "magic".  Plugins will be analyzed and
	// initialized later.
	//
	// Kubelet does not currently need to configure volume plugins.
	// If/when it does, see kube-controller-manager/app/plugins.go for example of using volume.VolumeConfig
	allPlugins = append(allPlugins, aws_ebs.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, empty_dir.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, gce_pd.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, git_repo.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, host_path.ProbeVolumePlugins(volume.VolumeConfig{})...)
	allPlugins = append(allPlugins, nfs.ProbeVolumePlugins(volume.VolumeConfig{})...)
	allPlugins = append(allPlugins, secret.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, iscsi.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, glusterfs.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, rbd.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, cinder.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, quobyte.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, cephfs.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, downwardapi.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, fc.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, flocker.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, flexvolume.ProbeVolumePlugins(pluginDir)...)
	allPlugins = append(allPlugins, azure_file.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, configmap.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, vsphere_volume.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, azure_dd.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, photon_pd.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, projected.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, portworx.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, scaleio.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, local.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, storageos.ProbeVolumePlugins()...)
	return allPlugins
}

// ProbeNetworkPlugins collects all compiled-in plugins
func ProbeNetworkPlugins(pluginDir, cniConfDir, cniBinDir string) []network.NetworkPlugin {
	allPlugins := []network.NetworkPlugin{}

	// for backwards-compat, allow pluginDir as a source of CNI config files
	if cniConfDir == "" {
		cniConfDir = pluginDir
	}

	binDir := cniBinDir
	if binDir == "" {
		binDir = pluginDir
	}
	// for each existing plugin, add to the list
	allPlugins = append(allPlugins, cni.ProbeNetworkPlugins(cniConfDir, binDir)...)
	allPlugins = append(allPlugins, kubenet.NewPlugin(binDir))

	return allPlugins
}*/
