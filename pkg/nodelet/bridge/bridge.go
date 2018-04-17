/* Copyright (c) 2018 Rio Advancement Inc. */

package bridge

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation"
	"strings"
	"sync"
)

type BridgeManager struct {
	mutex   sync.Mutex
	plugins map[string]BridgePlugin
}

func NewBridgeManager() *BridgeManager {
	return new(BridgeManager)
}

// InitPlugins initializes each plugin.  All plugins must have unique names.
// This must be called exactly once before any New* methods are called on any
// plugins.
func (bm *BridgeManager) InitPlugins(plugins []BridgePlugin) error {
	bm.mutex.Lock()
	defer bm.mutex.Unlock()

	if bm.plugins == nil {
		bm.plugins = map[string]BridgePlugin{}
	}

	allErrs := []error{}
	for _, plugin := range plugins {
		name := plugin.GetPluginName()
		if errs := validation.IsQualifiedVolumeName(name); len(errs) != 0 {
			allErrs = append(allErrs, fmt.Errorf("Bridge name (%s) has invalid characters. Allowed (%s)", name, strings.Join(errs, "; ")))
			continue
		}

		if _, found := bm.plugins[name]; found {
			allErrs = append(allErrs, fmt.Errorf("Bridge name %q was registered more than once", name))
			continue
		}

		bm.plugins[name] = plugin
		glog.V(1).Infof("Loaded bridge plugin %q", name)
	}
	return utilerrors.NewAggregate(allErrs)
}

func (br *BridgeManager) GetPlugins() map[string]BridgePlugin {
	return br.plugins
}

func (br *BridgeManager) GetPluginByName(name string) (BridgePlugin, error) {
	br.mutex.Lock()
	defer br.mutex.Unlock()

	if plugin, ok := br.plugins[name]; ok {
		return plugin, nil
	}
	return nil, fmt.Errorf("Plugin not initialized or supported")
}

func (br *BridgeManager) GetProvisionablePluginByName(name string) (BridgeProvisionable, error) {
	bridgePlugin, err := br.GetPluginByName(name)
	if err != nil {
		return nil, fmt.Errorf("Could not find bridge plugin by name: %s", name)
	}
	if bridgeProvisionable, ok := bridgePlugin.(BridgeProvisionable); ok {
		return bridgeProvisionable, nil
	}
	return nil, fmt.Errorf("no provisionable bridge plugin matched")
}

type BridgePlugin interface {
	IsNodeSupport() bool
	GetPluginName() string
}

type BridgeProvisionable interface {
	BridgePlugin
	NewBridgeGetter() BridgeGetter
}

type BridgeGetter interface {
	GetBridges() ([]v1.Bridge, error)
}
