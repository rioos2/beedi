/* Copyright (c) 2017 RioCorp Inc. */

package storage
/*
import (
	"fmt"
	// "net"
	"strings"
	"sync"
  //
	"github.com/golang/glog"
	// "k8s.io/api/core/v1"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/types"
	utilerrors "k8s.io/apimachinery/pkg/util/errors"
	"k8s.io/apimachinery/pkg/util/validation"
	// "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	sv1 "k8s.io/api/storage/v1"
)


// StorageOptions contains option information about a volume.
type StorageOptions struct {
	StorageName string

	storage *sv1.StorageClass
	// Unique name of RioOS cluster.
	ClusterName string
	// Tags to attach to the real volume in the cloud provider - e.g. AWS EBS
	CloudTags *map[string]string
	// Volume provisioning parameters from StorageClass
	Parameters map[string]string
}


type StoragePlugin interface {
	// Name returns the plugin's name.  Plugins must use namespaced names
	// such as "example.com/volume" and contain exactly one '/' character.
	// The "riocorp.io" namespace is reserved for plugins which are
	// bundled with rioos.
	GetPluginName() string
	// // CanSupport tests whether the plugin supports a given volume
	// // specification from the API.  The spec pointer should be considered
	// // const.
	// CanSupport(spec *Spec) bool

}


// VolumePluginMgr tracks registered plugins.
type VolumePluginMgr struct {
	mutex   sync.Mutex
	plugins map[string]VolumePlugin
	// Host    VolumeHost
}



// InitPlugins initializes each plugin.  All plugins must have unique names.
// This must be called exactly once before any New* methods are called on any
// plugins.
func (pm *VolumePluginMgr) InitPlugins(plugins []VolumePlugin, host VolumeHost) error {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	pm.Host = host
	if pm.plugins == nil {
		pm.plugins = map[string]VolumePlugin{}
	}

	allErrs := []error{}
	for _, plugin := range plugins {
		name := plugin.GetPluginName()
		if errs := validation.IsQualifiedName(name); len(errs) != 0 {
			allErrs = append(allErrs, fmt.Errorf("volume plugin has invalid name: %q: %s", name, strings.Join(errs, ";")))
			continue
		}

		if _, found := pm.plugins[name]; found {
			allErrs = append(allErrs, fmt.Errorf("volume plugin %q was registered more than once", name))
			continue
		}
		err := plugin.Init(host)
		if err != nil {
			glog.Errorf("Failed to load volume plugin %s, error: %s", plugin, err.Error())
			allErrs = append(allErrs, err)
			continue
		}
		pm.plugins[name] = plugin
		glog.V(1).Infof("Loaded volume plugin %q", name)
	}
	return utilerrors.NewAggregate(allErrs)
}

// // FindPluginBySpec looks for a plugin that can support a given volume
// // specification.  If no plugins can support or more than one plugin can
// // support it, return error.
// func (pm *VolumePluginMgr) FindPluginBySpec(spec *Spec) (VolumePlugin, error) {
// 	pm.mutex.Lock()
// 	defer pm.mutex.Unlock()
//
// 	matches := []string{}
// 	for k, v := range pm.plugins {
// 		if v.CanSupport(spec) {
// 			matches = append(matches, k)
// 		}
// 	}
// 	if len(matches) == 0 {
// 		return nil, fmt.Errorf("no volume plugin matched")
// 	}
// 	if len(matches) > 1 {
// 		return nil, fmt.Errorf("multiple volume plugins matched: %s", strings.Join(matches, ","))
// 	}
// 	return pm.plugins[matches[0]], nil
// }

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
	return pm.plugins[matches[0]], nil
}
*/
