/* Copyright (c) 2017 RioCorp Inc.  */

// Package app makes it easy to create a storage server for various contexts.
package app

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	// restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	// "gitlab.com/rioos/beedi/pkg/nodelet/client"
	"gitlab.com/rioos/beedi/pkg/nodelet/datacenter"
	"gitlab.com/rioos/beedi/pkg/nodelet/storagepool"
	"k8s.io/apimachinery/pkg/util/wait"
	// "k8s.io/client-go/tools/clientcmd"
  vol "gitlab.com/rioos/beedi/pkg/volume"
	"math/rand"
	"time"
	// "net"
	// "net/http"
	// "strconv"
	// "net/http/pprof"
)

type storageContext struct {
	informerFactory       informers.SharedInformerFactory
	volumePlugins         []vol.VolumePlugin
	aranClient            clientset.Interface
	isStorage             bool
	statusUpdateFrequency time.Duration
}

func runStorage(s *options.NodeletServer, stop <-chan struct{}) error {
	glog.V(4).Infof("==============================================")
	glog.V(4).Infof("           StorageServer starting....  ")
	glog.V(4).Infof("==============================================")
	aranClient, err := getAranClient(s)
	if err != nil {
		return fmt.Errorf("failed to get api server client: %v", err)
	}

	sharedInformers := informers.NewSharedInformerFactory(aranClient, resyncPeriod(s)())

	ctx := &storageContext{
		informerFactory:       sharedInformers,
		volumePlugins:         ProbeVolumePlugins(),
		aranClient:            aranClient,
		isStorage:             s.EnableStorelet,
		statusUpdateFrequency: s.NodeStatusUpdateFrequency.Duration,
	}

	if s.EnableStorelet {
		err = ctx.runStorageController(stop)
		glog.V(4).Infof("========runStorage Controller========started============================== %v",err)
	}



	err = ctx.runDatacenterController(stop)
glog.V(4).Infof("==============runDatacenterController================================ %v",err)
glog.V(4).Infof("=============sharedInformers-started=================================")
	sharedInformers.Start(stop)
 time.Sleep(wait.Jitter(5*time.Second, 1))
	return nil
}

func (s *storageContext) runStorageController(stop <-chan struct{}) error {
	sps, err := storagepool.NewStoragePoolServer(
		s.informerFactory.Storage().V1().StoragePools(),
		s.volumePlugins,
		s.aranClient,
		s.isStorage,
		s.statusUpdateFrequency,
	)
	if err != nil {
		return fmt.Errorf("failed to bootstrap stroage server: %v", err)
	}
	go sps.Run(stop)

  return nil
}

func (s *storageContext) runDatacenterController(stop <-chan struct{}) error {
	dc, err := datacenter.NewDatacenterNodeController(
		s.informerFactory.Datacenter().V1().Datacenters(),
		s.volumePlugins,
		s.aranClient,
		s.isStorage,
		s.statusUpdateFrequency,
	)
	if err != nil {
		return fmt.Errorf("failed to bootstrap stroage server: %v", err)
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
