/* Copyright (c) 2017 RioCorp Inc.  */

// Package app makes it easy to create a storage server for various contexts.
package app

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/nodelet/storagehandshake"

)

func (ns *nodeServer) startStorageClientController(done <-chan struct{}, nodeID string) error {
	glog.V(4).Infof("Storage controller watch node id (%s) jobs ",nodeID)
		dc, err := storagehandshake.NewStorageHandshakeManager(
			ns.informerFactory.Datacenter().V1().Datacenters(),
			ns.volumePlugins,
			ns.aranClient,
			ns.server.NodeStatusUpdateFrequency.Duration,
		)
		if err != nil {
			return fmt.Errorf("failed to bootstrap datacenter node storage manager: %v", err)
		}

		go dc.Run(done)

		return nil
}
