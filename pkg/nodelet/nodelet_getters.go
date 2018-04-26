/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	"fmt"
	"io/ioutil"
	"net"
	"path/filepath"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/cm"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util"
	nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
	volumeutil "gitlab.com/rioos/beedi/pkg/volume/util"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// getRootDir returns the full path to the directory under which nodelet can
// store data.  These functions are useful to pass interfaces to other modules
// that may need to know where to write data without getting a whole nodelet
// instance.
func (nl *Nodelet) getRootDir() string {
	return nl.rootDirectory
}

// getAssemblysDir returns the full path to the directory under which assembly
// directories are created.
func (nl *Nodelet) getAssemblysDir() string {
	return filepath.Join(nl.getRootDir(), options.DefaultNodeletAssemblysDirName)
}

// getPluginsDir returns the full path to the directory under which plugin
// directories are created.  Plugins can use these directories for data that
// they need to persist.  Plugins should create subdirectories under this named
// after their own names.
func (nl *Nodelet) getPluginsDir() string {
	return filepath.Join(nl.getRootDir(), options.DefaultNodeletPluginsDirName)
}

// getPluginDir returns a data directory name for a given plugin name.
// Plugins can use these directories to store data that they need to persist.
// For per-assembly plugin data, see getAssemblyPluginDir.
func (nl *Nodelet) getPluginDir(pluginName string) string {
	return filepath.Join(nl.getPluginsDir(), pluginName)
}

// GetAssemblyDir returns the full path to the per-assembly data directory for the
// specified assembly. This directory may not exist if the assembly does not exist.
func (nl *Nodelet) GetAssemblyDir(assemblyUID string) string {
	return nl.getAssemblyDir(assemblyUID)
}

// getAssemblyDir returns the full path to the per-assembly directory for the assembly with
// the given UID.
func (nl *Nodelet) getAssemblyDir(assemblyUID string) string {
	// Backwards compat.  The "old" stuff should be removed before 1.0
	// release.  The thinking here is this:
	//     !old && !new = use new
	//     !old && new  = use new
	//     old && !new  = use old
	//     old && new   = use new (but warn)
	oldPath := filepath.Join(nl.getRootDir(), string(assemblyUID))
	oldExists := dirExists(oldPath)
	newPath := filepath.Join(nl.getAssemblysDir(), string(assemblyUID))
	newExists := dirExists(newPath)
	if oldExists && !newExists {
		return oldPath
	}
	if oldExists {
		glog.Warningf("Data dir for assembly %q exists in both old and new form, using new", assemblyUID)
	}
	return newPath
}

// getAssemblyVolumesDir returns the full path to the per-assembly data directory under
// which volumes are created for the specified assembly.  This directory may not
// exist if the assembly does not exist.
func (nl *Nodelet) getAssemblyVolumesDir(assemblyUID string) string {
	return filepath.Join(nl.getAssemblyDir(assemblyUID), options.DefaultNodeletVolumesDirName)
}

// getAssemblyVolumeDir returns the full path to the directory which represents the
// named volume under the named plugin for specified assembly.  This directory may not
// exist if the assembly does not exist.
func (nl *Nodelet) getAssemblyVolumeDir(assemblyUID string, pluginName string, volumeName string) string {
	return filepath.Join(nl.getAssemblyVolumesDir(assemblyUID), pluginName, volumeName)
}

// getAssemblyPluginsDir returns the full path to the per-assembly data directory under
// which plugins may store data for the specified assembly.  This directory may not
// exist if the assembly does not exist.
func (nl *Nodelet) getAssemblyPluginsDir(assemblyUID string) string {
	return filepath.Join(nl.getAssemblyDir(assemblyUID), options.DefaultNodeletPluginsDirName)
}

// getAssemblyPluginDir returns a data directory name for a given plugin name for a
// given assembly UID.  Plugins can use these directories to store data that they
// need to persist.  For non-per-assembly plugin data, see getPluginDir.
func (nl *Nodelet) getAssemblyPluginDir(assemblyUID string, pluginName string) string {
	return filepath.Join(nl.getAssemblyPluginsDir(assemblyUID), pluginName)
}

// getAssemblyContainerDir returns the full path to the per-assembly data directory under
// which container data is held for the specified assembly.  This directory may not
// exist if the assembly or container does not exist.
func (nl *Nodelet) getAssemblyContainerDir(assemblyUID string, ctrName string) string {
	// Backwards compat.  The "old" stuff should be removed before 1.0
	// release.  The thinking here is this:
	//     !old && !new = use new
	//     !old && new  = use new
	//     old && !new  = use old
	//     old && new   = use new (but warn)
	oldPath := filepath.Join(nl.getAssemblyDir(assemblyUID), ctrName)
	oldExists := dirExists(oldPath)
	newPath := filepath.Join(nl.getAssemblyDir(assemblyUID), options.DefaultNodeletContainersDirName, ctrName)
	newExists := dirExists(newPath)
	if oldExists && !newExists {
		return oldPath
	}
	if oldExists {
		glog.Warningf("Data dir for assembly %q, container %q exists in both old and new form, using new", assemblyUID, ctrName)
	}
	return newPath
}

// GetAssemblys returns all assemblys bound to the nodelet and their spec, and the mirror
// assemblys.
func (nl *Nodelet) GetAssemblys() []*v1.Assembly {
	return nl.assemblyManager.GetAssemblys()
}

// GetRunningAssemblys returns all assemblys running on nodelet from looking at the
// container runtime cache. This function converts riocontainer.Assembly to
// v1.Assembly, so only the fields that exist in both riocontainer.Assembly and
// v1.Assembly are considered meaningful.
func (nl *Nodelet) GetRunningAssemblys() ([]*v1.Assembly, error) {
	// TODO: nodelet server runtime Getters have to implement
	assemblys := make([]*rioruntime.Assembly, 0)
	// assemblys, err := nl.runtimeCache.GetAssemblys()
	// if err != nil {
	// 	return nil, err
	// }

	apiAssemblys := make([]*v1.Assembly, 0, len(assemblys))
	for _, assembly := range assemblys {
		apiAssemblys = append(apiAssemblys, assembly.ToAPIAssembly())
	}
	return apiAssemblys, nil
}

// GetAssemblyByFullName gets the assembly with the given 'full' name, which
// incorporates the namespace as well as whether the assembly was found.
func (nl *Nodelet) GetAssemblyByFullName(assemblyFullName string) (*v1.Assembly, bool) {
	return nl.assemblyManager.GetAssemblyByFullName(assemblyFullName)
}

// GetAssemblyByName provides the first assembly that matches namespace and name, as well
// as whether the assembly was found.
func (nl *Nodelet) GetAssemblyByName(account, assemblyId string) (*v1.Assembly, bool) {
	var allAssemblys []*rioruntime.Assembly
	for runtimeName, runtime := range nl.runtimes {
		if assemblys, err := runtime.GetAssemblys(true); err == nil {
			allAssemblys = append(allAssemblys, assemblys...)
		} else {
			glog.Warningf("Failed to get assemblys from runtime (%s) server err :%v", runtimeName, err)
		}
	}
	for _, assembly := range allAssemblys {
		if assembly.ID == assemblyId && assembly.Account == account {
			return assembly.ToAPIAssembly(), true
		}
	}
	// TODO: FIX: enable status manager and assembly manager
	// return nl.assemblyManager.GetAssemblyByName(namespace, name)
	return nil, false
}

// GetHostname Returns the hostname as the nodelet sees it.
func (nl *Nodelet) GetHostname() string {
	return nl.hostname
}

// GetRuntime returns the current Runtime implementation in use by the nodelet. This func
// is exported to simplify integration with third party nodelet extensions (e.g. rioos-mesos).
func (nl *Nodelet) GetRuntime() riocontainer.Containers {
	cruntime, _ := nl.GetContainerRuntime()
	return cruntime
}

// GetNode returns the node info for the configured node name of this Nodelet.
func (nl *Nodelet) GetNode() (*v1.Node, error) {
	if nl.standaloneMode {
		return nl.initialNode()
	}
	// return nl.nodeInfo.GetNodeInfo(string(nl.nodeName))
	return nl.getNode()
}

// GetNode returns the node info for the configured node name of this Nodelet.
func (nl *Nodelet) getNode() (*v1.Node, error) {
	return nl.aranClient.Core().Nodes().Get(nl.apiGeneratedId, metav1.GetOptions{})
}

// getNodeAnyWay() must return a *v1.Node which is required by RunGeneralPredicates().
// The *v1.Node is obtained as follows:
// Return nodelet's nodeInfo for this node, except on error or if in standalone mode,
// in which case return a manufactured nodeInfo representing a node with no assemblys,
// zero capacity, and the default labels.
func (nl *Nodelet) getNodeAnyWay() (*v1.Node, error) {
	if !nl.standaloneMode {
		/* Megam:RiooS */
		if n, err := nl.getNode(); err == nil { // nl.nodeInfo.GetNodeInfo(string(nl.nodeName))
			return n, nil
		}
	}
	return nl.initialNode()
}

// GetNodeConfig returns the container manager node config.
func (nl *Nodelet) GetNodeConfig() cm.NodeConfig {
	return nl.containerManager.GetNodeConfig()
}

// Returns host IP or nil in case of error.
func (nl *Nodelet) GetHostIP() (net.IP, error) {
	node, err := nl.GetNode()
	if err != nil {
		return nil, fmt.Errorf("cannot get node: %v", err)
	}
	return nodeutil.GetNodeHostIP(node)
}

// getHostIPAnyway attempts to return the host IP from nodelet's nodeInfo, or
// the initialNode.
func (nl *Nodelet) getHostIPAnyWay() (net.IP, error) {
	node, err := nl.getNodeAnyWay()
	if err != nil {
		return nil, err
	}
	return nodeutil.GetNodeHostIP(node)
}

// GetExtraSupplementalGroupsForAssembly returns a list of the extra
// supplemental groups for the Assembly. These extra supplemental groups come
// from annotations on persistent volumes that the assembly depends on.
func (nl *Nodelet) GetExtraSupplementalGroupsForAssembly(assembly *v1.Assembly) []int64 {
	return []int64{} //nl.volumeManager.GetExtraSupplementalGroupsForAssembly(assembly)
}

// getAssemblyVolumePathListFromDisk returns a list of the volume paths by reading the
// volume directories for the given assembly from the disk.
func (nl *Nodelet) getAssemblyVolumePathListFromDisk(assemblyUID string) ([]string, error) {
	volumes := []string{}
	assemblyVolDir := nl.getAssemblyVolumesDir(assemblyUID)

	if pathExists, pathErr := volumeutil.PathExists(assemblyVolDir); pathErr != nil {
		return volumes, fmt.Errorf("Error checking if path %q exists: %v", assemblyVolDir, pathErr)
	} else if !pathExists {
		glog.Warningf("Warning: path %q does not exist: %q", assemblyVolDir)
		return volumes, nil
	}

	volumePluginDirs, err := ioutil.ReadDir(assemblyVolDir)
	if err != nil {
		glog.Errorf("Could not read directory %s: %v", assemblyVolDir, err)
		return volumes, err
	}
	for _, volumePluginDir := range volumePluginDirs {
		volumePluginName := volumePluginDir.Name()
		volumePluginPath := filepath.Join(assemblyVolDir, volumePluginName)
		volumeDirs, err := util.ReadDirNoStat(volumePluginPath)
		if err != nil {
			return volumes, fmt.Errorf("Could not read directory %s: %v", volumePluginPath, err)
		}
		for _, volumeDir := range volumeDirs {
			volumes = append(volumes, filepath.Join(volumePluginPath, volumeDir))
		}
	}
	return volumes, nil
}
