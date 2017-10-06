/* Copyright (c) 2017 RioCorp Inc.  */

// Package app makes it easy to create a storage server for various contexts.
package app

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/pkg/nodelet/client"
	"gitlab.com/rioos/beedi/pkg/nodelet/datacenter"
	"gitlab.com/rioos/beedi/pkg/nodelet/storagepool"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/clientcmd"
  vol "gitlab.com/rioos/beedi/pkg/volume"
	"math/rand"
	"time"
	"net"
	"net/http"
	"strconv"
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
	// aranClient, err := getAranClient(s)
	// if err != nil {
	// 	return fmt.Errorf("failed to get api server client: %v", err)
	// }

	beediconfig, err := clientcmd.BuildConfigFromFlags(s.APIServerList[0], "")
	if err != nil {
		return err
	}

	// Set the ContentType of the requests from Rioos client
	beediconfig.ContentConfig.ContentType = s.ContentType
	// Override beediconfig qps/burst settings from flags
	beediconfig.QPS = float32(s.RioosAPIQPS)
	beediconfig.Burst = int(s.RioosAPIBurst)
	_, err = clientset.NewForConfig(restclient.AddUserAgent(beediconfig, "storage-server"))
	if err != nil {
		glog.Fatalf("Invalid API configuration: %v", err)
	}
	clientBuilder := client.SimpleNodeletClientBuilder{beediconfig}
	// Function to build the rioos client object
	client := func(serviceAccountName string) clientset.Interface {
		return clientBuilder.ClientOrDie(serviceAccountName)
	}
	versionedClient := client("shared-informers")

	sharedInformers := informers.NewSharedInformerFactory(versionedClient, resyncPeriod(s)())

	ctx := &storageContext{
		informerFactory:       sharedInformers,
		volumePlugins:         ProbeVolumePlugins(),
		aranClient:            clientBuilder.ClientOrDie("storage-server"),
		isStorage:             s.StorageNode,
		statusUpdateFrequency: s.NodeStatusUpdateFrequency.Duration,
	}

	// Start the external controller manager server
	go func() {
		mux := http.NewServeMux()
		server := &http.Server{
			Addr:    net.JoinHostPort(s.Address, strconv.Itoa(int(s.Port))),
			Handler: mux,
		}
		glog.Fatal(server.ListenAndServe())
	}()


	sharedInformers.Start(stop)

	if s.StorageNode {
		err = ctx.runStorageController(stop)
		glog.V(4).Infof("========runStorage Controller========started============================== %v",err)
	}



	err = ctx.runDatacenterController(stop)
glog.V(4).Infof("==============runDatacenterController================================ %v",err)
glog.Fatalf("error running controllers: %v", err)
panic("unreachable")
glog.V(4).Infof("=============sharedInformers-started=================================")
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
