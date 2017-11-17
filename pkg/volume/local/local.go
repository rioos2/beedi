/* Copyright (c) 2017 RioCorp Inc. */

package local

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	utilstrings "gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/util"
	"gitlab.com/rioos/beedi/pkg/volume/validation"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// This is the primary entrypoint for volume plugins.
func ProbeVolumePlugins() []volume.VolumePlugin {
	return []volume.VolumePlugin{&localVolumePlugin{}}
}

type localVolumePlugin struct {
	host volume.VolumeHost
}

var _ volume.VolumePlugin = &localVolumePlugin{}
var _ volume.PersistentVolumePlugin = &localVolumePlugin{}

const (
	localVolumePluginName = "riocorp.io/local"
	defaultLocalPath      = "/var/lib/rioos/storages/local/default/"
)

func (plugin *localVolumePlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	return nil
}

func (plugin *localVolumePlugin) GetPluginName() string {
	return localVolumePluginName
}

func (plugin *localVolumePlugin) GetVolumeName(spec *volume.Spec) (string, error) {
	// This volume is only supported as a PersistentVolumeSource, so the PV name is unique
	return spec.Name(), nil
}

func (plugin *localVolumePlugin) CanSupport(spec *volume.Spec) bool {
	// This volume is only supported as a PersistentVolumeSource
	return (spec.PersistentVolume != nil && spec.PersistentVolume.Spec.Local != nil)
}

func (plugin *localVolumePlugin) RequiresRemount() bool {
	return false
}

func (plugin *localVolumePlugin) SupportsMountOption() bool {
	return false
}

func (plugin *localVolumePlugin) SupportsBulkVolumeVerification() bool {
	return false
}

func (plugin *localVolumePlugin) GetAccessModes() []v1.PersistentVolumeAccessMode {
	// The current meaning of AccessMode is how many nodes can attach to it, not how many pods can mount it
	return []v1.PersistentVolumeAccessMode{
		v1.ReadWriteOnce,
	}
}

func getVolumeSource(spec *volume.Spec) (*v1.LocalVolumeSource, bool, error) {
	if spec.PersistentVolume != nil && spec.PersistentVolume.Spec.Local != nil {
		return spec.PersistentVolume.Spec.Local, spec.ReadOnly, nil
	}

	return nil, false, fmt.Errorf("Spec does not reference a Local volume type")
}

func (plugin *localVolumePlugin) NewMounter(spec *volume.Spec, pod *v1.Pod, _ volume.VolumeOptions) (volume.Mounter, error) {
	volumeSource, readOnly, err := getVolumeSource(spec)
	if err != nil {
		return nil, err
	}

	return &localVolumeMounter{
		localVolume: &localVolume{
			podUID:     pod.UID,
			volName:    spec.Name(),
			mounter:    plugin.host.GetMounter(),
			plugin:     plugin,
			globalPath: volumeSource.Path,
		},
		readOnly: readOnly,
	}, nil

}

func (plugin *localVolumePlugin) NewUnmounter(volName string, podUID types.UID) (volume.Unmounter, error) {
	return &localVolumeUnmounter{
		localVolume: &localVolume{
			podUID:  podUID,
			volName: volName,
			mounter: plugin.host.GetMounter(),
			plugin:  plugin,
		},
	}, nil
}

// TODO: check if no path and no topology constraints are ok
func (plugin *localVolumePlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	localVolume := &v1.PersistentVolume{
		ObjectMeta: metav1.ObjectMeta{
			Name: volumeName,
		},
		Spec: v1.PersistentVolumeSpec{
			PersistentVolumeSource: v1.PersistentVolumeSource{
				Local: &v1.LocalVolumeSource{
					Path: "",
				},
			},
		},
	}
	return volume.NewSpecFromPersistentVolume(localVolume, false), nil
}

// Local volumes represent a local directory on a node.
// The directory at the globalPath will be bind-mounted to the pod's directory
type localVolume struct {
	volName string
	podUID  types.UID
	// Global path to the volume
	globalPath string
	// Mounter interface that provides system calls to mount the global path to the pod local path.
	mounter mount.Interface
	plugin  *localVolumePlugin
	// TODO: add metrics
	volume.MetricsNil
}

func (l *localVolume) GetPath() string {
	return l.plugin.host.GetPodVolumeDir(l.podUID, utilstrings.EscapeQualifiedNameForDisk(localVolumePluginName), l.volName)
}

type localVolumeMounter struct {
	*localVolume
	readOnly bool
}

var _ volume.Mounter = &localVolumeMounter{}

func (m *localVolumeMounter) GetAttributes() volume.Attributes {
	return volume.Attributes{
		ReadOnly:        m.readOnly,
		Managed:         !m.readOnly,
		SupportsSELinux: true,
	}
}

// CanMount checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (m *localVolumeMounter) CanMount() error {
	return nil
}

// SetUp bind mounts the directory to the volume path
func (m *localVolumeMounter) SetUp(fsGroup *int64) error {
	fmt.Println("setup getpath **** : ", m.GetPath())
	return m.SetUpAt(m.GetPath(), fsGroup)
}

// SetUpAt bind mounts the directory to the volume path and sets up volume ownership
func (m *localVolumeMounter) SetUpAt(dir string, fsGroup *int64) error {
	if m.globalPath == "" {
		err := fmt.Errorf("LocalVolume volume %q path is empty", m.volName)
		return err
	}

	fmt.Println("m.globalPath   :", m.globalPath)

	err := validation.ValidatePathNoBacksteps(m.globalPath)
	if err != nil {
		return fmt.Errorf("invalid path: %s %v", m.globalPath, err)
	}

	notMnt, err := m.mounter.IsLikelyNotMountPoint(dir)
	glog.V(4).Infof("LocalVolume mount setup: PodDir(%s) VolDir(%s) Mounted(%t) Error(%v), ReadOnly(%t)", dir, m.globalPath, !notMnt, err, m.readOnly)
	if err != nil && !os.IsNotExist(err) {
		glog.Errorf("cannot validate mount point: %s %v", dir, err)
		return err
	}
	if !notMnt {
		return nil
	}

	if err := os.MkdirAll(dir, 0750); err != nil {
		glog.Errorf("mkdir failed on disk %s (%v)", dir, err)
		return err
	}

	// Perform a bind mount to the full path to allow duplicate mounts of the same volume.
	options := []string{"bind"}
	if m.readOnly {
		options = append(options, "ro")
	}

	glog.V(4).Infof("attempting to mount %s", dir)
	err = m.mounter.Mount(m.globalPath, dir, "", options)
	if err != nil {
		glog.Errorf("Mount of volume %s failed: %v", dir, err)
		notMnt, mntErr := m.mounter.IsLikelyNotMountPoint(dir)
		if mntErr != nil {
			glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
			return err
		}
		if !notMnt {
			if mntErr = m.mounter.Unmount(dir); mntErr != nil {
				glog.Errorf("Failed to unmount: %v", mntErr)
				return err
			}
			notMnt, mntErr = m.mounter.IsLikelyNotMountPoint(dir)
			if mntErr != nil {
				glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
				return err
			}
			if !notMnt {
				// This is very odd, we don't expect it.  We'll try again next sync loop.
				glog.Errorf("%s is still mounted, despite call to unmount().  Will try again next sync loop.", dir)
				return err
			}
		}
		os.Remove(dir)
		return err
	}

	if !m.readOnly {
		// TODO: how to prevent multiple mounts with conflicting fsGroup?
		return volume.SetVolumeOwnership(m, fsGroup)
	}
	return nil
}

type localVolumeUnmounter struct {
	*localVolume
}

var _ volume.Unmounter = &localVolumeUnmounter{}

// TearDown unmounts the bind mount
func (u *localVolumeUnmounter) TearDown() error {
	return u.TearDownAt(u.GetPath())
}

// TearDownAt unmounts the bind mount
func (u *localVolumeUnmounter) TearDownAt(dir string) error {
	glog.V(4).Infof("Unmounting volume %q at path %q\n", u.volName, dir)
	return util.UnmountPath(dir, u.mounter)
}

//** RioOS ** have to find common linux check command */
// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *localVolumePlugin) CanSupportServer() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		out, err := exe.Command("df", "-h", defaultLocalPath).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("failed to find size %v", err)
			return false
		}
		size := parseSize(strings.Split(string(out), "\n"))
		fmt.Println(size)
	}
	return true
}

func parseSize(lines []string) string {
	for _, line := range lines {
		if strings.Contains(line, "/dev/") {
			chunks := strings.Fields(line)
			if len(chunks) > 4 {
				return chunks[3]
			}
		}
	}
	return ""
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *localVolumePlugin) CanSupportClient() bool {
	return true
}

func (plugin *localVolumePlugin) NewConnector(spec *volume.Spec) (volume.Connector, error) {
	return plugin.newConnectorInternal(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *localVolumePlugin) newConnectorInternal(spec *volume.Spec, mounter mount.Interface, cloner clone.Interface) (volume.Connector, error) {
	// source, readOnly, err := getStorageSource(spec)
	// if err != nil {
	// 	return nil, err
	// }

	return &localVolumeMounter{
		localVolume: &localVolume{
			globalPath: defaultLocalPath,
		},
		readOnly: false,
	}, nil
}

func (n *localVolumeMounter) Connect() (bool, error) {
	// a := int64(0)
	// err := n.SetUpAt(n.exportPath+"/"+n.poolId+"/", &a)
	// if err != nil {
	// 	return false, err
	// }
	return false, fmt.Errorf("not yet implemented")
}

func (n *localVolumeMounter) GrandAccess(hostIPs []string) error {
	// access := fmt.Sprintf("%s  %s(%s)", n.exportPath, hostIP, LinuxPermissionString)
	// switch runtime.GOOS {
	// case "linux":
	// 	if err := appendStringToFile(LinuxExportsFile, access); err != nil {
	// 		glog.V(4).Infof("failed write file (%s) nfs-server %v ", LinuxExportsFile, err)
	// 		return fmt.Errorf("failed write file (%s) nfs-server %v ", LinuxExportsFile, err)
	// 	}
	// case "darwin":
	// 	if err := appendStringToFile(DarwinExportsFile, access); err != nil {
	// 		glog.V(4).Infof("failed write file (%s) nfs-server %v ", LinuxExportsFile, err)
	// 		return fmt.Errorf("failed write file (%s) nfs-server %v ", DarwinExportsFile, err)
	// 	}
	// }
	// return n.restart()
	return fmt.Errorf("not yet implemented")
}

// checks storage connector status
func (c *localVolumePlugin) State() (bool, string) {
	return true, "active ok"
}

// checks storage pool status
func (c *localVolumeMounter) HealthState() (bool, string) {
	return true, "pool connection ok"
}

func (n *localVolumeMounter) Clone(image, vmdisk, id string) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}

func (n *localVolumeMounter) IsExist(source string) error {
	return fmt.Errorf("not yet implemented")
}

func (n *localVolumeMounter) DiskCluster() error {
	return fmt.Errorf("not yet implemented")
}
