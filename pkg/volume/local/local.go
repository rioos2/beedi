/* Copyright (c) 2018 Rio Advancement Inc. */

package local

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	pkgutil "gitlab.com/rioos/beedi/pkg/util"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	utildir "gitlab.com/rioos/beedi/pkg/util/dir"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	utilstrings "gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/util"
	"gitlab.com/rioos/beedi/pkg/volume/validation"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"regexp"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

const (
	labelInfo  = "[VOLUME][LOCAL][✔]"
	labelError = "[VOLUME][LOCAL][✘]"
	labelWarn  = "[VOLUME][LOCAL][⚠]"

	dockerDefaultPath = "/var/lib/docker"
)

// This is the primary entrypoint for volume plugins.
func ProbeVolumePlugins(defaultPath string) []volume.VolumePlugin {
	return []volume.VolumePlugin{&localVolumePlugin{
		globalPath:     defaultPath,
		supportServers: []string{"docker", "rkt", "virtlet"},
	}}
}

type localVolumePlugin struct {
	// Global path to the volume
	globalPath     string
	host           volume.VolumeHost
	supportServers []string
}

var _ volume.VolumePlugin = &localVolumePlugin{}
var _ volume.PersistentVolumePlugin = &localVolumePlugin{}

func (plugin *localVolumePlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	return nil
}

func (plugin *localVolumePlugin) GetPluginName() string {
	return v1.LOCAL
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

func (plugin *localVolumePlugin) GetAccessModes() []corev1.PersistentVolumeAccessMode {
	// The current meaning of AccessMode is how many nodes can attach to it, not how many assemblys can mount it
	return []corev1.PersistentVolumeAccessMode{
		corev1.ReadWriteOnce,
	}
}

func getVolumeSource(spec *volume.Spec) (*corev1.LocalVolumeSource, bool, error) {
	if spec.PersistentVolume != nil && spec.PersistentVolume.Spec.Local != nil {
		return spec.PersistentVolume.Spec.Local, spec.ReadOnly, nil
	}

	return nil, false, fmt.Errorf("Spec does not reference a Local volume type")
}

func (plugin *localVolumePlugin) NewMounter(spec *volume.Spec, assembly *corev1.Assembly, _ volume.VolumeOptions) (volume.Mounter, error) {
	// volumeSource, readOnly, err := getVolumeSource(spec)
	// if err != nil {
	// 	return nil, err
	// }

	return &localVolumeMounter{
		localVolume: &localVolume{
			assemblyUID: assembly.UID,
			volName:     spec.Name(),
			mounter:     plugin.host.GetMounter(),
			plugin:      plugin,
			// globalPath: volumeSource.Path,
		},
		readOnly: false,
	}, nil

}

func (plugin *localVolumePlugin) NewUnmounter(volName string, assemblyUID string) (volume.Unmounter, error) {
	return &localVolumeUnmounter{
		localVolume: &localVolume{
			assemblyUID: assemblyUID,
			volName:     volName,
			mounter:     plugin.host.GetMounter(),
			plugin:      plugin,
		},
	}, nil
}

// TODO: check if no path and no topology constraints are ok
func (plugin *localVolumePlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	localVolume := &corev1.PersistentVolume{
		ObjectMeta: metav1.ObjectMeta{
			Name: volumeName,
		},
		Spec: corev1.PersistentVolumeSpec{
			PersistentVolumeSource: corev1.PersistentVolumeSource{
				Local: &corev1.LocalVolumeSource{
					Path: "",
				},
			},
		},
	}
	return volume.NewSpecFromPersistentVolume(localVolume, false), nil
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *localVolumePlugin) CanSupportClient() bool {
	return true
}

func (plugin *localVolumePlugin) NewConnector(spec *volume.Spec) (volume.Connector, error) {
	return plugin.newVolumeMounter(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *localVolumePlugin) NewImageStore(spec *volume.Spec) (volume.ImageStore, error) {
	return plugin.newVolumeMounter(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *localVolumePlugin) newVolumeMounter(spec *volume.Spec, mounter mount.Interface, cloner clone.Interface) (*localVolumeMounter, error) {
	// source, readOnly, err := getStorageSource(spec)
	return &localVolumeMounter{
		localVolume: &localVolume{
			storage:     spec.Storage,
			storagePool: spec.StoragePool,
			plugin:      plugin,
			cloner:      cloner,
			mounter:     mounter,
		},
		poolId:   spec.StoragePool.Id,
		readOnly: false,
	}, nil
}

//** RioOS ** have to find common linux check command */
// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *localVolumePlugin) CanSupportServer() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		out, err := exe.Command("df", "-h", plugin.globalPath).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("%s: Failed to find size %v", labelError, err)
			return false
		}
		size := parseSize(strings.Split(string(out), "\n"))
		fmt.Printf(size)
	}
	return true
}

// Local volumes represent a local directory on a node.
// The directory at the globalPath will be bind-mounted to the assembly's directory
type localVolume struct {
	volName     string
	assemblyUID string
	// Mounter interface that provides system calls to mount the global path to the pool local path.
	mounter mount.Interface
	plugin  *localVolumePlugin

	storage     *v1.Storage
	storagePool *v1.StoragePool
	// Cloner interface that provides system calls to cp / scp  the global path to the pool local path.
	cloner clone.Interface
	// TODO: add metrics
	volume.MetricsNil
}

func (l *localVolume) GetPath() string {
	return l.plugin.host.GetAssemblyVolumeDir(l.assemblyUID, utilstrings.EscapeQualifiedNameForDisk(v1.LOCAL), l.volName)
}

type localVolumeMounter struct {
	*localVolume
	poolId       string
	readOnly     bool
	mountOptions []string
}

var _ volume.Mounter = &localVolumeMounter{}
var _ volume.Connector = &localVolumeMounter{}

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
	return m.SetUpAt(m.GetPath(), fsGroup)
}

// SetUpAt bind mounts the directory to the volume path and sets up volume ownership
func (m *localVolumeMounter) SetUpAt(dir string, fsGroup *int64) error {
	if m.plugin.globalPath == "" {
		err := fmt.Errorf("%s: Volume %q path is empty", labelError, m.volName)
		return err
	}

	err := validation.ValidatePathNoBacksteps(m.plugin.globalPath)
	if err != nil {
		return fmt.Errorf("invalid path: %s %v", m.plugin.globalPath, err)
	}

	notMnt, err := m.mounter.IsLikelyNotMountPoint(dir)
	glog.V(4).Infof("%s: Mount setup: AssemblyDir(%s) VolDir(%s) Mounted(%t) Error(%v), ReadOnly(%t)", labelError, dir, m.plugin.globalPath, !notMnt, err, m.readOnly)
	if err != nil && !os.IsNotExist(err) {
		glog.Errorf("%s: Cannot validate mount point: %s %v", labelError, dir, err)
		return err
	}
	if !notMnt {
		return nil
	}

	if err := os.MkdirAll(dir, 0750); err != nil {
		glog.Errorf("%s: Failed to make directory on disk %s (%v)", labelError, dir, err)
		return err
	}

	// Perform a bind mount to the full path to allow duplicate mounts of the same volume.
	options := []string{"bind"}
	if m.readOnly {
		options = append(options, "ro")
	}

	glog.V(4).Infof("%s: Attempting to mount %s", labelInfo, dir)
	err = m.mounter.Mount(m.plugin.globalPath, dir, "", options)
	if err != nil {
		glog.Errorf("%s: Mount of volume %s failed: %v", labelError, dir, err)
		notMnt, mntErr := m.mounter.IsLikelyNotMountPoint(dir)
		if mntErr != nil {
			glog.Errorf("%s: IsLikelyNotMountPoint check failed: %v", labelError, mntErr)
			return err
		}
		if !notMnt {
			if mntErr = m.mounter.Unmount(dir); mntErr != nil {
				glog.Errorf("%s: Failed to unmount: %v", labelError, mntErr)
				return err
			}
			notMnt, mntErr = m.mounter.IsLikelyNotMountPoint(dir)
			if mntErr != nil {
				glog.Errorf("%s: IsLikelyNotMountPoint check failed: %v", labelError, mntErr)
				return err
			}
			if !notMnt {
				// This is very odd, we don't expect it.  We'll try again next sync loop.
				glog.Errorf("%s: %s is still mounted, despite call to unmount().  Will try again next sync loop.", labelWarn, dir)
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
	glog.V(4).Infof("%s: Unmounting volume %q at path %q\n", labelInfo, u.volName, dir)
	return util.UnmountPath(dir, u.mounter)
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

func (n *localVolumeMounter) Connect() (bool, error) {
	// TODO: it should be based on RioOS binary user permission
	// for now assumed nodelet and storlet run as root
	// so no action need
	return true, nil
}

func (n *localVolumeMounter) DockerRootChange(dockerMigrate bool) error {
	mountPath := filepath.Join(n.plugin.globalPath, n.poolId)
	if dockerMigrate {
		if err := n.dockerMigrate(dockerDefaultPath, filepath.Join(mountPath, "docker")); err != nil {
			return err
		}
	}
	if err := n.doMove(dockerDefaultPath); err != nil {
		return err
	}
	if err := n.dockerSymLink(mountPath, dockerDefaultPath); err != nil {
		return err
	}
	return nil
}

func (n *localVolumeMounter) dockerSymLink(mountPath, dest string) error {
	if err := n.slink(filepath.Join(mountPath, path.Base(dest)), dest); err != nil {
		return err
	}

	return nil
}

func (n *localVolumeMounter) doMove(source string) error {
	uniqueName := pkgutil.UniqueNameWithTime(path.Base(source))
	backupDest := filepath.Join(path.Dir(source), uniqueName)
	return n.move(source, backupDest)

}

func (n *localVolumeMounter) dockerMigrate(source, dest string) error {
	if err := utildir.CopyMergeDir(source, dest); err != nil {
		return err
	}
	return nil
}

func (n *localVolumeMounter) move(src, dest string) error {
	if err := n.cloner.Move(src, dest); err != nil {
		return err
	}
	return nil
}

func (n *localVolumeMounter) slink(src, dest string) error {
	if err := os.Symlink(src, dest); err != nil {
		return err
	}
	return nil
}

func (n *localVolumeMounter) clone(src, dest string) error {
	if err := n.cloner.Clone(src, dest); err != nil {
		return err
	}
	return nil
}

func (n *localVolumeMounter) Clone(image, id, volCount string) (string, error) {
	dest := n.getDestinationPath(volCount, id)
	dest = dest + filepath.Ext(image)
	if err := n.clone(n.getSourcePath(image), dest); err != nil {
		return "", err
	}
	return dest, nil
}

func (n *localVolumeMounter) Stat(image string) (volume.FileInfo, error) {
	var f volume.FileInfo
	src := n.getSourcePath(image)
	file, err := os.Stat(src)
	if err != nil {
		return f, err
	}
	f.Name = file.Name()
	f.FileSystem = "fs"
	f.Source = src
	f.Size = uint64(file.Size())
	return f, nil
}

func (n *localVolumeMounter) Resize(path, size string) (string, error) {
	exe := exec.New()
	reg := regexp.MustCompile(`\w{0,2}$+|[\s\p{Zs}]`)
	size = reg.ReplaceAllString(size, "")
	if _, err := exe.Command("qemu-img", "resize", path, size).CombinedOutput(); err != nil {
		glog.V(4).Infof("%s: Failed to resize images %s %v", labelError, path, err)
		return "", err
	}
	return path, nil
}

func (n *localVolumeMounter) Remove(source string) error {
	fmt.Printf("%s: Remove source %s ", labelInfo, source)
	return os.RemoveAll(source)
}

func (n *localVolumeMounter) GrandAccess(hostIPs []string) error {
	//TODO:  it should be based on RioOS binary user permission
	// for now assumed nodelet and storlet run as root
	// so no action need
	glog.V(4).Infof("%s: (%s) No operation needed ", labelInfo, n.storage.Id)
	return nil
}

func (n *localVolumeMounter) RemoveAccess(hostIPs []string) error {
	//TODO:  it should be based on RioOS binary user permission
	// for now assumed nodelet and storlet run as root
	// so no action need
	glog.V(4).Infof("%s: (%s) No operation needed ", labelInfo, n.storage.Id)

	return nil
}

// checks storage connector status
func (c *localVolumePlugin) State() (bool, string) {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		_, err := exe.Command("df", "-h", c.globalPath).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("%s: Failed to find size %v", labelError, err)
			return false, err.Error()
		}
	}
	return true, "active ok"
}

// checks storage pool status
func (lvm *localVolumeMounter) HealthState() (bool, string) {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		_, err := exe.Command("df", "-h", filepath.Join(lvm.plugin.globalPath, lvm.poolId)).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("%s: Failed to find size %v", labelError, err)
			return false, err.Error()
		}
	}
	return true, "active ok"
}

func (n *localVolumeMounter) CreateImage(srcPath, srcName string) (string, error) {
	destPath := n.getSourcePath(srcName)
	if err := n.clone(srcPath, destPath); err != nil {
		return "", err
	}
	return destPath, nil
}

func (n *localVolumeMounter) getSourcePath(sourceName string) string {
	return filepath.Join(n.plugin.globalPath, n.poolId, v1.ImagePathSuffix+sourceName)
}

func (n *localVolumeMounter) getDestinationPath(volCount, id string) string {
	exe := exec.New()
	path := filepath.Join(n.plugin.globalPath, n.poolId, v1.VmPathSuffix+id)
	if _, err := exe.Command("mkdir", "-p", path).CombinedOutput(); err != nil {
		glog.V(4).Infof("%s: Failed create dir (%s) %v", labelWarn, id, err)
		return ""
	}
	return filepath.Join(path, v1.DefaultDiskPrefix+volCount)
}

func (n *localVolumeMounter) IsExist(sourceName string) error {
	srcPath := n.getSourcePath(sourceName)
	_, err := os.Stat(srcPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("%s: storage (%s) doesn't have source file (%s)", labelWarn, n.poolId, srcPath)
	}
	return err
}

func (lvm *localVolumeMounter) filterDisks() []string {
	disks := []string{}
	if lvm.storagePool == nil {
		return disks
	}
	for _, disk := range lvm.storagePool.StorageInfo.Disks {
		if disk.Disk != "" && disk.Mounted == "" {
			disks = append(disks, disk.Disk)
		}
	}
	return disks
}

func (lvm *localVolumeMounter) DiskCluster() error {
	disks := lvm.filterDisks()
	if len(disks) < 1 {
		return fmt.Errorf("%s: No free disk avail in pool", labelError)
	}
	mountPath := filepath.Join(lvm.plugin.globalPath, lvm.poolId)
	notMnt, err := lvm.mounter.IsLikelyNotMountPoint(mountPath)
	if !notMnt {
		glog.V(4).Infof("%s: Mount set up: %s %v %v", labelError, mountPath, !notMnt, err)
		return nil
	}

	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if err := os.MkdirAll(mountPath, 0750); err != nil {
		return err
	}

	for _, dir := range lvm.plugin.supportServers {
		if err := os.Mkdir(filepath.Join(mountPath, dir), 0750); err != nil {
			return err
		}
	}

	// TODO: find a solution to local/nfs multiple disk cluster into single directory
	source := fmt.Sprintf("%s", disks[0])
	options := []string{}
	err = lvm.mounter.Mount(source, mountPath, "", options)
	if err != nil {
		notMnt, mntErr := lvm.mounter.IsLikelyNotMountPoint(mountPath)
		if mntErr != nil {
			glog.Errorf("%s: IsLikelyNotMountPoint check failed: %v", labelError, mntErr)
			return err
		}
		if !notMnt {
			if mntErr = lvm.mounter.Unmount(mountPath); mntErr != nil {
				glog.Errorf("%s: Failed to unmount: %v", labelError, mntErr)
				return err
			}
			notMnt, mntErr := lvm.mounter.IsLikelyNotMountPoint(mountPath)
			if mntErr != nil {
				glog.Errorf("%s: IsLikelyNotMountPoint check failed: %v", labelError, mntErr)
				return err
			}
			if !notMnt {
				// This is very odd, we don't expect it.  We'll try again next sync loop.
				glog.Errorf("%s: %s is still mounted, despite call to unmount().  Will try again next sync loop.", labelError, mountPath)
				return err
			}
		}
		os.Remove(mountPath)
		return err
	}
	return nil
}
