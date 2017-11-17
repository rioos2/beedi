/* Copyright (c) 2017 RioCorp Inc. */

package nfs

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	utilstrings "gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/util"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// This is the primary entrypoint for volume plugins.
// The volumeConfig arg provides the ability to configure recycler behavior.  It is implemented as a pointer to allow nils.
// The nfsPlugin is used to store the volumeConfig and give it, when needed, to the func that creates NFS Recyclers.
// Tests that exercise recycling should not use this func but instead use ProbeRecyclablePlugins() to override default behavior.
func ProbeVolumePlugins(volumeConfig volume.VolumeConfig) []volume.VolumePlugin {
	return []volume.VolumePlugin{
		&nfsPlugin{
			host:   nil,
			config: volumeConfig,
		},
	}
}

type nfsPlugin struct {
	host   volume.VolumeHost
	config volume.VolumeConfig
}

var _ volume.VolumePlugin = &nfsPlugin{}

var _ volume.PersistentVolumePlugin = &nfsPlugin{}
var _ volume.RecyclableVolumePlugin = &nfsPlugin{}

var _ volume.ProvisionableStoragePlugin = &nfsPlugin{}

const (
	nfsPluginName         = "riocorp.io/nfs"
	ImagePathSuffix       = "/images/"
	VmPathSuffix          = "/vms/"
	LinuxExportsFile      = "/etc/exports"
	LinuxPermissionString = "rw,sync,no_root_squash"
	DarwinExportsFile     = "/etc/exports"
	defaultDiskPrefix     = "disk-"
)

func (plugin *nfsPlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	return nil
}

func (plugin *nfsPlugin) GetPluginName() string {
	return nfsPluginName
}

func (plugin *nfsPlugin) GetVolumeName(spec *volume.Spec) (string, error) {
	volumeSource, _, err := getVolumeSource(spec)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"%v/%v",
		volumeSource.Server,
		volumeSource.Path), nil
}

func (plugin *nfsPlugin) CanSupport(spec *volume.Spec) bool {
	return (spec.PersistentVolume != nil && spec.PersistentVolume.Spec.NFS != nil) ||
		(spec.Volume != nil && spec.Volume.NFS != nil)
}

func (plugin *nfsPlugin) RequiresRemount() bool {
	return false
}

func (plugin *nfsPlugin) SupportsMountOption() bool {
	return true
}

func (plugin *nfsPlugin) SupportsBulkVolumeVerification() bool {
	return false
}

func (plugin *nfsPlugin) GetAccessModes() []v1.PersistentVolumeAccessMode {
	return []v1.PersistentVolumeAccessMode{
		v1.ReadWriteOnce,
		v1.ReadOnlyMany,
		v1.ReadWriteMany,
	}
}

func (plugin *nfsPlugin) NewMounter(spec *volume.Spec, pod *v1.Pod, _ volume.VolumeOptions) (volume.Mounter, error) {
	return plugin.newMounterInternal(spec, pod, plugin.host.GetMounter())
}

func (plugin *nfsPlugin) newMounterInternal(spec *volume.Spec, pod *v1.Pod, mounter mount.Interface) (volume.Mounter, error) {
	source, readOnly, err := getVolumeSource(spec)
	if err != nil {
		return nil, err
	}

	return &nfsMounter{
		nfs: &nfs{
			volName: spec.Name(),
			mounter: mounter,
			pod:     pod,
			plugin:  plugin,
		},
		server:       source.Server,
		exportPath:   source.Path,
		readOnly:     readOnly,
		mountOptions: volume.MountOptionFromSpec(spec),
	}, nil
}

func (plugin *nfsPlugin) newUnmounterInternal(volName string, podUID types.UID, mounter mount.Interface) (volume.Unmounter, error) {
	return &nfsUnmounter{&nfs{
		volName: volName,
		mounter: mounter,
		pod:     &v1.Pod{ObjectMeta: metav1.ObjectMeta{UID: string(podUID)}},
		plugin:  plugin,
	}}, nil
}

func (plugin *nfsPlugin) NewUnmounter(volName string, podUID types.UID) (volume.Unmounter, error) {
	return plugin.newUnmounterInternal(volName, podUID, plugin.host.GetMounter())
}

// Recycle recycles/scrubs clean an NFS volume.
// Recycle blocks until the pod has completed or any error occurs.
func (plugin *nfsPlugin) Recycle(pvName string, spec *volume.Spec, eventRecorder volume.RecycleEventRecorder) error {
	if spec.PersistentVolume == nil || spec.PersistentVolume.Spec.NFS == nil {
		return fmt.Errorf("spec.PersistentVolumeSource.NFS is nil")
	}

	pod := plugin.config.RecyclerPodTemplate
	timeout := volume.CalculateTimeoutForVolume(plugin.config.RecyclerMinimumTimeout, plugin.config.RecyclerTimeoutIncrement, spec.PersistentVolume)
	// overrides
	pod.Spec.ActiveDeadlineSeconds = &timeout
	pod.GenerateName = "pv-recycler-nfs-"
	pod.Spec.Volumes[0].VolumeSource = v1.VolumeSource{
		NFS: &v1.NFSVolumeSource{
			Server: spec.PersistentVolume.Spec.NFS.Server,
			Path:   spec.PersistentVolume.Spec.NFS.Path,
		},
	}
	return volume.RecycleVolumeByWatchingPodUntilCompletion(pvName, pod, plugin.host.GetAranClient(), eventRecorder)
}

func (plugin *nfsPlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	nfsVolume := &v1.Volume{
		Name: volumeName,
		VolumeSource: v1.VolumeSource{
			NFS: &v1.NFSVolumeSource{
				Path: volumeName,
			},
		},
	}
	return volume.NewSpecFromVolume(nfsVolume), nil
}

//** RioOS ** have to find common linux check command */
// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *nfsPlugin) CanSupportServer() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/etc/init.d/nfs-kernel-server").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /etc/init.d/nfs-kernel-server is missing : %v", err)
			return false
		}
	}
	return true
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *nfsPlugin) CanSupportClient() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/mount.nfs").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/mount_nfs is missing %v", err)
			return false
		}
		if _, err := exe.Command("/bin/ls", "/sbin/mount.nfs4").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/mount_nfs is missing %v", err)
			return false
		}
		return true
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/sbin/mount_nfs").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/mount_nfs is missing %v", err)
			return false
		}
	}
	return true
}

// NFS volumes represent a bare host file or directory mount of an NFS export.
type nfs struct {
	volName     string
	pod         *v1.Pod
	storage     *sv1.Storage
	storagePool *sv1.StoragePool
	mounter     mount.Interface
	cloner      clone.Interface
	plugin      *nfsPlugin
	volume.MetricsNil
}

func (nfsVolume *nfs) GetPath() string {
	name := nfsPluginName
	return nfsVolume.plugin.host.GetPodVolumeDir((types.UID(nfsVolume.pod.UID)), utilstrings.EscapeQualifiedNameForDisk(name), nfsVolume.volName)
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (nfsMounter *nfsMounter) CanMount() error {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/mount.nfs").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount.nfs is missing")
		}
		if _, err := exe.Command("/bin/ls", "/sbin/mount.nfs4").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount.nfs4 is missing")
		}
		return nil
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/sbin/mount_nfs").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount_nfs is missing")
		}
	}
	return nil
}

type nfsMounter struct {
	*nfs
	poolId       string
	server       string
	exportPath   string
	readOnly     bool
	mountOptions []string
}

var _ volume.Mounter = &nfsMounter{}
var _ volume.Connector = &nfsMounter{}

func (b *nfsMounter) GetAttributes() volume.Attributes {
	return volume.Attributes{
		ReadOnly:        b.readOnly,
		Managed:         false,
		SupportsSELinux: false,
	}
}

// SetUp attaches the disk and bind mounts to the volume path.
func (b *nfsMounter) SetUp(fsGroup *int64) error {
	return b.SetUpAt(b.GetPath(), fsGroup)
}

func (b *nfsMounter) SetUpAt(dir string, fsGroup *int64) error {
	notMnt, err := b.mounter.IsLikelyNotMountPoint(dir)
	glog.V(4).Infof("NFS mount set up: %s %v %v", dir, !notMnt, err)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !notMnt {
		return nil
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	source := fmt.Sprintf("%s:%s", b.server, b.exportPath)
	options := []string{}
	if b.readOnly {
		options = append(options, "ro")
	}
	mountOptions := volume.JoinMountOptions(b.mountOptions, options)
	err = b.mounter.Mount(source, dir, "nfs", mountOptions)
	if err != nil {
		notMnt, mntErr := b.mounter.IsLikelyNotMountPoint(dir)
		if mntErr != nil {
			glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
			return err
		}
		if !notMnt {
			if mntErr = b.mounter.Unmount(dir); mntErr != nil {
				glog.Errorf("Failed to unmount: %v", mntErr)
				return err
			}
			notMnt, mntErr := b.mounter.IsLikelyNotMountPoint(dir)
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

func (n *nfsMounter) Connect() (bool, error) {
	a := int64(0)
	err := n.SetUpAt(n.exportPath+"/"+n.poolId+"/", &a)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (n *nfsMounter) Clone(image, id, vmdisk string) (string, error) {
	dest := n.getDestinationPath(vmdisk, id)
	if err := n.cloner.Clone(n.getSourcePath(image), dest); err != nil {
		return "", err
	}
	return dest, nil
}

func (ac *nfsMounter) filterDisks(stgPool *sv1.StoragePool) []string {
	disks := []string{}
	for _, disk := range stgPool.StorageInfo.Disks {
		if disk.Disk != "" && disk.Point == "" {
			disks = append(disks, disk.Disk)
		}
	}
	return disks
}

func (b *nfsMounter) DiskCluster() error {
	disks := b.filterDisks(b.storagePool)
	if len(disks) < 1 {
		return fmt.Errorf("no free disk avail in pool")
	}
	dir := b.exportPath
	notMnt, err := b.mounter.IsLikelyNotMountPoint(dir)
	if !notMnt {
		glog.V(4).Infof("NFS mount set up: %s %v %v", dir, !notMnt, err)
		return nil
	}

	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	source := fmt.Sprintf("%s", disks[0])
	options := []string{}
	err = b.mounter.Mount(source, dir, "", options)
	if err != nil {
		notMnt, mntErr := b.mounter.IsLikelyNotMountPoint(dir)
		if mntErr != nil {
			glog.Errorf("IsLikelyNotMountPoint check failed: %v", mntErr)
			return err
		}
		if !notMnt {
			if mntErr = b.mounter.Unmount(dir); mntErr != nil {
				glog.Errorf("Failed to unmount: %v", mntErr)
				return err
			}
			notMnt, mntErr := b.mounter.IsLikelyNotMountPoint(dir)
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
func (n *nfsMounter) restart() error {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("service", "nfs-kernel-server", "restart").CombinedOutput(); err != nil {
			glog.V(4).Infof("service nfs-server restart failed %v", err)
			return fmt.Errorf("service nfs-server restart failed %v ", err)
		}
		return nil
	case "darwin":
		if _, err := exe.Command("service", "nfs", "restart").CombinedOutput(); err != nil {
			glog.V(4).Infof("service nfs-server restart failed %v ", err)
			return fmt.Errorf("service nfs-server restart failed %v ", err)
		}
	}
	return nil
}

func (n *nfsMounter) GrandAccess(hostIPs []string) error {
	hosts := strings.Join(hostIPs, ",")
	access := fmt.Sprintf("%s  %s(%s)", n.exportPath, hosts, LinuxPermissionString)
	switch runtime.GOOS {
	case "linux":
		if err := appendStringToFile(LinuxExportsFile, access); err != nil {
			glog.V(4).Infof("failed write file (%s) nfs-server %v ", LinuxExportsFile, err)
			return fmt.Errorf("failed write file (%s) nfs-server %v ", LinuxExportsFile, err)
		}
	case "darwin":
		if err := appendStringToFile(DarwinExportsFile, access); err != nil {
			glog.V(4).Infof("failed write file (%s) nfs-server %v ", LinuxExportsFile, err)
			return fmt.Errorf("failed write file (%s) nfs-server %v ", DarwinExportsFile, err)
		}
	}
	return n.restart()
}

func (n *nfsMounter) getSourcePath(source string) string {
	return n.exportPath + "/" + n.poolId + ImagePathSuffix + source
}

func (n *nfsMounter) getDestinationPath(dest, id string) string {
	exe := exec.New()
	path := n.exportPath + "/" + n.poolId + VmPathSuffix + id + "/"
	if _, err := exe.Command("mkdir", "-p", path).CombinedOutput(); err != nil {
		glog.V(4).Infof("failed create dir %s %v", id, err)
		return ""
	}
	return path + defaultDiskPrefix + dest
}

func (n *nfsMounter) IsExist(source string) error {
	src := n.getSourcePath(source)
	_, err := os.Stat(src)
	if os.IsNotExist(err) {
		return fmt.Errorf("nfs storage pool (%s) doesn't have source file (%s)", n.poolId, src)
	}
	return err
}

func (plugin *nfsPlugin) NewConnector(spec *volume.Spec) (volume.Connector, error) {
	return plugin.newConnectorInternal(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *nfsPlugin) newConnectorInternal(spec *volume.Spec, mounter mount.Interface, cloner clone.Interface) (volume.Connector, error) {
	source, readOnly, err := getStorageSource(spec)
	if err != nil {
		return nil, err
	}

	return &nfsMounter{
		nfs: &nfs{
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

var _ volume.Unmounter = &nfsUnmounter{}

type nfsUnmounter struct {
	*nfs
}

func (c *nfsUnmounter) TearDown() error {
	return c.TearDownAt(c.GetPath())
}

func (c *nfsUnmounter) TearDownAt(dir string) error {
	return util.UnmountPath(dir, c.mounter)
}

// checks storage connector status
func (c *nfsPlugin) State() (bool, string) {
	return true, "active running"
}

// checks storage pool status
func (c *nfsMounter) HealthState() (bool, string) {
	return true, "pool connection ok"
}

func getVolumeSource(spec *volume.Spec) (*v1.NFSVolumeSource, bool, error) {
	if spec.Volume != nil && spec.Volume.NFS != nil {
		return spec.Volume.NFS, spec.Volume.NFS.ReadOnly, nil
	} else if spec.PersistentVolume != nil &&
		spec.PersistentVolume.Spec.NFS != nil {
		return spec.PersistentVolume.Spec.NFS, spec.ReadOnly, nil
	}

	return nil, false, fmt.Errorf("Spec does not reference a NFS volume type")
}

func getStorageSource(spec *volume.Spec) (*v1.NFSVolumeSource, bool, error) {
	if spec.Storage != nil && spec.StoragePool != nil {
		if spec.StoragePool.Parameters["mount_path"] != "" && spec.Storage.HostIP != "" {
			return &v1.NFSVolumeSource{Server: spec.Storage.HostIP, Path: spec.StoragePool.Parameters["mount_path"]}, spec.ReadOnly, nil
		}
		return nil, false, fmt.Errorf("Spec storage server or mount_path is empty")
	}
	return nil, false, fmt.Errorf("Spec does not reference a NFS volume type")
}
