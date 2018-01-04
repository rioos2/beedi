/* Copyright (c) 2017 RioCorp Inc. */

package imagemanager

import (
	"fmt"
	"strings"
	"time"
	"path/filepath"
	"path"
	"os"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	// dockertypes "github.com/docker/engine-api/types"
	pkgutil "gitlab.com/rioos/beedi/pkg/util"
	pkgdir "gitlab.com/rioos/beedi/pkg/util/dir"
	wget "gitlab.com/rioos/beedi/pkg/util/godownload"
	pkgtorr "gitlab.com/rioos/beedi/pkg/util/torr"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type ImageManager interface {
	//  DownloadImage downloads an tar.gz/gzip image from remote server to local storage
	// and push that into storage registry
	CreateImage(img *ImageCreateRequest)  error
}

type ImageService interface {
	ImageManager

	// DownloadImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error)

	PushImage(outpath string, img *ImageCreateRequest)  error
	// // PullImage pulls an image from the network to local storage using the supplied
	// // secrets if necessary. It returns a reference (digest or ID) to the pulled image.
	// PullImage(image ImageSpec, pullSecrets []corev1.Secret) (string, error)
	// // GetImageRef gets the reference (digest or ID) of the image which has already been in
	// // the local storage. It returns ("", nil) if the image isn't in the local storage.
	// GetImageRef(image ImageSpec) (string, error)
	// // Gets all images currently on the machine.
	// ListImages() ([]Image, error)
	// // Removes the specified image.
	// RemoveImage(image ImageSpec) error
	// // Returns Image statistics.
	// ImageStats() (*ImageStats, error)

}

type ImageCreateRequest struct {
	Plan               *corev1.PlanFactory
	StorageConnectorId string
	Secrets            []corev1.Secret
}

type downloader struct {
}

type imageManager struct {
	services            map[corev1.PlanCategory]ImageService
	aranClient          clientset.Interface
	volumePluginMgr     vol.VolumePluginMgr
	tempImageStore      string
	createRetryCount    int
	createRetryInterval time.Duration
}

const (
	// createRetry specifies how many times storlet retries when posting new image storage failed.
	createImageRetry        = 5
	createRetryInterval     = 15 * time.Second
	DOCKER                  = "docker"
	RKT                     = "rkt"
	LIBVIRT                 = "libvirt"
	defaultTempLocalStorage = "/var/tmp/rioos/"
)

func NewImageServer(
	aranClient clientset.Interface,
	volumePlugins []vol.VolumePlugin,
	dockerClient libdocker.Interface,
	tempImageStore string,
) (ImageManager, error) {

	im := &imageManager{
		aranClient:       aranClient,
		createRetryCount: createImageRetry,
		tempImageStore:   tempImageStore,
	}

	if err := im.volumePluginMgr.InitPlugins(volumePlugins, im); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for Storage Job Manager: %v", err)
	}

	im.services = map[corev1.PlanCategory]ImageService{
		corev1.PlanDockerContainer: NewDockerImageService(dockerClient),
		corev1.PlanLibvirtImage:    im,
	}

	if len(im.tempImageStore) <= 0 {
		im.tempImageStore = defaultTempLocalStorage
	}

	return im, nil
}

func (im *imageManager) CreateImage(img *ImageCreateRequest) error {
	outpath, err := im.downloadImage(img.Plan, img.Secrets)
	if err != nil {
		return err
	}
	defer im.Cleanup(outpath)

	service, err := im.findImageService(img.Plan.Category)
	if err != nil {
		return err
	}

	 err = service.PushImage(outpath, img)
	if err != nil {
		return  err
	}

	return nil
}

func (im *imageManager) findImageService(driver corev1.PlanCategory) (ImageService, error) {
	if service, found := im.services[driver]; found {
		return service, nil
	}
	return nil, fmt.Errorf("unable to find image service (%s) ", driver)
}

func (im *imageManager) PushImage(outpath string, img *ImageCreateRequest) error {
	tempDir := filepath.Join(path.Dir(outpath), img.Plan.Id[:5])
	torr := pkgtorr.NewTorr(outpath, tempDir)
	defer im.Cleanup(tempDir)
	if err := torr.Untar(); err != nil {
		return err
	}
	var errs []error
	files, err := pkgdir.ListFiles(tempDir)
	if err != nil {
		return err
	}
	if len(files) == 1 {
		srcPath := files[0]
		if corev1.DeviceType(srcPath) != "" {
			storage, err := im.getStorage(img.StorageConnectorId)
			if err != nil {
				return err
			}
			pools, err := im.getStoragePools(img.StorageConnectorId)
			if err != nil {
				return err
			}
			destName := img.Plan.ImageNameWithExtension()
			for _, pool := range pools.Items {
				destPath, err := im.createImageStore(srcPath, destName, storage, &pool)
				if err != nil {
					errs = append(errs, err)
					// return destPath, err
				}
				glog.V(4).Infof("plan factory image created successfully %s",destPath)
			}
		} else {
			return fmt.Errorf("un supported image format %s", corev1.DeviceType(srcPath))
		}
	} else {
		return fmt.Errorf("source tar has more than one files")
	}

  if len(errs) <= 0 {
		return nil
	}

	return fmt.Errorf("error while creating plan factory image : %v",errs)
}

func (im *imageManager) downloadImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error) {
	var url, image, extn string
	url = plan.DownloadUrl()
	image = plan.ImageName()
	gd := &wget.GoDownload{}
	extn = plan.MarketImageExtension()
	opt := &wget.Options{
		Outpath:   filepath.Join(im.tempImageStore, fmt.Sprintf("%s.%s", image, extn)),
		Alwaysnew: true,
	}

	var downloadErr error
	var downloaded bool
	for i := 0; i < im.createRetryCount; i++ {
		downloadErr := gd.Download(url, opt)
		downloaded, _ = pkgutil.FileExists(opt.Outpath)
		if downloadErr == nil && downloaded {
			// Download succeeded
			glog.V(4).Infof("Download image [%s]: cleaning volume %s succeeded", image, opt.Outpath)
			return opt.Outpath, nil
		}
		if !downloaded {
			// This is unreachable code, the volume was provisioned by an
			// internal plugin and therefore there MUST be an internal
			// plugin that deletes it.
			glog.Errorf("Error finding internal downloader for volume plugin %s", image)
			break
		}
		// Download failed, try again after a while.
		glog.V(3).Infof("failed to download image %q: %v", plan.Name, downloadErr)
		time.Sleep(im.createRetryInterval)
	}

	return opt.Outpath, fmt.Errorf("failed to downloading image %q: %v", plan.Name, downloadErr)
}

func (im *imageManager) createImageStore(srcPath, imageName string, stg *sv1.Storage, stgPool *sv1.StoragePool) (string, error) {
	plugin, err := im.findProvisionablePlugin(stg.Type)
	if err != nil {
		// ac.eventRecorder.Event(stg, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return "", fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
	imager, err := plugin.NewImageStore(&vol.Spec{Storage: stg, StoragePool: stgPool})
	if err != nil {
		return "", fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
	}
	var filePath string
	var createErr error
	for i := 0; i < im.createRetryCount; i++ {
		filePath, createErr = imager.CreateImage(srcPath,imageName)
		if createErr == nil {
			// Delete succeeded
			glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return filePath, nil
		}
		if len(filePath) <= 0 {
			// This is unreachable code, the volume was provisioned by an
			// internal plugin and therefore there MUST be an internal
			// plugin that deletes it.
			glog.Errorf("Error finding internal imager for volume plugin %q", plugin.GetPluginName())
			break
		}
		// Push image failed, try again after a while.
		glog.V(3).Infof("failed to push image to storage %q: %v", stg.Name, createErr)
		time.Sleep(im.createRetryInterval)
	}

	return filePath, fmt.Errorf("failed to push image to storage %q: %v", stg.Name, createErr)
}

func (im *imageManager) getStorage(id string) (*sv1.Storage, error) {
	return im.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
}

func (im *imageManager) getStoragePools(connector_id string) (*sv1.StoragePoolList, error) {
	return im.aranClient.StorageV1().StoragePools().List(connector_id)
}

func (im *imageManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	plugin, err := im.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "riocorp.io/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
		}
		return nil, err
	}
	return plugin, nil
}

func (im *imageManager) Cleanup(path string) error {
	glog.V(4).Infof("  cleanup tar (%s) OK\n", path)
	if _, err := os.Stat(path); err == nil {
		if err = os.Remove(path); err != nil {
			return err
		}
	}
	glog.V(4).Infof("  cleanup tar (%s) OK\n", path)
	return nil
}

func storageToStorageKey(stg *sv1.Storage) string {
	return toKey(stg.HostIP, string(stg.Type))
}

func toKey(host, name string) string {
	return fmt.Sprintf("%s/%s", host, name)
}
