/* Copyright (c) 2018 Rio Advancement Inc. */

package rbd

import (
	"fmt"
	"github.com/ceph/go-ceph/rados"
	cephrbd "github.com/ceph/go-ceph/rbd"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	file "gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/volume"
	volutil "gitlab.com/rioos/beedi/pkg/volume/util"
	"gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
	"gitlab.com/rioos/beedi/rio.io/install"
	"os"
	"path/filepath"
	"runtime"
	dstrings "strings"
)

var (
	supportedFeatures = sets.NewString("layering")
)

// This is the primary entrypoint for volume plugins.
func ProbeVolumePlugins() []volume.VolumePlugin {
	return []volume.VolumePlugin{&rbdPlugin{nil, exec.New()}}
}

type rbdPlugin struct {
	host volume.VolumeHost
	exe  exec.Interface
}

var _ volume.VolumePlugin = &rbdPlugin{}
var _ volume.PersistentVolumePlugin = &rbdPlugin{}
var _ volume.DeletableVolumePlugin = &rbdPlugin{}
var _ volume.ProvisionableVolumePlugin = &rbdPlugin{}

const (
	order           = 22
	rootPath        = "/etc/ceph"
	secretKeyName   = "ceph.client.admin.keyring" // key name used in secret
	rbdImageFormat1 = "1"
	rbdImageFormat2 = "2"
	// CephHealthOK denotes the status of ceph cluster when healthy.
	CephHealthOK = "HEALTH_OK"

	// CephHealthWarn denotes the status of ceph cluster when unhealthy but recovering.
	CephHealthWarn = "HEALTH_WARN"

	// CephHealthErr denotes the status of ceph cluster when unhealthy but usually needs
	// manual intervention.
	CephHealthErr = "HEALTH_ERR"
)

func (plugin *rbdPlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	return nil
}

func (plugin *rbdPlugin) GetPluginName() string {
	return sv1.RBD
}

func (plugin *rbdPlugin) GetVolumeName(spec *volume.Spec) (string, error) {
	volumeSource, _, err := getVolumeSource(spec)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"%v:%v",
		volumeSource.CephMonitors,
		volumeSource.RBDImage), nil
}

func (plugin *rbdPlugin) CanSupport(spec *volume.Spec) bool {
	return (spec.Volume != nil && spec.Volume.RBD != nil) ||
		(spec.PersistentVolume != nil && spec.PersistentVolume.Spec.RBD != nil)
}

func (plugin *rbdPlugin) RequiresRemount() bool {
	return false
}

func (plugin *rbdPlugin) SupportsMountOption() bool {
	return true
}

func (plugin *rbdPlugin) SupportsBulkVolumeVerification() bool {
	return false
}

func (plugin *rbdPlugin) GetAccessModes() []v1.PersistentVolumeAccessMode {
	return []v1.PersistentVolumeAccessMode{
		v1.ReadWriteOnce,
		v1.ReadOnlyMany,
	}
}

func (plugin *rbdPlugin) NewMounter(spec *volume.Spec, assembly *v1.Assembly, _ volume.VolumeOptions) (volume.Mounter, error) {
	var secret string
	var err error
	source, _ := plugin.getRBDVolumeSource(spec)

	if source.SecretRef != nil {
		if secret, err = parseAssemblySecret(assembly, source.SecretRef.Name, plugin.host.GetAranClient()); err != nil {
			glog.Errorf("Couldn't get secret from %v/%v", assembly.Namespace, source.SecretRef)
			return nil, err
		}
	}

	// Inject real implementations here, test through the internal function.
	return plugin.newMounterInternal(spec, assembly.Name, &RBDUtil{}, plugin.host.GetMounter(), secret)
}

func (plugin *rbdPlugin) getRBDVolumeSource(spec *volume.Spec) (*v1.RBDVolumeSource, bool) {
	// rbd volumes used directly in a assembly have a ReadOnly flag set by the assembly author.
	// rbd volumes used as a PersistentVolume gets the ReadOnly flag indirectly through the persistent-claim volume used to mount the PV
	if spec.Volume != nil && spec.Volume.RBD != nil {
		return spec.Volume.RBD, spec.Volume.RBD.ReadOnly
	} else {
		return spec.PersistentVolume.Spec.RBD, spec.ReadOnly
	}
}

func (plugin *rbdPlugin) newMounterInternal(spec *volume.Spec, assemblyUID string, manager diskManager, mounter mount.Interface, secret string) (volume.Mounter, error) {
	source, readOnly := plugin.getRBDVolumeSource(spec)
	pool := source.RBDPool
	id := source.RadosUser
	keyring := source.Keyring

	return &rbdMounter{
		rbd: &rbd{
			assemblyUID: assemblyUID,
			Image:       source.RBDImage,
			PoolName:    pool,
			ReadOnly:    readOnly,
			manager:     manager,
			mounter:     &mount.SafeFormatAndMount{Interface: mounter, Runner: exec.New()},
			plugin:      plugin,
		},
		Mon:          source.CephMonitors,
		Id:           id,
		Keyring:      keyring,
		Secret:       secret,
		fsType:       source.FSType,
		mountOptions: volume.MountOptionFromSpec(spec),
	}, nil
}

func (plugin *rbdPlugin) NewUnmounter(volName string, assemblyUID string) (volume.Unmounter, error) {
	// Inject real implementations here, test through the internal function.
	return plugin.newUnmounterInternal(volName, assemblyUID, &RBDUtil{}, plugin.host.GetMounter())
}

func (plugin *rbdPlugin) newUnmounterInternal(volName string, assemblyUID string, manager diskManager, mounter mount.Interface) (volume.Unmounter, error) {
	return &rbdUnmounter{
		rbdMounter: &rbdMounter{
			rbd: &rbd{
				assemblyUID: assemblyUID,
				volName:     volName,
				manager:     manager,
				mounter:     &mount.SafeFormatAndMount{Interface: mounter, Runner: exec.New()},
				plugin:      plugin,
			},
			Mon: make([]string, 0),
		},
	}, nil
}

func (plugin *rbdPlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	rbdVolume := &v1.Volume{
		ObjectMeta: metav1.ObjectMeta{Name: volumeName},
		VolumeSource: v1.VolumeSource{
			RBD: &v1.RBDVolumeSource{
				CephMonitors: []string{},
			},
		},
	}
	return volume.NewSpecFromVolume(rbdVolume), nil
}

func (plugin *rbdPlugin) NewDeleter(spec *volume.Spec) (volume.Deleter, error) {
	if spec.PersistentVolume != nil && spec.PersistentVolume.Spec.RBD == nil {
		return nil, fmt.Errorf("spec.PersistentVolumeSource.Spec.RBD is nil")
	}
	class, err := volutil.GetClassForVolume(plugin.host.GetAranClient(), spec.PersistentVolume)
	if err != nil {
		return nil, err
	}
	adminSecretName := ""
	adminSecretNamespace := "default"
	admin := ""

	for k, v := range class.Parameters {
		switch dstrings.ToLower(k) {
		case "adminid":
			admin = v
		case "adminsecretname":
			adminSecretName = v
		case "adminsecretnamespace":
			adminSecretNamespace = v
		}
	}

	secret, err := parsePVSecret(adminSecretNamespace, adminSecretName, plugin.host.GetAranClient())
	if err != nil {
		return nil, fmt.Errorf("failed to get admin secret from [%q/%q]: %v", adminSecretNamespace, adminSecretName, err)
	}
	return plugin.newDeleterInternal(spec, admin, secret, &RBDUtil{})
}

func (plugin *rbdPlugin) newDeleterInternal(spec *volume.Spec, admin, secret string, manager diskManager) (volume.Deleter, error) {
	return &rbdVolumeDeleter{
		rbdMounter: &rbdMounter{
			rbd: &rbd{
				volName:  spec.Name(),
				Image:    spec.PersistentVolume.Spec.RBD.RBDImage,
				PoolName: spec.PersistentVolume.Spec.RBD.RBDPool,
				manager:  manager,
				plugin:   plugin,
			},
			Mon:         spec.PersistentVolume.Spec.RBD.CephMonitors,
			adminId:     admin,
			adminSecret: secret,
		}}, nil
}

func (plugin *rbdPlugin) NewProvisioner(options volume.VolumeOptions) (volume.Provisioner, error) {
	return plugin.newProvisionerInternal(options, &RBDUtil{})
}

func (plugin *rbdPlugin) newProvisionerInternal(options volume.VolumeOptions, manager diskManager) (volume.Provisioner, error) {
	return &rbdVolumeProvisioner{
		rbdMounter: &rbdMounter{
			rbd: &rbd{
				manager: manager,
				plugin:  plugin,
			},
		},
		options: options,
	}, nil
}

type rbdVolumeProvisioner struct {
	*rbdMounter
	options volume.VolumeOptions
}

func (r *rbdVolumeProvisioner) Provision() (*v1.PersistentVolume, error) {
	if !volume.AccessModesContainedInAll(r.plugin.GetAccessModes(), r.options.PVC.Spec.AccessModes) {
		return nil, fmt.Errorf("invalid AccessModes %v: only AccessModes %v are supported", r.options.PVC.Spec.AccessModes, r.plugin.GetAccessModes())
	}

	if r.options.PVC.Spec.Selector != nil {
		return nil, fmt.Errorf("claim Selector is not supported")
	}
	var err error
	adminSecretName := ""
	adminSecretNamespace := "default"
	secretName := ""
	secret := ""
	imageFormat := rbdImageFormat1

	for k, v := range r.options.Parameters {
		switch dstrings.ToLower(k) {
		case "monitors":
			arr := dstrings.Split(v, ",")
			for _, m := range arr {
				r.Mon = append(r.Mon, m)
			}
		case "adminid":
			r.adminId = v
		case "adminsecretname":
			adminSecretName = v
		case "adminsecretnamespace":
			adminSecretNamespace = v
		case "userid":
			r.Id = v
		case "pool":
			r.PoolName = v
		case "usersecretname":
			secretName = v
		case "imageformat":
			imageFormat = v
		case "imagefeatures":
			arr := dstrings.Split(v, ",")
			for _, f := range arr {
				if !supportedFeatures.Has(f) {
					return nil, fmt.Errorf("invalid feature %q for volume plugin %s, supported features are: %v", f, r.plugin.GetPluginName(), supportedFeatures)
				} else {
					r.imageFeatures = append(r.imageFeatures, f)
				}
			}
		default:
			return nil, fmt.Errorf("invalid option %q for volume plugin %s", k, r.plugin.GetPluginName())
		}
	}
	// sanity check
	if imageFormat != rbdImageFormat1 && imageFormat != rbdImageFormat2 {
		return nil, fmt.Errorf("invalid ceph imageformat %s, expecting %s or %s",
			imageFormat, rbdImageFormat1, rbdImageFormat2)
	}
	r.imageFormat = imageFormat
	if adminSecretName == "" {
		return nil, fmt.Errorf("missing Ceph admin secret name")
	}
	if secret, err = parsePVSecret(adminSecretNamespace, adminSecretName, r.plugin.host.GetAranClient()); err != nil {
		return nil, fmt.Errorf("failed to get admin secret from [%q/%q]: %v", adminSecretNamespace, adminSecretName, err)
	}
	r.adminSecret = secret
	if len(r.Mon) < 1 {
		return nil, fmt.Errorf("missing Ceph monitors")
	}
	if secretName == "" {
		return nil, fmt.Errorf("missing user secret name")
	}
	if r.adminId == "" {
		r.adminId = "admin"
	}
	if r.PoolName == "" {
		r.PoolName = "rbd"
	}
	if r.Id == "" {
		r.Id = r.adminId
	}

	// create random image name
	image := fmt.Sprintf("rioos-dynamic-pvc-%s", uuid.NewUUID())
	r.rbdMounter.Image = image
	rbd, sizeMB, err := r.manager.CreateImage(r)
	if err != nil {
		glog.Errorf("rbd: create volume failed, err: %v", err)
		return nil, err
	}
	glog.Infof("successfully created rbd image %q", image)
	pv := new(v1.PersistentVolume)
	metav1.SetMetaDataAnnotation(&pv.ObjectMeta, volumehelper.VolumeDynamicallyCreatedByKey, "rbd-dynamic-provisioner")
	rbd.SecretRef = new(v1.LocalObjectReference)
	rbd.SecretRef.Name = secretName
	rbd.RadosUser = r.Id
	pv.Spec.PersistentVolumeSource.RBD = rbd
	pv.Spec.PersistentVolumeReclaimPolicy = r.options.PersistentVolumeReclaimPolicy
	pv.Spec.AccessModes = r.options.PVC.Spec.AccessModes
	if len(pv.Spec.AccessModes) == 0 {
		pv.Spec.AccessModes = r.plugin.GetAccessModes()
	}
	pv.Spec.Capacity = v1.ResourceList{
		v1.ResourceName(v1.ResourceStorage): resource.MustParse(fmt.Sprintf("%dMi", sizeMB)),
	}
	return pv, nil
}

type rbdVolumeDeleter struct {
	*rbdMounter
}

func (r *rbdVolumeDeleter) GetPath() string {
	name := sv1.RBD
	return r.plugin.host.GetAssemblyVolumeDir(r.assemblyUID, strings.EscapeQualifiedNameForDisk(name), r.volName)
}

func (r *rbdVolumeDeleter) Delete() error {
	return r.manager.DeleteImage(r)
}

type rbd struct {
	volName     string
	assemblyUID string
	PoolName    string
	Image       string
	ReadOnly    bool
	storage     *sv1.Storage
	storagePool *sv1.StoragePool
	plugin      *rbdPlugin
	mounter     *mount.SafeFormatAndMount
	// Utility interface that provides API calls to the provider to attach/detach disks.
	manager diskManager
	volume.MetricsNil
}

func (rbd *rbd) GetPath() string {
	name := sv1.RBD
	// safe to use AssemblyVolumeDir now: volume teardown occurs before assembly is cleaned up
	return rbd.plugin.host.GetAssemblyVolumeDir(rbd.assemblyUID, strings.EscapeQualifiedNameForDisk(name), rbd.volName)
}

type rbdMounter struct {
	*rbd
	// capitalized so they can be exported in persistRBD()
	Mon           []string
	Id            string
	Keyring       string
	Secret        string
	fsType        string
	adminSecret   string
	adminId       string
	mountOptions  []string
	imageFormat   string
	imageFeatures []string
}

var _ volume.Mounter = &rbdMounter{}
var _ volume.Connector = &rbdMounter{}

func (b *rbd) GetAttributes() volume.Attributes {
	return volume.Attributes{
		ReadOnly:        b.ReadOnly,
		Managed:         !b.ReadOnly,
		SupportsSELinux: true,
	}
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (b *rbdMounter) CanMount() error {
	return nil
}

func (b *rbdMounter) SetUp(fsGroup *int64) error {
	return b.SetUpAt(b.GetPath(), fsGroup)
}

func (b *rbdMounter) SetUpAt(dir string, fsGroup *int64) error {
	// diskSetUp checks mountpoints and prevent repeated calls
	glog.V(4).Infof("rbd: attempting to SetUp and mount %s", dir)
	err := diskSetUp(b.manager, *b, dir, b.mounter, fsGroup)
	if err != nil {
		glog.Errorf("rbd: failed to setup mount %s %v", dir, err)
	}
	return err
}

type rbdUnmounter struct {
	*rbdMounter
}

var _ volume.Unmounter = &rbdUnmounter{}

// Unmounts the bind mount, and detaches the disk only if the disk
// resource was the last reference to that disk on the nodelet.
func (c *rbdUnmounter) TearDown() error {
	return c.TearDownAt(c.GetPath())
}

func (c *rbdUnmounter) TearDownAt(dir string) error {
	if pathExists, pathErr := volutil.PathExists(dir); pathErr != nil {
		return fmt.Errorf("Error checking if path exists: %v", pathErr)
	} else if !pathExists {
		glog.Warningf("Warning: Unmount skipped because path does not exist: %v", dir)
		return nil
	}
	return diskTearDown(c.manager, *c, dir, c.mounter)
}

func (plugin *rbdPlugin) execCommand(command string, args []string) ([]byte, error) {
	cmd := plugin.exe.Command(command, args...)
	return cmd.CombinedOutput()
}

func (plugin *rbdPlugin) NewConnector(spec *volume.Spec) (volume.Connector, error) {
	return plugin.newRBDMounter(spec)
}

func (plugin *rbdPlugin) NewImageStore(spec *volume.Spec) (volume.ImageStore, error) {
	return plugin.newRBDMounter(spec)
}

func (plugin *rbdPlugin) newRBDMounter(spec *volume.Spec) (*rbdMounter, error) {
	// source, readOnly, err := getStorageSource(spec)
	// if err != nil {
	// 	return nil, err
	// }

	return &rbdMounter{
		rbd: &rbd{
			volName:     spec.Name(),
			storage:     spec.Storage,
			storagePool: spec.StoragePool,
			plugin:      plugin,
			PoolName:    spec.StoragePool.Name,
		},
		// Mon:          source.CephMonitors,
		// Id:           id,
		// Keyring:      keyring,
		// Secret:       secret,
		// fsType:       source.FSType,
		// mountOptions: volume.MountOptionFromSpec(spec),
		mountOptions: volume.MountOptionFromSpec(spec),
	}, nil
}

func (plugin *rbdPlugin) CanSupportServer() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/usr/bin/ceph-deploy").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /usr/bin/ceph-deploy is missing : %v", err)
			return false
		}
		if _, err := exe.Command("/bin/ls", "/usr/bin/ceph").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /usr/bin/ceph is missing : %v", err)
			return false
		}
	}
	return true
}

func (plugin *rbdPlugin) CanSupportClient() bool {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		if _, err := exe.Command("/bin/ls", "/usr/bin/ceph").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /usr/bin/ceph is missing %v", err)
			return false
		}
		return true
	case "darwin":
		if _, err := exe.Command("/bin/ls", "/usr/bin/ceph").CombinedOutput(); err != nil {
			glog.V(4).Infof("Required binary /usr/bin/ceph is missing %v", err)
			return false
		}
	}
	return true
}

func (plugin *rbdPlugin) State() (bool, string) {
	exe := exec.New()
	status, _ := exe.Command("ceph status").CombinedOutput()
	if dstrings.ContainsAny(string(status[:]), CephHealthOK) {
		return true, CephHealthOK
	} else if dstrings.ContainsAny(string(status[:]), CephHealthWarn) {
		return true, CephHealthWarn
	} else {
		return false, CephHealthErr
	}
}

func (b *rbdMounter) Connect() (bool, error) {
	secretId := b.storage.Parameters[sv1.RioosCephAdminSecret]
	secret, err := b.plugin.host.GetAranClient().CoreV1().Secrets("").Get(secretId, metav1.GetOptions{})
	cephSecret := secret.Data[sv1.RioosCephSecretKey]
	if err = file.NewWriter().WriteFile(filepath.Join(rootPath, secretKeyName), []byte(cephSecret), 0644); err != nil {
		return false, err
	}

	mn, err := install.Get(apihelpers.RioOSDefaultIntallManager)
	if err != nil {
		return false, err
	}
	manager, ok := mn.(install.Storage)
	if !ok {
		return false, fmt.Errorf("Unable to perform rbd actions as no Urknall provisioner for the storage (%s) was found.")
	}
	if err := manager.HandshakeStorage(b.localStorage()); err != nil {
		return false, err
	}
	return true, nil
}

func (b *rbdMounter) DockerRootChange(migrate bool) error {
	return fmt.Errorf("Not yet implemented")
}

func (b *rbdMounter) Clone(imageName, assemblyId, diskCount string) (string, error) {
	image, ioctx, err := b.getImage(imageName)
	if err != nil {
		return "", err
	}
	cloneImage := dstrings.Join([]string{b.PoolName, assemblyId, sv1.DefaultDiskPrefix, diskCount}, "-")
	// order is also known as object-size in latest version of ceph, default size is 4M.
	images, err := image.Clone(imageName, ioctx, cloneImage, 1, order)
	if err != nil {
		return "", fmt.Errorf("Image not cloned (%s)", err)
	}
	glog.V(4).Info("Image successfully cloned (%s)", images)
	return cloneImage, nil
}

func (b *rbdMounter) Stat(imageName string) (volume.FileInfo, error) {
	var f volume.FileInfo
	image, _, err := b.getImage(imageName)
	if err != nil {
		return f, err
	}
	imageInfo, err := image.Stat()
	if err != nil {
		return f, err
	}
	f.Name = imageName
	f.FileSystem = "rbd"
	f.Source = imageInfo.Parent_name
	f.Size = uint64(imageInfo.Size)
	return f, nil
}

func (b *rbdMounter) getImage(imageName string) (*cephrbd.Image, *rados.IOContext, error) {
	image := &cephrbd.Image{}
	conn, err := rados.NewConn()
	if err != nil {
		return nil, nil, fmt.Errorf("Failed to establish connection (%s)", err)
	}
	conn.ReadDefaultConfigFile()
	conn.Connect()

	ioctx, err := conn.OpenIOContext(b.PoolName)
	if err != nil {
		return nil, nil, fmt.Errorf("Failed to get ioctx value %s", err)
	}
	image = cephrbd.GetImage(ioctx, imageName)
	return image, ioctx, nil
}

func (b *rbdMounter) Resize(srcImage, size string) (string, error) {
	// Find Resize type in rbd
	// image, _ := b.getImage(srcImage)
	// image.Resize(size)
	return "", fmt.Errorf("Not yet implemented")
}

func (b *rbdMounter) Remove(source string) error {
	image, _, err := b.getImage(source)
	err = image.Remove()
	return err
}

func (b *rbdMounter) IsExist(source string) error {
	return fmt.Errorf("Not yet implemented")
}

func (b *rbdMounter) DiskCluster() error {
	policy := b.storagePool.StoragePoolPolicy()
	switch policy {
	case sv1.RioOSLocalNewPool:
		return b.createLocalPool()
	case sv1.RioOSRemoteCephOSD:
		return b.createRemotePool()
	}
	return fmt.Errorf("Unsupported storage pool policy %v (Note: You must configure [%s] . Refer %s)", policy, dstrings.Join([]string{sv1.RioOSLocalNewPool, sv1.RioOSRemoteCephOSD}, ", "), apihelpers.RioOSAdminReferenceURL)
}

func (b *rbdMounter) createLocalPool() error {
	mn, err := install.Get(apihelpers.RioOSDefaultIntallManager)
	if err != nil {
		return err
	}
	manager, ok := mn.(install.Storage)
	if !ok {
		return fmt.Errorf("Unable to perform rbd actions as no Urknall provisioner for the storage (%s) was found.", apihelpers.RioOSDefaultIntallManager)
	}

	if len(b.storagePool.StorageInfo.Disks) <= 0 {
		return fmt.Errorf("Storage disk empty")
	}

	if b.storage.Status == nil || !b.storage.Status.IsConditionTrue(sv1.CephClusterInitialized) {
		if b.storage.Status == nil {
			b.storage.Status = &sv1.Status{Conditions: []sv1.Condition{}}
		}
		cond := sv1.Condition{Type: sv1.CephClusterInitialized, Status: sv1.ConditionTrue}

		err = manager.DeployStorage(b.localStorage())
		if err != nil {
			cond.Status = sv1.ConditionFalse
			cond.Message = err.Error()
			b.storage.Status.Conditions = append(b.storage.Status.Conditions, cond)
			return err
		}
		b.storage.Status.Conditions = append(b.storage.Status.Conditions, cond)
	}
	apiclient := b.plugin.host.GetAranClient()
	return manager.AddClusterDisks(b.localStorage(), apiclient)
}

func (b *rbdMounter) createRemotePool() error {
	mn, err := install.Get(apihelpers.RioOSDefaultIntallManager)
	if err != nil {
		return err
	}
	manager, ok := mn.(install.Storage)
	if !ok {
		return fmt.Errorf("Unable to perform rbd actions as no Urknall provisioner for the storage (%s) was found.")
	}
	if b.storage.Status == nil || !b.storage.Status.IsConditionTrue(sv1.CephClusterInitialized) {
		err = manager.DeployStorage(b.localStorage())
		if err != nil {
			return err
		}
	}
	apiclient := b.plugin.host.GetAranClient()
	storages := []apihelpers.Storage{}
	for id, poolDisks := range b.storagePool.RemoteStorageDisks {
		disks := make([]apihelpers.Disk, 0)
		for _, d := range poolDisks {
			disks = append(disks, apihelpers.Disk{
				Disk: d,
			})
		}
		storages = append(storages, apihelpers.Storage{
			Id:    id,
			Type:  sv1.RBD,
			Disks: disks,
		})
	}

	clusterId := b.storage.Parameters[sv1.RioOSCephClusterUUID]
	hostname, _ := os.Hostname()
	ins := &apihelpers.Installer{
		HostAccessor: apihelpers.HostAccessor{
			Host:     sv1.DefaultHost,
			Username: b.storage.Parameters[sv1.RioosCephUsername],
		},
		HostName:  hostname,
		Storages:  storages,
		ClusterId: clusterId,
	}

	return manager.AddClusterDisks(ins, apiclient)

}

func (b *rbdMounter) localStorage() *apihelpers.Installer {
	disks := make([]apihelpers.Disk, 0)
	for _, d := range b.storage.StorageInfo.Disks {
		disks = append(disks, apihelpers.Disk{
			Disk:  d.Disk,
			Type:  d.Type,
			Point: d.Mounted,
			Size:  d.Size,
		})
	}

	clusterId := b.storage.Parameters[sv1.RioOSCephClusterUUID]
	storages := []apihelpers.Storage{
		{
			Id:    b.storage.Id,
			Type:  sv1.RBD,
			Disks: disks,
		},
	}
	hostname, _ := os.Hostname()
	return &apihelpers.Installer{
		HostAccessor: apihelpers.HostAccessor{
			Host:     sv1.DefaultHost,
			Username: b.storage.Parameters[sv1.RioosCephUsername],
		},
		HostName:  hostname,
		Storages:  storages,
		ClusterId: clusterId,
	}
}

func (b *rbdMounter) GrandAccess(hostIPs []string) error {
	content, err := file.LoadData(filepath.Join(rootPath, secretKeyName))
	if err != nil {
		return err
	}
	secret := v1.NewSecret(v1.SecretTypeBasicAuth, apihelpers.FormObjectMeta(b.storage, b.storage.Id, sv1.RioosCephSecretKey))
	secret.Data = map[string]string{sv1.RioosCephSecretKey: string(content)}
	secret, err = b.plugin.host.GetAranClient().CoreV1().Secrets("").Create(secret)
	if err != nil {
		return fmt.Errorf("Failed to create secret. This will result in ceph clients can't communicate with ceph cluster. err %v", err)
	}
	glog.V(4).Info("Secret successfully created (%s)", secret)

	b.storage.Parameters[sv1.RioosCephAdminSecret] = secret.Id
	if storage, err := b.plugin.host.GetAranClient().StorageV1().Storages().Update(b.storage); err != nil {
		return fmt.Errorf("Failed to update storage data (%s) %s", storage, err)
	}
	return nil
}

func (b *rbdMounter) RemoveAccess(hostIPs []string) error {
	return fmt.Errorf("Not yet implemented")

}

// checks storagepool health state
func (b *rbdMounter) HealthState() (bool, string) {
	return false, "NotOK"
}

func (b *rbdMounter) CreateImage(srcPath, srcName string) (string, error) {
	return "", fmt.Errorf("Not yet implemented")
}

func getVolumeSource(
	spec *volume.Spec) (*v1.RBDVolumeSource, bool, error) {
	if spec.Volume != nil && spec.Volume.RBD != nil {
		return spec.Volume.RBD, spec.Volume.RBD.ReadOnly, nil
	} else if spec.PersistentVolume != nil &&
		spec.PersistentVolume.Spec.RBD != nil {
		return spec.PersistentVolume.Spec.RBD, spec.ReadOnly, nil
	}

	return nil, false, fmt.Errorf("Spec does not reference a RBD volume type")
}

func parseAssemblySecret(assembly *v1.Assembly, secretName string, aranClient clientset.Interface) (string, error) {
	secret, err := volutil.GetSecretForAssembly(assembly, secretName, aranClient)
	if err != nil {
		glog.Errorf("failed to get secret from [%q/%q]", assembly.Namespace, secretName)
		return "", fmt.Errorf("failed to get secret from [%q/%q]", assembly.Namespace, secretName)
	}
	return parseSecretMap(secret)
}

func parsePVSecret(namespace, secretName string, aranClient clientset.Interface) (string, error) {
	secret, err := volutil.GetSecretForPV(namespace, secretName, sv1.RBD, aranClient)
	if err != nil {
		glog.Errorf("failed to get secret from [%q/%q]", namespace, secretName)
		return "", fmt.Errorf("failed to get secret from [%q/%q]", namespace, secretName)
	}
	return parseSecretMap(secret)
}

// parseSecretMap locates the secret by key name.
func parseSecretMap(secretMap map[string]string) (string, error) {
	if len(secretMap) == 0 {
		return "", fmt.Errorf("empty secret map")
	}
	secret := ""
	for k, v := range secretMap {
		if k == secretKeyName {
			return v, nil
		}
		secret = v
	}
	// If not found, the last secret in the map wins as done before
	return secret, nil
}
