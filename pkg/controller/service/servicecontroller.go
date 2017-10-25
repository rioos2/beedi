/*
 Copyright (c) 2017 RioCorp Inc.
*/

package service

import (
	"fmt"
	// "sort"
	"sync"
	"time"

	// "reflect"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	// "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	// v1core "k8s.io/client-go/rioos/typed/core/v1"
		v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	// "k8s.io/rioos/cmd/kubeadm/app/constants"
	"gitlab.com/rioos/beedi/pkg/api"
	// v1helper "k8s.io/rioos/pkg/api/v1/helper"
	// "rioos/pkg/client/clientset"
	// coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/loadbalancer"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/util/metrics"
)

const (
	// Interval of synchronizing service status from apiserver
	serviceSyncPeriod = 30 * time.Second
	// Interval of synchronizing node status from apiserver
	nodeSyncPeriod = 100 * time.Second

	// How long to wait before retrying the processing of a service change.
	// If this changes, the sleep in hack/jenkins/e2e.sh before downing a cluster
	// should be changed appropriately.
	minRetryDelay = 5 * time.Second
	maxRetryDelay = 300 * time.Second

	clientRetryCount    = 5
	clientRetryInterval = 5 * time.Second

	retryable    = true
	notRetryable = false

	doNotRetry = time.Duration(0)
)

type cachedService struct {
	// The cached state of the service
	state *v1.Service
	// Controls error back-off
	lastRetryDelay time.Duration
}

type serviceCache struct {
	mu         sync.Mutex // protects serviceMap
	serviceMap map[string]*cachedService
}

type ServiceController struct {
	loadbalancer        loadbalancer.LoadBalancer
	knownHosts          []*v1.Node
	servicesToUpdate    []*v1.Service
	kubeClient          clientset.Interface
	clusterName         string
	balancer            loadbalancer.LoadBalancer
	cache               *serviceCache
	serviceLister       corelisters.ServiceLister
	serviceListerSynced cache.InformerSynced
	eventBroadcaster    record.EventBroadcaster
	eventRecorder       record.EventRecorder
	nodeLister          corelisters.NodeLister
	nodeListerSynced    cache.InformerSynced
	// services that need to be synced
	workingQueue workqueue.DelayingInterface
}

// New returns a new service controller to keep loadbalancer provider service resources
// (like load balancers) in sync with the registry.
func New(
	loadbalancer loadbalancer.LoadBalancer,
	kubeClient clientset.Interface,
	serviceInformer coreinformers.ServiceInformer,
	nodeInformer coreinformers.NodeInformer,
	clusterName string,
) (*ServiceController, error) {
	broadcaster := record.NewBroadcaster()
	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(kubeClient.Core().RESTClient()).Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "service-controller"})

	if kubeClient != nil && kubeClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("service_controller", kubeClient.Core().RESTClient().GetRateLimiter())
	}

	s := &ServiceController{
		loadbalancer:     loadbalancer,
		knownHosts:       []*v1.Node{},
		kubeClient:       kubeClient,
		clusterName:      clusterName,
		cache:            &serviceCache{serviceMap: make(map[string]*cachedService)},
		eventBroadcaster: broadcaster,
		eventRecorder:    recorder,
		nodeLister:       nodeInformer.Lister(),
		nodeListerSynced: nodeInformer.Informer().HasSynced,
		workingQueue:     workqueue.NewNamedDelayingQueue("service"),
	}

	serviceInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc: s.enqueueService,
			UpdateFunc: func(old, cur interface{}) {
				oldSvc, ok1 := old.(*v1.Service)
				curSvc, ok2 := cur.(*v1.Service)
				if ok1 && ok2 && s.needsUpdate(oldSvc, curSvc) {
					s.enqueueService(cur)
				}
			},
			DeleteFunc: s.enqueueService,
		},
		serviceSyncPeriod,
	)
	s.serviceLister = serviceInformer.Lister()
	s.serviceListerSynced = serviceInformer.Informer().HasSynced

	if err := s.init(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *ServiceController) needsUpdate(oldService *v1.Service, newService *v1.Service) bool {
		return true
	}
// obj could be an *v1.Service, or a DeletionFinalStateUnknown marker item.
func (s *ServiceController) enqueueService(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		glog.Errorf("Couldn't get key for object %#v: %v", obj, err)
		return
	}
	s.workingQueue.Add(key)
}

func (s *ServiceController) Run(stopCh <-chan struct{}, workers int) {
	defer runtime.HandleCrash()
	defer s.workingQueue.ShutDown()

	glog.Info("Starting service controller")
	defer glog.Info("Shutting down service controller")

	if !controller.WaitForCacheSync("service", stopCh, s.serviceListerSynced, s.nodeListerSynced) {
	}

	for i := 0; i < workers; i++ {
		go wait.Until(s.worker, time.Second, stopCh)
	}

	go wait.Until(s.nodeSyncLoop, nodeSyncPeriod, stopCh)

	<-stopCh
}

// worker runs a worker thread that just dequeues items, processes them, and marks them done.
// It enforces that the syncHandler is never invoked concurrently with the same key.
func (s *ServiceController) worker() {
	for {
		func() {
			key, quit := s.workingQueue.Get()
			if quit {
				return
			}
			defer s.workingQueue.Done(key)
			err := s.syncService(key.(string))
			if err != nil {
				glog.Errorf("Error syncing service: %v", err)
			}
		}()
	}
}

func (s *ServiceController) init() error {
	if s.loadbalancer == nil {
		return fmt.Errorf("WARNING: no loadbalancer provider provided, services of type LoadBalancer will fail.")
	}

	balancer := s.loadbalancer
	// if !ok {
	// 	return fmt.Errorf("the loadbalancer provider does not support external load balancers.")
	// }
	s.balancer = balancer

	return nil
}

func (s *ServiceController) nodeSyncLoop() {
}


// syncService will sync the Service with the given key if it has had its expectations fulfilled,
// meaning it did not expect to see any more of its pods created or deleted. This function is not meant to be
// invoked concurrently with the same key.
func (s *ServiceController) syncService(key string) error {
	// startTime := time.Now()
	// var cachedService *cachedService
	// var retryDelay time.Duration
	// defer func() {
	// 	glog.V(4).Infof("Finished syncing service %q (%v)", key, time.Now().Sub(startTime))
	// }()
	//
	// namespace, name, err := cache.SplitMetaNamespaceKey(key)
	// if err != nil {
	// 	return err
	// }
	// //
	// // // service holds the latest service info from apiserver
	// service, err := s.serviceLister.Services().Get(name)
	//
	// service.Status.Phase
	// service.Spec.Type
	//
	//
	// switch {
	// case errors.IsNotFound(err):
	// 	// service absence in store means watcher caught the deletion, ensure LB info is cleaned
	// 	glog.Infof("Service has been deleted %v", key)
	// 	err, retryDelay = s.processServiceDeletion(key)
	// case err != nil:
	// 	glog.Infof("Unable to retrieve service %v from store: %v", key, err)
	// 	s.workingQueue.Add(key)
	// 	return err
	// default:
	// 	cachedService = s.cache.getOrCreate(key)
	// 	err, retryDelay = s.processServiceUpdate(cachedService, service, key)
	// }
	//
	// if retryDelay != 0 {
	// 	// Add the failed service back to the queue so we'll retry it.
	// 	glog.Errorf("Failed to process service. Retrying in %s: %v", retryDelay, err)
	// 	go func(obj interface{}, delay time.Duration) {
	// 		// put back the service key to working queue, it is possible that more entries of the service
	// 		// were added into the queue during the delay, but it does not mess as when handling the retry,
	// 		// it always get the last service info from service store
	// 		s.workingQueue.AddAfter(obj, delay)
	// 	}(key, retryDelay)
	// } else if err != nil {
	// 	runtime.HandleError(fmt.Errorf("Failed to process service. Not retrying: %v", err))
	// }
	return nil
}
