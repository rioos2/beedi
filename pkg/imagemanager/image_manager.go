/* Copyright (c) 2017 RioCorp Inc. */

package imagemanager

import (
	"fmt"
	"time"
  "strings"

	"github.com/golang/glog"
  metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
  sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	pkgutil "gitlab.com/rioos/beedi/pkg/util"
	wget "gitlab.com/rioos/beedi/pkg/util/godownload"
	vol "gitlab.com/rioos/beedi/pkg/volume"
  libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
)

type ImageManager interface {
	CreateImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error)
}

type ImageService interface {
	ImageManager
	// // DownloadImage downloads an tar.gz/gzip image from remote server to local
	// DownloadImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error)

	PushImage(outpath string, plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error)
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

type downloader struct {
}

type imageManager struct {
	services            map[corev1.PlanCategory]ImageService
	aranClient          clientset.Interface
	volumePluginMgr     vol.VolumePluginMgr
	createRetryCount    int
	createRetryInterval time.Duration
}

const (
	// createRetry specifies how many times storlet retries when posting new image storage failed.
	createImageRetry    = 5
	createRetryInterval = 15 * time.Second
	DOCKER              = "docker"
	RKT                 = "rkt"
	LIBVIRT             = "libvirt"
)

func NewImageServer(
	aranClient clientset.Interface,
	volumePlugins []vol.VolumePlugin,
  dockerClient  libdocker.Interface,
) (ImageManager, error) {

	im := &imageManager{
		aranClient:       aranClient,
		createRetryCount: createImageRetry,
	}

	if err := im.volumePluginMgr.InitPlugins(volumePlugins, im); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for Storage Job Manager: %v", err)
	}

	im.services = map[corev1.PlanCategory]ImageService{
		corev1.PlanDockerContainer: NewDockerImageService(dockerClient),
		corev1.PlanLibvirtImage:    im,
	}

	return im, nil
}

func (im *imageManager) CreateImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error) {
	var imageUrl string
	outpath, err := im.downloadImage(plan, pullSecrets)
	if err != nil {
		return imageUrl, err
	}
	service, err := im.findImageService(plan.Category)
	if err != nil {
		return imageUrl, err
	}

  imageUrl, err = service.PushImage(outpath, plan, pullSecrets)
  if err != nil {
    return imageUrl, err
  }

	return imageUrl, nil
}

func (im *imageManager) findImageService(driver corev1.PlanCategory) (ImageService, error) {
	if service, found := im.services[driver]; found {
		return service, nil
	}
	return nil, fmt.Errorf("unable to find image service (%s) ", driver)
}

func (im *imageManager) PushImage(outpath string, plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error) {
	return "", nil
}

func (im *imageManager) downloadImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error) {
	url := plan.DownloadUrl()
	image := plan.ImageName()
	gd := &wget.GoDownload{}
	opt := &wget.Options{
		Outpath: fmt.Sprintf("/var/tmp/rioos/%s.tar.gz", image),
		// Alwaysnew: true,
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


func (im *imageManager) createImageStore(stg *sv1.Storage, stgPool *sv1.StoragePool) error {
	plugin, err := im.findProvisionablePlugin(stg.Type)
	if err != nil {
		// ac.eventRecorder.Event(stg, v1.EventTypeWarning, events.ProvisioningFailed, err.Error())
		// The controller will retry provisioning the volume in every
		// syncVolume() call.
		return fmt.Errorf("error finding provisioning plugin for storage %s: %v", storageToStorageKey(stg), err)
	}
	imager, err := plugin.NewImageStore(&vol.Spec{Storage: stg, StoragePool: stgPool})
	if err != nil {
		return fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
	}

	var createErr error
	for i := 0; i < im.createRetryCount; i++ {
		createErr = imager.CreateImage()
		if createErr == nil {
			// Delete succeeded
			glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return nil
		}
		// if !created {
		// 	// This is unreachable code, the volume was provisioned by an
		// 	// internal plugin and therefore there MUST be an internal
		// 	// plugin that deletes it.
		// 	glog.Errorf("Error finding internal imager for volume plugin %q", plugin.GetPluginName())
		// 	break
		// }
		// Push image failed, try again after a while.
		glog.V(3).Infof("failed to push image to storage %q: %v", stg.Name, createErr)
		time.Sleep(im.createRetryInterval)
	}

	return fmt.Errorf("failed to push image to storage %q: %v", stg.Name, createErr)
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

func storageToStorageKey(stg *sv1.Storage) string {
	return toKey(stg.HostIP, string(stg.Type))
}

func toKey(host, name string) string {
	return fmt.Sprintf("%s/%s", host, name)
}
