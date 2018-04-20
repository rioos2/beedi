package volume

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

var (
	ErrImageNotFound = errors.New("image not found")
)

type FileInfo struct {
	// File Name
	Name string
	// File Location for fs/nfs ; Parent_name for rbd
	Source string
	// Linux fs / nfs / rbd / cephfs
	FileSystem string
	FileMode   uint32
	// Size in bytes
	Size uint64
}

// Provisioner is an interface that creates templates for PersistentVolumes
// and can create the volume as a new resource in the infrastructure provider.
type Connector interface {
	// Provision creates the resource by allocating the underlying volume in a
	// storage system. This method should block until completion and returns
	// PersistentVolume representing the created storage resource.
	Connect() (bool, error)

	DockerRootChange(migrate bool) error

	Clone(source, dest, id string) (string, error)

	Resize(dest, size string) (string, error)

	Remove(source string) error

	IsExist(source string) error

	Stat(image string) (FileInfo, error)

	DiskCluster() error

	GrandAccess(hostIPs []string) error

	RemoveAccess(hostIPs []string) error
	// checks storagepool health state
	HealthState() (bool, string)
}

type ImageStore interface {
	CreateImage(srcPath, srcName string) (string, error)
}

// Provisioner is an interface that creates templates for PersistentVolumes
// and can create the volume as a new resource in the infrastructure provider.
type Cloner interface {
	// Provision creates the resource by allocating the underlying volume in a
	// storage system. This method should block until completion and returns
	// PersistentVolume representing the created storage resource.
	Clone(source, dest string) (bool, error)

	// NewConnector creates a new volume.Mounter from an API specification.
	// Ownership of the spec pointer in *not* transferred.
	// - spec: The v1.Volume spec
	// - pod: The enclosing pod

}

// ProvisionableVolumePlugin is an extended interface of VolumePlugin and is
// used to create volumes for the cluster.
type ProvisionableStoragePlugin interface {
	// StoragePlugin
	VolumePlugin
	// NewProvisioner creates a new volume.Provisioner which knows how to
	// create PersistentVolumes in accordance with the plugin's underlying
	// storage provider
	// NewConnector(options StorageOptions) (Connector, error)
	NewConnector(spec *Spec) (Connector, error)

	NewImageStore(spec *Spec) (ImageStore, error)

	CanSupportServer() bool

	CanSupportClient() bool

	State() (bool, string)
}

// FindStoragePluginByName fetches  a persistent volume plugin by name.  If
// no plugin is found, returns error.
func (pm *VolumePluginMgr) FindStoragePluginByName(name string) (ProvisionableStoragePlugin, error) {
	volumePlugin, err := pm.FindPluginByName(name)
	if err != nil {
		return nil, err
	}
	if reflect.ValueOf(volumePlugin).IsNil() {
		return nil, fmt.Errorf("storage %s plugin nil", name)
	}

	if provisionableVolumePlugin, ok := volumePlugin.(ProvisionableStoragePlugin); ok {
		return provisionableVolumePlugin, nil
	}
	return nil, fmt.Errorf("no provisionable volume plugin matched")
}

func (pm *VolumePluginMgr) GetStoragePlugins() []string {
	plugins := []string{}
	for key, _ := range pm.plugins {
		plugins = append(plugins, key)
	}
	return plugins
}

// FindPluginByName fetches a plugin by name or by legacy name.  If no plugin
// is found, returns error.
func (pm *VolumePluginMgr) FindPluginByName(name string) (VolumePlugin, error) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	// Once we can get rid of legacy names we can reduce this to a map lookup.
	matches := []string{}
	for k, v := range pm.plugins {
		if v.GetPluginName() == name {
			matches = append(matches, k)
		}
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no volume plugin matched")
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("multiple volume plugins matched: %s", strings.Join(matches, ","))
	}
	plug, ok := pm.plugins[matches[0]]
	if ok {
		return plug, nil
	}
	return nil, fmt.Errorf("there is no no matche plugin %s", name)
}
