/* Copyright (c) 2018 Rio Advancement Inc. */

package openio

import (
	"fmt"
	"os"
	"runtime"
	// "strings"
	"path/filepath"
	//  openio "github.com/open-io/oio-go/sdk"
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
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// This is the primary entrypoint for volume plugins.
// The volumeConfig arg provides the ability to configure recycler behavior.  It is implemented as a pointer to allow nils.
// The openIOPlugin is used to store the volumeConfig and give it, when needed, to the func that creates OpenIO Recyclers.
// Tests that exercise recycling should not use this func but instead use ProbeRecyclablePlugins() to override default behavior.
func ProbeVolumePlugins() []volume.VolumePlugin {
	return []volume.VolumePlugin{
		&openIOPlugin{
			host: nil,
		},
	}
}

type ioConfig struct {
}

type openIOPlugin struct {
	host volume.VolumeHost
}

var _ volume.VolumePlugin = &openIOPlugin{}

var _ volume.PersistentVolumePlugin = &openIOPlugin{}
var _ volume.RecyclableVolumePlugin = &openIOPlugin{}

var _ volume.ProvisionableStoragePlugin = &openIOPlugin{}

const (
	linuxExportsFile      = "/etc/exports"
	linuxPermissionString = "rw,sync,no_root_squash"
	darwinExportsFile     = "/etc/exports"
)

func (plugin *openIOPlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	return nil
}

func (plugin *openIOPlugin) GetPluginName() string {
	return sv1.OpenIO
}

func (plugin *openIOPlugin) GetVolumeName(spec *volume.Spec) (string, error) {
	// volumeSource, _, err := getVolumeSource(spec)
	// if err != nil {
	// 	return "", err
	// }
	//
	// return fmt.Sprintf(
	// 	"%v/%v",
	// 	volumeSource.Server,
	// 	volumeSource.Path), nil
	return "", fmt.Errorf("not yet implemented")
}

func (plugin *openIOPlugin) CanSupport(spec *volume.Spec) bool {
	// return (spec.PersistentVolume != nil && spec.PersistentVolume.Spec.OpenIO != nil) ||
	// 	(spec.Volume != nil && spec.Volume.OpenIO != nil)
	return false
}

func (plugin *openIOPlugin) RequiresRemount() bool {
	return false
}

func (plugin *openIOPlugin) SupportsMountOption() bool {
	return true
}

func (plugin *openIOPlugin) SupportsBulkVolumeVerification() bool {
	return false
}

func (plugin *openIOPlugin) GetAccessModes() []v1.PersistentVolumeAccessMode {
	return []v1.PersistentVolumeAccessMode{
		v1.ReadWriteOnce,
		v1.ReadOnlyMany,
		v1.ReadWriteMany,
	}
}

func (plugin *openIOPlugin) NewMounter(spec *volume.Spec, assembly *v1.Assembly, _ volume.VolumeOptions) (volume.Mounter, error) {
	return plugin.newMounterInternal(spec, assembly, plugin.host.GetMounter())
}

func (plugin *openIOPlugin) newMounterInternal(spec *volume.Spec, assembly *v1.Assembly, mounter mount.Interface) (volume.Mounter, error) {
	// source, readOnly, err := getVolumeSource(spec)
	// if err != nil {
	// 	return nil, err
	// }

	// return &openIOMounter{
	// 	openIO: &openIO{
	// 		volName: spec.Name(),
	// 		mounter: mounter,
	// 		assembly:     assembly,
	// 		plugin:  plugin,
	// 	},
	// 	server:       source.Server,
	// 	exportPath:   source.Path,
	// 	readOnly:     readOnly,
	// 	mountOptions: volume.MountOptionFromSpec(spec),
	// }, nil
	return nil, fmt.Errorf("not yet implemented")
}

func (plugin *openIOPlugin) newUnmounterInternal(volName string, assemblyUID string, mounter mount.Interface) (volume.Unmounter, error) {
	return &openIOUnmounter{&openIO{
		volName:  volName,
		mounter:  mounter,
		assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{UID: string(assemblyUID)}},
		plugin:   plugin,
	}}, nil
}

func (plugin *openIOPlugin) NewUnmounter(volName string, assemblyUID string) (volume.Unmounter, error) {
	return plugin.newUnmounterInternal(volName, assemblyUID, plugin.host.GetMounter())
}

// Recycle recycles/scrubs clean an OpenIO volume.
// Recycle blocks until the assembly has completed or any error occurs.
func (plugin *openIOPlugin) Recycle(pvName string, spec *volume.Spec, eventRecorder volume.RecycleEventRecorder) error {
	// if spec.PersistentVolume == nil || spec.PersistentVolume.Spec.OpenIO == nil {
	// 	return fmt.Errorf("spec.PersistentVolumeSource.OpenIO is nil")
	// }
	//
	// assembly := plugin.config.RecyclerAssemblyTemplate
	// timeout := volume.CalculateTimeoutForVolume(plugin.config.RecyclerMinimumTimeout, plugin.config.RecyclerTimeoutIncrement, spec.PersistentVolume)
	// // overrides
	// assembly.Spec.ActiveDeadlineSeconds = &timeout
	// assembly.GenerateName = "pv-recycler-openIO-"
	// assembly.Spec.Volumes[0].VolumeSource = v1.VolumeSource{
	// 	OpenIO: &v1.OpenIOVolumeSource{
	// 		Server: spec.PersistentVolume.Spec.OpenIO.Server,
	// 		Path:   spec.PersistentVolume.Spec.OpenIO.Path,
	// 	},
	// }
	// return volume.RecycleVolumeByWatchingAssemblyUntilCompletion(pvName, assembly, plugin.host.GetAranClient(), eventRecorder)
	return fmt.Errorf("not yet implemented")
}

func (plugin *openIOPlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	// openIOVolume := &v1.Volume{
	// 	ObjectMeta: metav1.ObjectMeta{Name: volumeName},
	// 	VolumeSource: v1.VolumeSource{
	// 		OpenIO: &v1.OpenIOVolumeSource{
	// 			Path: volumeName,
	// 		},
	// 	},
	// }
	// return volume.NewSpecFromVolume(openIOVolume), nil
	return nil, fmt.Errorf("not yet implemented")
}

//** RioOS ** have to find common linux check command */
// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *openIOPlugin) CanSupportServer() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/etc/init.d/openIO-kernel-server").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /etc/init.d/openIO-kernel-server is missing : %v", err)
			return false
		}
	}
	return true
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (plugin *openIOPlugin) CanSupportClient() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/mount.openIO").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/mount_openIO is missing %v", err)
			return false
		}
		if _, err := exe.Command("/bin/ls", "/sbin/mount.openIO4").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/mount_openIO is missing %v", err)
			return false
		}
		return true
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/sbin/mount_openIO").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /sbin/mount_openIO is missing %v", err)
			return false
		}
	}
	return true
}

// OpenIO volumes represent a bare host file or directory mount of an OpenIO export.
type openIO struct {
	volName     string
	assembly    *v1.Assembly
	storage     *sv1.Storage
	storagePool *sv1.StoragePool
	mounter     mount.Interface
	cloner      clone.Interface
	plugin      *openIOPlugin
	volume.MetricsNil
}

func (openIOVolume *openIO) GetPath() string {
	return openIOVolume.plugin.host.GetAssemblyVolumeDir(openIOVolume.assembly.UID, utilstrings.EscapeQualifiedNameForDisk(sv1.OpenIO), openIOVolume.volName)
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (openIOMounter *openIOMounter) CanMount() error {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/sbin/mount.openIO").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount.openIO is missing")
		}
		if _, err := exe.Command("/bin/ls", "/sbin/mount.openIO4").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount.openIO4 is missing")
		}
		return nil
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/sbin/mount_openIO").CombinedOutput(); err != nil {
			return fmt.Errorf("Required binary /sbin/mount_openIO is missing")
		}
	}
	return nil
}

type openIOMounter struct {
	*openIO
	poolId       string
	server       string
	exportPath   string
	readOnly     bool
	mountOptions []string
}

var _ volume.Mounter = &openIOMounter{}
var _ volume.Connector = &openIOMounter{}

func (b *openIOMounter) GetAttributes() volume.Attributes {
	return volume.Attributes{
		ReadOnly:        b.readOnly,
		Managed:         false,
		SupportsSELinux: false,
	}
}

// SetUp attaches the disk and bind mounts to the volume path.
func (b *openIOMounter) SetUp(fsGroup *int64) error {
	return b.SetUpAt(b.GetPath(), fsGroup)
}

func (b *openIOMounter) SetUpAt(dir string, fsGroup *int64) error {
	notMnt, err := b.mounter.IsLikelyNotMountPoint(dir)
	glog.V(4).Infof("OpenIO mount set up: %s %v %v", dir, !notMnt, err)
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
	err = b.mounter.Mount(source, dir, "openIO", mountOptions)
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

// mount remote server to local
// openIO server to client connect
func (n *openIOMounter) Connect() (bool, error) {
	a := int64(0)
	err := n.SetUpAt(n.exportPath+"/"+n.poolId+"/", &a)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (n *openIOMounter) Clone(image, id, volCount string) (string, error) {
	dest := n.getDestinationPath(volCount, id)
	dest = dest + filepath.Ext(image)
	if err := n.cloner.Clone(n.getSourcePath(image), dest); err != nil {
		return "", err
	}
	return dest, nil
}

func (ac *openIOMounter) filterDisks(stgPool *sv1.StoragePool) []string {
	disks := []string{}
	if stgPool == nil {
		return disks
	}
	for _, disk := range stgPool.StorageInfo.Disks {
		if disk.Disk != "" && disk.Point == "" {
			disks = append(disks, disk.Disk)
		}
	}
	return disks
}

func (b *openIOMounter) DiskCluster() error {
	disks := b.filterDisks(b.storagePool)
	if len(disks) < 1 {
		return fmt.Errorf("no free disk avail in pool")
	}
	dir := b.exportPath + "/" + b.poolId
	notMnt, err := b.mounter.IsLikelyNotMountPoint(dir)
	if !notMnt {
		glog.V(4).Infof("OpenIO mount set up: %s %v %v", dir, !notMnt, err)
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

func (n *openIOMounter) restart() error {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("service", "openIO-kernel-server", "restart").CombinedOutput(); err != nil {
			glog.V(4).Infof("service openIO-server restart failed %v", err)
			return fmt.Errorf("service openIO-server restart failed %v ", err)
		}
		return nil
	case "darwin":
		if _, err := exe.Command("service", "openIO", "restart").CombinedOutput(); err != nil {
			glog.V(4).Infof("service openIO-server restart failed %v ", err)
			return fmt.Errorf("service openIO-server restart failed %v ", err)
		}
	}
	return nil
}

func (n *openIOMounter) GrandAccess(hostIPs []string) error {
	return fmt.Errorf("not yet implemented")
}

func (n *openIOMounter) getSourcePath(source string) string {
	return n.exportPath + "/" + n.poolId + sv1.ImagePathSuffix + source
}

func (n *openIOMounter) getDestinationPath(volCount, id string) string {
	exe := exec.New()
	path := n.exportPath + "/" + n.poolId + sv1.VmPathSuffix + id + "/"
	if _, err := exe.Command("mkdir", "-p", path).CombinedOutput(); err != nil {
		glog.V(4).Infof("failed create dir %s %v", id, err)
		return ""
	}
	return path + sv1.DefaultDiskPrefix + volCount
}

func (n *openIOMounter) IsExist(source string) error {
	src := n.getSourcePath(source)
	_, err := os.Stat(src)
	if os.IsNotExist(err) {
		return fmt.Errorf("openIO storage pool (%s) doesn't have source file (%s)", n.poolId, src)
	}
	return err
}

func (plugin *openIOPlugin) NewConnector(spec *volume.Spec) (volume.Connector, error) {
	return plugin.newConnectorInternal(spec, plugin.host.GetMounter(), clone.New())
}

func (plugin *openIOPlugin) newConnectorInternal(spec *volume.Spec, mounter mount.Interface, cloner clone.Interface) (volume.Connector, error) {
	// cfg, err := openio.MakeDirectoryClient(ns, openio.MakeStaticConfig())
	// if err != nil {
	// 	// have to handle error
	// 	return nil
	// }
	// source, readOnly, err := getStorageSource(spec)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// return &openIOMounter{
	// 	openIO: &openIO{
	// 		volName:     spec.Name(),
	// 		mounter:     mounter,
	// 		cloner:      cloner,
	// 		storage:     spec.Storage,
	// 		storagePool: spec.StoragePool,
	// 		plugin:      plugin,
	// 	},
	// 	poolId:       spec.StoragePool.Id,
	// 	server:       source.Server,
	// 	exportPath:   source.Path,
	// 	readOnly:     readOnly,
	// 	mountOptions: volume.MountOptionFromSpec(spec),
	// }, nil
	return nil, fmt.Errorf("not yet implemented")
}

var _ volume.Unmounter = &openIOUnmounter{}

type openIOUnmounter struct {
	*openIO
}

func (c *openIOUnmounter) TearDown() error {
	return c.TearDownAt(c.GetPath())
}

func (c *openIOUnmounter) TearDownAt(dir string) error {
	return util.UnmountPath(dir, c.mounter)
}

// checks storage connector status
func (c *openIOPlugin) State() (bool, string) {
	return true, "active running"
}

// checks storage pool status
func (c *openIOMounter) HealthState() (bool, string) {
	return true, "pool connection ok"
}

// func getVolumeSource(spec *volume.Spec) (*v1.OpenIOVolumeSource, bool, error) {
// 	if spec.Volume != nil && spec.Volume.OpenIO != nil {
// 		return spec.Volume.OpenIO, spec.Volume.OpenIO.ReadOnly, nil
// 	} else if spec.PersistentVolume != nil &&
// 		spec.PersistentVolume.Spec.OpenIO != nil {
// 		return spec.PersistentVolume.Spec.OpenIO, spec.ReadOnly, nil
// 	}
//
// 	return nil, false, fmt.Errorf("Spec does not reference a OpenIO volume type")
// }

func getStorageSource(spec *volume.Spec) (*v1.OpenIOVolumeSource, bool, error) {
	if spec.Storage != nil && spec.StoragePool != nil {
		if spec.Storage.HostIP != "" {
			return &v1.OpenIOVolumeSource{Server: spec.Storage.HostIP}, spec.ReadOnly, nil
		}
		return nil, false, fmt.Errorf("Spec storage server or host ip is empty")
	}
	return nil, false, fmt.Errorf("Spec does not reference a OpenIO volume type")
}
