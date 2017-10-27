/* Copyright (c) 2017 RioCorp Inc.  */

// Package app makes it easy to create a storage server for various contexts.
package app

import (
	"fmt"
	// "github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/nodelet/storagehandshake"
  vol "gitlab.com/rioos/beedi/pkg/volume"
	"math/rand"
	"time"
)

type storageContext struct {
	informerFactory       informers.SharedInformerFactory
	volumePlugins         []vol.VolumePlugin
	aranClient            clientset.Interface
	statusUpdateFrequency time.Duration
}


func newStorageContext(s *options.NodeletServer) (*storageContext, error) {
	aranClient, err := getAranClient(s)
	if err != nil {
		return nil, fmt.Errorf("failed to get api server client: %v", err)
	}

	sharedInformers := informers.NewSharedInformerFactory(aranClient, resyncPeriod(s)())

	ctx := &storageContext{
		informerFactory:       sharedInformers,
		volumePlugins:         ProbeVolumePlugins(),
		aranClient:            aranClient,
		statusUpdateFrequency: s.NodeStatusUpdateFrequency.Duration,
	}
	return ctx, nil
}

func (s *storageContext) runDatacenterController(stop <-chan struct{}) error {
	dc, err := storagehandshake.NewStorageHandshakeManager(
		s.informerFactory.Datacenter().V1().Datacenters(),
		s.volumePlugins,
		s.aranClient,
		s.statusUpdateFrequency,
	)
	if err != nil {
		return fmt.Errorf("failed to bootstrap datacenter node storage manager: %v", err)
	}

	go dc.Run(stop)

  return nil
}

// resyncPeriod computes the time interval a shared informer waits before resyncing with the api server
func resyncPeriod(s *options.NodeletServer) func() time.Duration {
	return func() time.Duration {
		factor := rand.Float64() + 1
		return time.Duration(float64(s.MinResyncPeriod.Nanoseconds()) * factor)
	}
}
