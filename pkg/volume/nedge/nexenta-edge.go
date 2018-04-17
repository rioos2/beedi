/* Copyright (c) 2018 Rio Advancement Inc. */

package nedge

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	pkgutil "gitlab.com/rioos/beedi/pkg/util"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	utildir "gitlab.com/rioos/beedi/pkg/util/dir"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	utilio "gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	utilstrings "gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/util"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// This is the primary entrypoint for volume plugins.
// The volumeConfig arg provides the ability to configure recycler behavior.  It is implemented as a pointer to allow nils.
// The nedgePlugin is used to store the volumeConfig and give it, when needed, to the func that creates NexentaEdge Recyclers.
// Tests that exercise recycling should not use this func but instead use ProbeRecyclablePlugins() to override default behavior.
func ProbeVolumePlugins(volumeConfig volume.VolumeConfig) []volume.VolumePlugin {
	return []volume.VolumePlugin{
		&nedgePlugin{
			host:           nil,
			config:         volumeConfig,
			supportServers: []string{"docker", "rkt", "virtlet"},
		},
	}
}

type nedgePlugin struct {
	host           volume.VolumeHost
	config         volume.VolumeConfig
	supportServers []string
}

var _ volume.VolumePlugin = &nedgePlugin{}

var _ volume.PersistentVolumePlugin = &nedgePlugin{}
var _ volume.RecyclableVolumePlugin = &nedgePlugin{}

var _ volume.ProvisionableStoragePlugin = &nedgePlugin{}

const (
	linuxExportsFile      = "/etc/exports"
	linuxPermissionString = "rw,sync,no_root_squash,subtree_check"
	darwinExportsFile     = "/etc/exports"
	dockerDefaultPath     = "/var/lib/docker"
)

func (plugin *nedgePlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	return nil
}

func (plugin *nedgePlugin) GetPluginName() string {
	return sv1.NexentaEdge
}

func (plugin *nedgePlugin) GetVolumeName(spec *volume.Spec) (string, error) {
	volumeSource, _, err := getVolumeSource(spec)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"%v/%v",
		volumeSource.Server,
		volumeSource.Path), nil
}

func (plugin *nedgePlugin) CanSupport(spec *volume.Spec) bool {
	return (spec.PersistentVolume != nil && spec.PersistentVolume.Spec.NexentaEdge != nil) ||
		(spec.Volume != nil && spec.Volume.NexentaEdge != nil)
}

func (plugin *nedgePlugin) RequiresRemount() bool {
	return false
}

func (plugin *nedgePlugin) SupportsMountOption() bool {
	return true
}

func (plugin *nedgePlugin) SupportsBulkVolumeVerification() bool {
	return false
}

func (plugin *nedgePlugin) GetAccessModes() []v1.PersistentVolumeAccessMode {
	return []v1.PersistentVolumeAccessMode{
		v1.ReadWriteOnce,
		v1.ReadOnlyMany,
		v1.ReadWriteMany,
	}
}

func (plugin *nedgePlugin) NewMounter(spec *volume.Spec, assembly *v1.Assembly, _ volume.VolumeOptions) (volume.Mounter, error) {
	return plugin.newMounterInternal(spec, assembly, plugin.host.GetMounter())
}

func (plugin *nedgePlugin) newMounterInternal(spec *volume.Spec, assembly *v1.Assembly, mounter mount.Interface) (volume.Mounter, error) {
	source, readOnly, err := getVolumeSource(spec)
	if err != nil {
		return nil, err
	}

	return &nexentaEdge{
		nedge: &nedge{
			volName:  spec.Name(),
			mounter:  mounter,
			assembly: assembly,
			plugin:   plugin,
		},
		server:       source.Server,
		exportPath:   source.Path,
		readOnly:     readOnly,
		mountOptions: volume.MountOptionFromSpec(spec),
	}, nil
}

func (plugin *nedgePlugin) newUnmounterInternal(volName string, assemblyUID string, mounter mount.Interface) (volume.Unmounter, error) {
	return &nedgeUnmounter{&nedge{
		volName:  volName,
		mounter:  mounter,
		assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{UID: string(assemblyUID)}},
		plugin:   plugin,
	}}, nil
}

func (plugin *nedgePlugin) NewUnmounter(volName string, assemblyUID string) (volume.Unmounter, error) {
	return plugin.newUnmounterInternal(volName, assemblyUID, plugin.host.GetMounter())
}

// Recycle recycles/scrubs clean an NexentaEdge volume.
// Recycle blocks until the assembly has completed or any error occurs.
func (plugin *nedgePlugin) Recycle(pvName string, spec *volume.Spec, eventRecorder volume.RecycleEventRecorder) error {
	if spec.PersistentVolume == nil || spec.PersistentVolume.Spec.NexentaEdge == nil {
		return fmt.Errorf("spec.PersistentVolumeSource.NexentaEdge is nil")
	}

	assembly := plugin.config.RecyclerAssemblyTemplate
	timeout := volume.CalculateTimeoutForVolume(plugin.config.RecyclerMinimumTimeout, plugin.config.RecyclerTimeoutIncrement, spec.PersistentVolume)
	// overrides
	assembly.Spec.ActiveDeadlineSeconds = &timeout
	assembly.GenerateName = "pv-recycler-nedge-"
	assembly.Spec.Volumes[0].VolumeSource = v1.VolumeSource{
		NexentaEdge: &v1.NexentaEdgeVolumeSource{
			Server: spec.PersistentVolume.Spec.NexentaEdge.Server,
			Path:   spec.PersistentVolume.Spec.NexentaEdge.Path,
		},
	}
	return volume.RecycleVolumeByWatchingAssemblyUntilCompletion(pvName, assembly, plugin.host.GetAranClient(), eventRecorder)
}

func (plugin *nedgePlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	nedgeVolume := &v1.Volume{
		ObjectMeta: metav1.ObjectMeta{Name: volumeName},
		VolumeSource: v1.VolumeSource{
			NexentaEdge: &v1.NexentaEdgeVolumeSource{
				Path: volumeName,
			},
		},
	}
	return volume.NewSpecFromVolume(nedgeVolume), nil
}

//** RioOS ** have to find common linux check command */
// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *nedgePlugin) CanSupportServer() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/usr/bin/nedge").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /usr/bin/nedge is missing : %v", err)
			return false
		}
	}
	return true
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *nedgePlugin) CanSupportClient() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/neadm").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/neadm is missing %v", err)
			return false
		}
		if _, err := exe.Command("/bin/ls", "/sbin/neadm").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/neadm is missing %v", err)
			return false
		}
		return true
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/sbin/neadm").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/neadm is missing %v", err)
			return false
		}
	}
	return true
}

func (plugin *nedgePlugin) NewConnector(spec *volume.Spec) (volume.Connector, error) {
	return plugin.newNexentaEdge(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *nedgePlugin) NewImageStore(spec *volume.Spec) (volume.ImageStore, error) {
	return plugin.newNexentaEdge(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *nedgePlugin) newNexentaEdge(spec *volume.Spec, mounter mount.Interface, cloner clone.Interface) (*nexentaEdge, error) {
	source, readOnly, err := getStorageSource(spec)
	if err != nil {
		return nil, err
	}

	return &nexentaEdge{
		nedge: &nedge{
			volName:     spec.Name(),
			mounter:     mounter,
			cloner:      cloner,
			storage:     spec.Storage,
			storagePool: spec.StoragePool,
			plugin:      plugin,
		},
		poolId:       spec.StoragePool.Id,
		server:       source.Server,
		exportPath:   source.Path,
		readOnly:     readOnly,
		mountOptions: volume.MountOptionFromSpec(spec),
	}, nil
}

// checks storage connector status
func (c *nedgePlugin) State() (bool, string) {
	return true, "active running"
}

// NexentaEdge volumes represent a bare host file or directory mount of an NexentaEdge export.
type nedge struct {
	volName     string
	assembly    *v1.Assembly
	storage     *sv1.Storage
	storagePool *sv1.StoragePool
	mounter     mount.Interface
	cloner      clone.Interface
	plugin      *nedgePlugin
	volume.MetricsNil
}

func (nedgeVolume *nedge) GetPath() string {
	return nedgeVolume.plugin.host.GetAssemblyVolumeDir(nedgeVolume.assembly.UID, utilstrings.EscapeQualifiedNameForDisk(sv1.NexentaEdge), nedgeVolume.volName)
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (n *nexentaEdge) CanMount() error {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/mount.nedge").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount.nedge is missing")
		}
		if _, err := exe.Command("/bin/ls", "/sbin/mount.nedge4").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount.nedge4 is missing")
		}
		return nil
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/sbin/mount_nedge").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount_nedge is missing")
		}
	}
	return nil
}

type nexentaEdge struct {
	*nedge
	poolId       string
	server       string
	exportPath   string
	readOnly     bool
	mountOptions []string
}

var _ volume.Mounter = &nexentaEdge{}
var _ volume.Connector = &nexentaEdge{}

func (n *nexentaEdge) GetAttributes() volume.Attributes {
	return volume.Attributes{
		ReadOnly:        n.readOnly,
		Managed:         false,
		SupportsSELinux: false,
	}
}

// SetUp attaches the disk and bind mounts to the volume path.
func (n *nexentaEdge) SetUp(fsGroup *int64) error {
	return n.SetUpAt(n.GetPath(), fsGroup)
}

func (n *nexentaEdge) SetUpAt(dir string, fsGroup *int64) error {
	notMnt, err := n.mounter.IsLikelyNotMountPoint(dir)
	glog.V(4).Infof("NexentaEdge mount set up: %s %v %v", dir, !notMnt, err)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !notMnt {
		return nil
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	source := fmt.Sprintf("%s:%s", n.server, n.exportPath)
	options := []string{}
	if n.readOnly {
		options = append(options, "ro")
	}
	mountOptions := volume.JoinMountOptions(n.mountOptions, options)
	err = n.mounter.Mount(source, dir, "nedge", mountOptions)
	if err != nil {
		notMnt, mntErr := n.mounter.IsLikelyNotMountPoint(dir)
		if mntErr != nil {
			glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
			return err
		}
		if !notMnt {
			if mntErr = n.mounter.Unmount(dir); mntErr != nil {
				glog.Errorf("Failed to unmount: %v", mntErr)
				return err
			}
			notMnt, mntErr := n.mounter.IsLikelyNotMountPoint(dir)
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
	return nil
}

// mount remote server to local
// nedge server to client connect
func (n *nexentaEdge) Connect() (bool, error) {
	a := int64(0)
	mountPath := filepath.Join(n.exportPath, n.poolId)
	if err := n.SetUpAt(mountPath, &a); err != nil {
		return false, err
	}
	return true, nil
}

func (n *nexentaEdge) DockerRootChange(dockerMigrate bool) error {
	mountPath := filepath.Join(n.exportPath, n.poolId)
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

func (n *nexentaEdge) dockerSymLink(mountPath, dest string) error {
	if err := n.slink(filepath.Join(mountPath, path.Base(dest)), dest); err != nil {
		return err
	}
	return nil
}

func (n *nexentaEdge) doMove(source string) error {
	uniqueName := pkgutil.UniqueNameWithTime(path.Base(source))
	backupDest := filepath.Join(path.Dir(source), uniqueName)
	return n.move(source, backupDest)

}

func (n *nexentaEdge) dockerMigrate(source, dest string) error {
	if err := utildir.CopyMergeDir(source, dest); err != nil {
		return err
	}
	return nil
}

func (n *nexentaEdge) move(src, dest string) error {
	if err := n.cloner.Move(src, dest); err != nil {
		return err
	}
	return nil
}

func (n *nexentaEdge) slink(src, dest string) error {
	if err := os.Symlink(src, dest); err != nil {
		return err
	}
	return nil
}

func (n *nexentaEdge) clone(src, dest string) error {
	if err := n.cloner.Clone(src, dest); err != nil {
		return err
	}
	return nil
}

func (n *nexentaEdge) Clone(imageName, id, volCount string) (string, error) {
	dest := n.getDestinationPath(volCount, id)
	dest = dest + filepath.Ext(imageName)
	if err := n.clone(n.getSourcePath(imageName), dest); err != nil {
		return "", err
	}
	return dest, nil
}

func (n *nexentaEdge) Resize(path, size string) (string, error) {
	exe := exec.New()
	size = strings.Replace(size, " ", "", -1)
	if _, err := exe.Command("qemu-img", "resize", path, size).CombinedOutput(); err != nil {
		glog.V(4).Infof("failed resize images %s %v", path, err)
		return "", err
	}
	return path, nil
}

func (n *nexentaEdge) Remove(source string) error {
	fmt.Printf("remove source %s ", source)
	if ok, _ := exists(source); !ok {
		glog.V(4).Infof("file not exist")
		return nil
	}
	return os.Remove(source)
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return true, err
}

func (ac *nexentaEdge) filterDisks(stgPool *sv1.StoragePool) []string {
	disks := []string{}
	if stgPool == nil {
		return disks
	}
	for _, disk := range stgPool.StorageInfo.Disks {
		// TODO Have to fix user specified mountPath
		if disk.Disk != "" {
			disks = append(disks, disk.Disk)
		}
	}
	return disks
}

func (n *nexentaEdge) CreateImage(srcPath, srcName string) (string, error) {
	destPath := n.getSourcePath(srcName)
	if err := n.clone(srcPath, destPath); err != nil {
		return "", err
	}
	return destPath, nil
}

func (n *nexentaEdge) createSupportDir(mountPath string) error {
	for _, dir := range n.plugin.supportServers {
		path := filepath.Join(mountPath, dir)
		if ok, _ := pkgutil.FileExists(path); !ok {
			if err := os.Mkdir(path, 0750); err != nil {
				return err
			}
		}
	}
	return nil
}

func (n *nexentaEdge) DiskCluster() error {
	disks := n.filterDisks(n.storagePool)
	if len(disks) < 1 {
		return fmt.Errorf("no free disk avail in pool")
	}
	mountPath := filepath.Join(n.exportPath, n.poolId)
	notMnt, err := n.mounter.IsLikelyNotMountPoint(mountPath)
	if !notMnt {
		glog.V(4).Infof("NexentaEdge mount set up: %s %v %v", mountPath, !notMnt, err)
		return nil
	}

	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if err := os.MkdirAll(mountPath, 0750); err != nil {
		return err
	}

	var source string
	if !strings.Contains(disks[0], "dev") {
		source = fmt.Sprintf("/dev/%s", disks[0])
	} else {
		source = disks[0]
	}

	options := []string{}
	err = n.mounter.Mount(source, mountPath, "", options)
	if err != nil {
		notMnt, mntErr := n.mounter.IsLikelyNotMountPoint(mountPath)
		if mntErr != nil {
			glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
			return err
		}
		if !notMnt {
			if mntErr = n.mounter.Unmount(mountPath); mntErr != nil {
				glog.Errorf("Failed to unmount: %v", mntErr)
				return err
			}
			notMnt, mntErr := n.mounter.IsLikelyNotMountPoint(mountPath)
			if mntErr != nil {
				glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
				return err
			}
			if !notMnt {
				// This is very odd, we don't expect it.  We'll try again next sync loop.
				glog.Errorf("%s is still mounted, despite call to unmount().  Will try again next sync loop.", mountPath)
				return err
			}
		}
		os.Remove(mountPath)
		return err
	}

	if err := n.createSupportDir(mountPath); err != nil {
		return err
	}

	return nil
}

func (n *nexentaEdge) restart() error {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("service", "nedge-kernel-server", "restart").CombinedOutput(); err != nil {
			glog.V(4).Infof("service nedge-server restart failed %v", err)
			return fmt.Errorf("service nedge-server restart failed %v ", err)
		}
		return nil
	case "darwin":
		if _, err := exe.Command("service", "nedge", "restart").CombinedOutput(); err != nil {
			glog.V(4).Infof("service nedge-server restart failed %v ", err)
			return fmt.Errorf("service nedge-server restart failed %v ", err)
		}
	}
	return nil
}

func (n *nexentaEdge) GrandAccess(hostIPs []string) error {
	hosts := strings.Join(hostIPs, ",")
	path := filepath.Join(n.exportPath, n.poolId)
	access := fmt.Sprintf("%s  %s(%s)\n", path, hosts, linuxPermissionString)
	switch runtime.GOOS {
	case "linux":
		if err := utilio.AppendStringToFile(linuxExportsFile, access); err != nil {
			glog.V(4).Infof("failed write file (%s) nedge-server %v ", linuxExportsFile, err)
			return fmt.Errorf("failed write file (%s) nedge-server %v ", linuxExportsFile, err)
		}
	case "darwin":
		if err := utilio.AppendStringToFile(darwinExportsFile, access); err != nil {
			glog.V(4).Infof("failed write file (%s) nedge-server %v ", darwinExportsFile, err)
			return fmt.Errorf("failed write file (%s) nedge-server %v ", darwinExportsFile, err)
		}
	}
	return nil
}

func (n *nexentaEdge) RemoveAccess(hostIPs []string) error {
	path := filepath.Join(n.exportPath, n.poolId)
	if err := utilio.RemoveStringFromFile(linuxExportsFile, path); err != nil {
		return err
	}
	if err := n.restart(); err != nil {
		return err
	}
	return nil
}

func (n *nexentaEdge) getSourcePath(sourceName string) string {
	return filepath.Join(n.exportPath, n.poolId, sv1.ImagePathSuffix+sourceName)
}

func (n *nexentaEdge) getDestinationPath(volCount, id string) string {
	exe := exec.New()
	path := filepath.Join(n.exportPath, n.poolId, sv1.VmPathSuffix+id)
	if _, err := exe.Command("mkdir", "-p", path).CombinedOutput(); err != nil {
		glog.V(4).Infof("failed create dir %s %v", id, err)
		return ""
	}
	return filepath.Join(path, sv1.DefaultDiskPrefix+volCount)
}

func (n *nexentaEdge) IsExist(sourceName string) error {
	src := n.getSourcePath(sourceName)
	_, err := os.Stat(src)
	if os.IsNotExist(err) {
		return fmt.Errorf("nedge storage pool (%s) doesn't have source file (%s)", n.poolId, src)
	}
	return err
}

var _ volume.Unmounter = &nedgeUnmounter{}

type nedgeUnmounter struct {
	*nedge
}

func (c *nedgeUnmounter) TearDown() error {
	return c.TearDownAt(c.GetPath())
}

func (c *nedgeUnmounter) TearDownAt(dir string) error {
	return util.UnmountPath(dir, c.mounter)
}

// checks storage pool status
func (c *nexentaEdge) HealthState() (bool, string) {
	return true, "HealthOK"
}

func getVolumeSource(spec *volume.Spec) (*v1.NexentaEdgeVolumeSource, bool, error) {
	if spec.Volume != nil && spec.Volume.NexentaEdge != nil {
		return spec.Volume.NexentaEdge, spec.Volume.NexentaEdge.ReadOnly, nil
	} else if spec.PersistentVolume != nil &&
		spec.PersistentVolume.Spec.NexentaEdge != nil {
		return spec.PersistentVolume.Spec.NexentaEdge, spec.ReadOnly, nil
	}

	return nil, false, fmt.Errorf("Spec does not reference a NexentaEdge volume type")
}

func getStorageSource(spec *volume.Spec) (*v1.NexentaEdgeVolumeSource, bool, error) {
	if spec.Storage != nil && spec.StoragePool != nil {
		if spec.Storage.HostIP != "" {
			return &v1.NexentaEdgeVolumeSource{Server: spec.Storage.HostIP, Path: sv1.DefaultNfsPath}, spec.ReadOnly, nil
		}
		return nil, false, fmt.Errorf("Spec storage server or host ip is empty")
	}
	return nil, false, fmt.Errorf("Spec does not reference a NexentaEdge volume type")
}
