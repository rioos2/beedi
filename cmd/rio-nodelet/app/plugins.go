/* Copyright (c) 2018 Rio Advancement Inc.  */

package app

// This file exists to force the desired plugin implementations to be linked.
import (
	// Network plugins
	// Volume plugins
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/settingmap"
	// "gitlab.com/rioos/beedi/pkg/volume/host_path"
	"gitlab.com/rioos/beedi/pkg/volume/local"
	"gitlab.com/rioos/beedi/pkg/volume/nfs"
	"gitlab.com/rioos/beedi/pkg/volume/rbd"
	_ "gitlab.com/rioos/beedi/rio.io/install/baremetal"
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
	allPlugins = append(allPlugins, local.ProbeVolumePlugins(sv1.DefaultLocalPath)...)
	allPlugins = append(allPlugins, rbd.ProbeVolumePlugins()...)
	allPlugins = append(allPlugins, settingmap.ProbeVolumePlugins()...)
	// allPlugins = append(allPlugins, host_path.ProbeVolumePlugins(volume.VolumeConfig{})...)
	return allPlugins
}

// ProbeBridgePlugins collects all compiled-in plugins
func ProbeBridgePlugins() []bridge.BridgePlugin {
	allPlugins := []bridge.BridgePlugin{}

	// for each existing plugin, add to the list
	allPlugins = append(allPlugins, bridge.ProbeLinuxBridgePlugin())
	allPlugins = append(allPlugins, bridge.ProbeOVSBridgePlugin()) // OpenVSwitch

	return allPlugins
}
