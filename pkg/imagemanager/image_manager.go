/* Copyright (c) 2018 Rio Advancement Inc. */

package imagemanager

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	libdocker "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	pkgutil "gitlab.com/rioos/beedi/pkg/util"
	pkgdir "gitlab.com/rioos/beedi/pkg/util/dir"
	wget "gitlab.com/rioos/beedi/pkg/util/godownload"
	pkgtorr "gitlab.com/rioos/beedi/pkg/util/torr"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilwait "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

type ImageManager interface {
	//  DownloadImage downloads an tar.gz/gzip image from remote server to local storage
	// and push that into storage registry
	CreateImage(img *ImageCreateRequest) error
}

type ImageService interface {
	ImageManager

	// DownloadImage(plan *corev1.PlanFactory, pullSecrets []corev1.Secret) (string, error)

	PushImage(outpath string, img *ImageCreateRequest) error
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
	clientConfig        restclient.Config
	httpClient          *http.Client
}

const (
	// createRetry specifies how many times storlet retries when posting new image storage failed.
	createImageRetry        = 5
	createRetryInterval     = 5 * time.Second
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
	clientConfig restclient.Config,
) (ImageManager, error) {

	im := &imageManager{
		aranClient:          aranClient,
		createRetryCount:    createImageRetry,
		createRetryInterval: createRetryInterval,
		tempImageStore:      tempImageStore,
		clientConfig:        clientConfig,
	}

	transport, err := restclient.TransportFor(&im.clientConfig)
	if err != nil {
		return nil, err
	}

	var httpClient *http.Client
	if transport != http.DefaultTransport {
		httpClient = &http.Client{Transport: transport}
		if im.clientConfig.Timeout > 0 {
			httpClient.Timeout = im.clientConfig.Timeout
		}
	}

	im.httpClient = httpClient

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
		return err
	}

	return nil
}

func (im *imageManager) findImageService(driver corev1.PlanCategory) (ImageService, error) {
	if service, found := im.services[driver]; found {
		return service, nil
	}
	return nil, fmt.Errorf("Unable to find image service (%s) supported services [%v]. Refer %s", driver, corev1.SupportedPlanCategory, apihelpers.RioOSAdminReferenceURL)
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
				// // temp fix until error message parsing
				// strings.Contains(err.Error(), NoRecordFoundError)
				if storage.Type == sv1.LocalStorage && len(pools.Items) <= 0 {
					glog.V(4).Infof("Local storage (%s) doesn't have any pools : Use default pool ", img.StorageConnectorId)
					spool := sv1.StoragePool{
						ConnectorId: img.StorageConnectorId,
						Id:          sv1.DefaultPoolDir,
					}
					pools.Items = append(pools.Items, spool)
				} else {
					return err
				}
			}
			destName := img.Plan.ImageNameWithExtension()
			for _, pool := range pools.Items {
				destPath, err := im.createImageStore(srcPath, destName, storage, &pool)
				if err != nil {
					errs = append(errs, err)
				}
			}
		} else {
			return fmt.Errorf("Unsupported image format %s", corev1.DeviceType(srcPath))
		}
	} else {
		return fmt.Errorf("Source tar has more than one files")
	}

	if len(errs) <= 0 {
		return nil
	}

	return fmt.Errorf("Errors while creating plan factory image : %v", errs)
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

	run := func() (bool, error) {
		downloadErr := gd.Download(url, opt)
		downloaded, _ := pkgutil.FileExists(opt.Outpath)
		if downloadErr == nil && downloaded {
			// Download succeeded
			glog.V(4).Infof("Download image [%s]: %s succeeded", image, opt.Outpath)
			return downloaded, nil
		}
		glog.Errorf("Error downloading image %s from %s : %v", image, url, downloadErr)
		return false, downloadErr
	}

	err := utilwait.Poll(im.createRetryInterval, (im.createRetryInterval * time.Duration(im.createRetryCount)), run)
	if err != nil {
		return opt.Outpath, fmt.Errorf("Failed to downloading image (%q)  err: %v", plan.Name, err)
	}

	return opt.Outpath, nil

}

func (im *imageManager) createImageStore(srcPath, imageName string, stg *sv1.Storage, stgPool *sv1.StoragePool) (string, error) {
	plugin, err := im.findProvisionablePlugin(stg.Type)
	if err != nil {
		return "", fmt.Errorf("Unsupported storage plugin (%s), supported [%v], Refer %s", storageToStorageKey(stg), sv1.SupportedStorages, apihelpers.RioOSAdminReferenceURL)
	}
	imager, err := plugin.NewImageStore(&vol.Spec{Storage: stg, StoragePool: stgPool})
	if err != nil {
		return "", fmt.Errorf("error get new storage connector %s: %v", storageToStorageKey(stg), err)
	}
	var filePath string
	var createErr error
	run := func() (bool, error) {
		filePath, createErr = imager.CreateImage(srcPath, imageName)
		if createErr == nil {
			glog.V(4).Infof("Image pushed to storage [%s]: successfully", storageToStorageKey(stg), stg.Name)
			return true, nil
		}
		glog.V(4).Infof("Failed to push image to storage err : %v", err)
		return false, err
	}

	err = utilwait.Poll(im.createRetryInterval, (im.createRetryInterval * time.Duration(im.createRetryCount)), run)
	if err != nil {
		return filePath, fmt.Errorf("Failed to push image to storage max retries exceeds err: %v", err)
	}

	return filePath, nil
}

func (im *imageManager) getStorage(id string) (*sv1.Storage, error) {
	return im.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
}

func (im *imageManager) getStoragePools(connector_id string) (*sv1.StoragePoolList, error) {
	return im.aranClient.StorageV1().StoragePools().List(connector_id)
}

func (im *imageManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	plugin, err := im.volumePluginMgr.FindStoragePluginByName(stgtype.String())
	if err != nil {
		if !strings.HasPrefix(stgtype.String(), "rioos_sh/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("Storage type doesn't have prefix rioos_sh/")
		}
		return nil, err
	}
	return plugin, nil
}

func (im *imageManager) Cleanup(path string) error {
	glog.V(4).Infof("Cleanup tar (%s) OK\n", path)
	if _, err := os.Stat(path); err == nil {
		if err = os.Remove(path); err != nil {
			return err
		}
	}
	glog.V(4).Infof("Cleanup tar (%s) OK\n", path)
	return nil
}

func storageToStorageKey(stg *sv1.Storage) string {
	return toKey(stg.HostIP, string(stg.Type))
}

func toKey(host, name string) string {
	return fmt.Sprintf("%s/%s", host, name)
}
