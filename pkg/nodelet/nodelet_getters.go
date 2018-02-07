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
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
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
func (kl *Nodelet) getRootDir() string {
	return kl.rootDirectory
}

// getPodsDir returns the full path to the directory under which pod
// directories are created.
func (kl *Nodelet) getPodsDir() string {
	//return filepath.Join(kl.getRootDir(), options.DefaultNodeletPodsDirName)
	return filepath.Join(kl.getRootDir(), "")
}

// getPluginsDir returns the full path to the directory under which plugin
// directories are created.  Plugins can use these directories for data that
// they need to persist.  Plugins should create subdirectories under this named
// after their own names.
func (kl *Nodelet) getPluginsDir() string {
	return filepath.Join(kl.getRootDir(), options.DefaultNodeletPluginsDirName)
}

// getPluginDir returns a data directory name for a given plugin name.
// Plugins can use these directories to store data that they need to persist.
// For per-pod plugin data, see getPodPluginDir.
func (kl *Nodelet) getPluginDir(pluginName string) string {
	return filepath.Join(kl.getPluginsDir(), pluginName)
}

// GetPodDir returns the full path to the per-pod data directory for the
// specified pod. This directory may not exist if the pod does not exist.
func (kl *Nodelet) GetPodDir(podUID string) string {
	return kl.getPodDir(podUID)
}

// getPodDir returns the full path to the per-pod directory for the pod with
// the given UID.
func (kl *Nodelet) getPodDir(podUID string) string {
	// Backwards compat.  The "old" stuff should be removed before 1.0
	// release.  The thinking here is this:
	//     !old && !new = use new
	//     !old && new  = use new
	//     old && !new  = use old
	//     old && new   = use new (but warn)
	oldPath := filepath.Join(kl.getRootDir(), string(podUID))
	oldExists := dirExists(oldPath)
	newPath := filepath.Join(kl.getPodsDir(), string(podUID))
	newExists := dirExists(newPath)
	if oldExists && !newExists {
		return oldPath
	}
	if oldExists {
		glog.Warningf("Data dir for pod %q exists in both old and new form, using new", podUID)
	}
	return newPath
}

// getPodVolumesDir returns the full path to the per-pod data directory under
// which volumes are created for the specified pod.  This directory may not
// exist if the pod does not exist.
func (kl *Nodelet) getPodVolumesDir(podUID string) string {
	return filepath.Join(kl.getPodDir(podUID), options.DefaultNodeletVolumesDirName)
}

// getPodVolumeDir returns the full path to the directory which represents the
// named volume under the named plugin for specified pod.  This directory may not
// exist if the pod does not exist.
func (kl *Nodelet) getPodVolumeDir(podUID string, pluginName string, volumeName string) string {
	return filepath.Join(kl.getPodVolumesDir(podUID), pluginName, volumeName)
}

// getPodPluginsDir returns the full path to the per-pod data directory under
// which plugins may store data for the specified pod.  This directory may not
// exist if the pod does not exist.
func (kl *Nodelet) getPodPluginsDir(podUID string) string {
	return filepath.Join(kl.getPodDir(podUID), options.DefaultNodeletPluginsDirName)
}

// getPodPluginDir returns a data directory name for a given plugin name for a
// given pod UID.  Plugins can use these directories to store data that they
// need to persist.  For non-per-pod plugin data, see getPluginDir.
func (kl *Nodelet) getPodPluginDir(podUID string, pluginName string) string {
	return filepath.Join(kl.getPodPluginsDir(podUID), pluginName)
}

// getPodContainerDir returns the full path to the per-pod data directory under
// which container data is held for the specified pod.  This directory may not
// exist if the pod or container does not exist.
func (kl *Nodelet) getPodContainerDir(podUID string, ctrName string) string {
	// Backwards compat.  The "old" stuff should be removed before 1.0
	// release.  The thinking here is this:
	//     !old && !new = use new
	//     !old && new  = use new
	//     old && !new  = use old
	//     old && new   = use new (but warn)
	oldPath := filepath.Join(kl.getPodDir(podUID), ctrName)
	oldExists := dirExists(oldPath)
	newPath := filepath.Join(kl.getPodDir(podUID), options.DefaultNodeletContainersDirName, ctrName)
	newExists := dirExists(newPath)
	if oldExists && !newExists {
		return oldPath
	}
	if oldExists {
		glog.Warningf("Data dir for pod %q, container %q exists in both old and new form, using new", podUID, ctrName)
	}
	return newPath
}

// GetPods returns all pods bound to the nodelet and their spec, and the mirror
// pods.
func (kl *Nodelet) GetPods() []*v1.Pod {
	return []*v1.Pod{} // kl.assemblyManager.GetPods()
}

// GetRunningPods returns all pods running on nodelet from looking at the
// container runtime cache. This function converts riocontainer.Pod to
// v1.Pod, so only the fields that exist in both riocontainer.Pod and
// v1.Pod are considered meaningful.
func (kl *Nodelet) GetRunningPods() ([]*v1.Pod, error) {
	pods, err := kl.runtimeCache.GetPods()
	if err != nil {
		return nil, err
	}

	apiPods := make([]*v1.Pod, 0, len(pods))
	for _, pod := range pods {
		apiPods = append(apiPods, pod.ToAPIPod())
	}
	return apiPods, nil
}

// GetPodByFullName gets the pod with the given 'full' name, which
// incorporates the namespace as well as whether the pod was found.
func (kl *Nodelet) GetPodByFullName(podFullName string) (*v1.Pod, bool) {
	return &v1.Pod{}, false // kl.assemblyManager.GetPodByFullName(podFullName)
}

// GetPodByName provides the first pod that matches namespace and name, as well
// as whether the pod was found.
func (kl *Nodelet) GetPodByName(namespace, name string) (*v1.Pod, bool) {
	return &v1.Pod{}, false // kl.assemblyManager.GetPodByName(namespace, name)
}

// GetHostname Returns the hostname as the nodelet sees it.
func (kl *Nodelet) GetHostname() string {
	return kl.hostname
}

// GetRuntime returns the current Runtime implementation in use by the nodelet. This func
// is exported to simplify integration with third party nodelet extensions (e.g. rioos-mesos).
func (kl *Nodelet) GetRuntime() riocontainer.Runtime {
	return kl.runtime[rioruntime.CONTAINER]
}

// GetNode returns the node info for the configured node name of this Nodelet.
func (kl *Nodelet) GetNode() (*v1.Node, error) {
	if kl.standaloneMode {
		return kl.initialNode()
	}
	// return kl.nodeInfo.GetNodeInfo(string(kl.nodeName))
	return kl.getNode()
}

// GetNode returns the node info for the configured node name of this Nodelet.
func (kl *Nodelet) getNode() (*v1.Node, error) {
	return kl.aranClient.Core().Nodes().Get(kl.apiGeneratedId, metav1.GetOptions{})
}

// getNodeAnyWay() must return a *v1.Node which is required by RunGeneralPredicates().
// The *v1.Node is obtained as follows:
// Return nodelet's nodeInfo for this node, except on error or if in standalone mode,
// in which case return a manufactured nodeInfo representing a node with no pods,
// zero capacity, and the default labels.
func (kl *Nodelet) getNodeAnyWay() (*v1.Node, error) {
	if !kl.standaloneMode {
		/* Megam:RiooS */
		if n, err := kl.getNode(); err == nil { // kl.nodeInfo.GetNodeInfo(string(kl.nodeName))
			return n, nil
		}
	}
	return kl.initialNode()
}

// GetNodeConfig returns the container manager node config.
func (kl *Nodelet) GetNodeConfig() cm.NodeConfig {
	return kl.containerManager.GetNodeConfig()
}

// Returns host IP or nil in case of error.
func (kl *Nodelet) GetHostIP() (net.IP, error) {
	node, err := kl.GetNode()
	if err != nil {
		return nil, fmt.Errorf("cannot get node: %v", err)
	}
	return nodeutil.GetNodeHostIP(node)
}

// getHostIPAnyway attempts to return the host IP from nodelet's nodeInfo, or
// the initialNode.
func (kl *Nodelet) getHostIPAnyWay() (net.IP, error) {
	node, err := kl.getNodeAnyWay()
	if err != nil {
		return nil, err
	}
	return nodeutil.GetNodeHostIP(node)
}

// GetExtraSupplementalGroupsForPod returns a list of the extra
// supplemental groups for the Pod. These extra supplemental groups come
// from annotations on persistent volumes that the pod depends on.
func (kl *Nodelet) GetExtraSupplementalGroupsForPod(pod *v1.Pod) []int64 {
	return []int64{} //kl.volumeManager.GetExtraSupplementalGroupsForPod(pod)
}

// getPodVolumePathListFromDisk returns a list of the volume paths by reading the
// volume directories for the given pod from the disk.
func (kl *Nodelet) getPodVolumePathListFromDisk(podUID string) ([]string, error) {
	volumes := []string{}
	podVolDir := kl.getPodVolumesDir(podUID)

	if pathExists, pathErr := volumeutil.PathExists(podVolDir); pathErr != nil {
		return volumes, fmt.Errorf("Error checking if path %q exists: %v", podVolDir, pathErr)
	} else if !pathExists {
		glog.Warningf("Warning: path %q does not exist: %q", podVolDir)
		return volumes, nil
	}

	volumePluginDirs, err := ioutil.ReadDir(podVolDir)
	if err != nil {
		glog.Errorf("Could not read directory %s: %v", podVolDir, err)
		return volumes, err
	}
	for _, volumePluginDir := range volumePluginDirs {
		volumePluginName := volumePluginDir.Name()
		volumePluginPath := filepath.Join(podVolDir, volumePluginName)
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
