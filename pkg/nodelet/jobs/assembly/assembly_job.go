/* Copyright (c) 2017 RioCorp Inc. */

package assembly

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/clone"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

var assemblyJob chan jobs.JobUpdate

func init() {
	assemblyJob = make(chan jobs.JobUpdate, 50)
}

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a Deployment job's status.
	statusUpdateRetries = 1
)

// AssemblyJob is responsible for actually launch a VM/container
type AssemblyJob struct {
	aranClient clientset.Interface
	// A store of pods, populated by the shared informer passed to NewAssemblyController
	assemblyLister corelisters.AssemblyLister
	// podListerSynced returns true if the pod store has been synced at least once.
	// Added as a member to the struct to allow injection for testing.
	assemblyListerSynced cache.InformerSynced

	runtimes map[v1.VirtualizationManger]runtime.Runtime

	volumePluginMgr vol.VolumePluginMgr

	createProvisionedStorageRetryCount int

	createProvisionedStorageInterval time.Duration

	cloner clone.Interface
	// job Controllers that need to be synced
	queue chan<- JobUpdate
}

func NewAssemblyJob(
	aranClient clientset.Interface,
	// assemblyLister corelisters.AssemblyLister,
	runtimes map[v1.VirtualizationManger]runtime.Runtime,
) jobs.JobInterface {

	assemblyIndexer := cache.NewIndexer(cache.MetaNamespaceKeyFunc, cache.Indexers{})
	if nodeDeps.AranClient != nil {
		fieldSelector := fields.Set{api.ObjectNameField: string(nodeName)}.AsSelector()
		nodeLW := cache.NewListWatchFromClient(nodeDeps.AranClient.Core().RESTClient(), "nodes", metav1.NamespaceAll, fieldSelector)
		cache.NewReflector(nodeLW, &v1.Node{}, nodeIndexer, 0).Run()
	}

	assemblyLister := corelisters.NewAssemblyLister(assemblyIndexer)

	assemblyJob := &AssemblyConfig{
		queue:          assemblyJob,
		aranClient:     aranClient,
		assemblyLister: assemblyLister,
		runtimes:       runtimes,
	}

	return assemblyJob
}

// Run begins watching and syncing.
func (aj *AssemblyJob) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer aj.queue.Close()

	glog.Infof("Starting Deployment Job")

	defer glog.Infof("Shutting down Assembly Job")

	//watch channel and if any data received then send to worker

	if !controller.WaitForCacheSync("assembly", stopCh, aj.assemblyListerSynced) {
		return
	}
	glog.Infof("Starting storage pool server")

	go wait.Until(aj.SyncJob, time.Second, stopCh)

	<-stopCh
}

func (aj *AssemblyJob) SyncJob() {
	for updates := range aj.queue {
		glog.V(4).Infof("Assembly worker received some jobs ")
		for _, job := range updates.Jobs {
			glog.V(4).Infof("Assembly worker job receives a job %v with action %v", updates.Group, updates.Action)
			go aj.serve(job)
		}
	}
}

func (aj *AssemblyJob) SetJob(job *jobs.JobUpdate) {
	assemblyJob <- job
}

func (aj *AssemblyJob) serve(job *v1.Job) {

}
