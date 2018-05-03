// Copyright (c) 2018 Rio Advancement Inc.

package storlet

import (
	"fmt"

	pp "gitlab.com/rioos/beedi/pkg/beautify"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"

	"github.com/golang/glog"
)

// WaitForCacheSyncMap is a wrapper around cache.WaitForCacheSyncMap that generates log messages
// indicating that the controller identified by controllerName is waiting for syncs with specific name, followed by
// either a successful or failed sync.
func WaitForCacheSyncMap(controllerName string, stopCh <-chan struct{}, cacheSyncs cache.InformerSyncedMap) bool {
	glog.Infof("Waiting for caches to sync for (%s) controller", controllerName)
	if cacheSyncs == nil {
		glog.Infof("Nothing to wait for sync for (%s) controller", controllerName)
		return true
	}
	if !cache.WaitForCacheSyncMap(controllerName, stopCh, cacheSyncs) {

		utilruntime.HandleError(fmt.Errorf("Unable to sync caches for %s controller", controllerName))
		return false
	}

	glog.Infof(pp.Colorfy(fmt.Sprintf("Caches are synced for (%s) controller", controllerName), "cyan", "", "bold"))
	return true
}
