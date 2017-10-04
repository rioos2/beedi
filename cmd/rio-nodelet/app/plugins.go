/* Copyright (c) 2017 RioCorp Inc.  */

package app

// This file exists to force the desired plugin implementations to be linked.
import (
	// Network plugins
	// Volume plugins
	"gitlab.com/rioos/beedi/pkg/volume"
  "gitlab.com/rioos/beedi/pkg/volume/nfs"
	// "gitlab.com/rioos/beedi/pkg/volume/iscsi"
	// "gitlab.com/rioos/beedi/pkg/volume/local"
	// "gitlab.com/rioos/beedi/pkg/volume/rbd"
	// Cloud providers
	// _ "gitlab.com/rioos/beedi/pkg/cloudprovider/providers"
)

// ProbeVolumePlugins collects all volume plugins into an easy to use list.
// PluginDir specifies the directory to search for additional third party
// volume plugins.
func ProbeVolumePlugins() []volume.VolumePlugin {
	allPlugins := []volume.VolumePlugin{}

	// The list of plugins to probe is decided by the nodelet binary, not
	// by dynamic linking or other "magic".  Plugins will be analyzed and
	// initialized later.
	//
	// Nodelet does not currently need to configure volume plugins.
	// If/when it does, see rio-controller-manager/app/plugins.go for example of using volume.VolumeConfig

	allPlugins = append(allPlugins, nfs.ProbeVolumePlugins(volume.VolumeConfig{})...)
	// allPlugins = append(allPlugins, iscsi.ProbeVolumePlugins()...)
	// allPlugins = append(allPlugins, rbd.ProbeVolumePlugins()...)
	// allPlugins = append(allPlugins, cephfs.ProbeVolumePlugins()...)
	// allPlugins = append(allPlugins, local.ProbeVolumePlugins()...)
	return allPlugins
}

// // ProbeNetworkPlugins collects all compiled-in plugins
// func ProbeNetworkPlugins(pluginDir, cniConfDir, cniBinDir string) []network.NetworkPlugin {
// 	allPlugins := []network.NetworkPlugin{}
//
// 	// for backwards-compat, allow pluginDir as a source of CNI config files
// 	if cniConfDir == "" {
// 		cniConfDir = pluginDir
// 	}
//
// 	binDir := cniBinDir
// 	if binDir == "" {
// 		binDir = pluginDir
// 	}
// 	// for each existing plugin, add to the list
// 	allPlugins = append(allPlugins, cni.ProbeNetworkPlugins(cniConfDir, binDir)...)
// 	allPlugins = append(allPlugins, rionet.NewPlugin(binDir))
//
// 	return allPlugins
// }
