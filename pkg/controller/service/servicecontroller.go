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
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	// v1core "gitlab.com/rioos/beedi/rio.io/client-go/rioos/typed/core/v1"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	// "gitlab.com/rioos/beedi/rio.io/rioos/cmd/kubeadm/app/constants"
	"gitlab.com/rioos/beedi/pkg/api"
	// v1helper "gitlab.com/rioos/beedi/rio.io/rioos/pkg/api/v1/helper"
	// "rioos/pkg/client/clientset"
	// coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer"
	// dnproviders "gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
	lbproviders "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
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
	externalName        string
	dnsendpoint         string
	loadbalancer        string
	knownHosts          []*v1.Node
	servicesToUpdate    []*v1.Service
	aranClient          clientset.Interface
	clusterName         string
	balancer            lbproviders.LoadBalancer
	cache               *serviceCache
	serviceLister       corelisters.ServiceLister
	serviceListerSynced cache.InformerSynced
	eventBroadcaster    record.EventBroadcaster
	eventRecorder       record.EventRecorder
	// services that need to be synced
	workingQueue workqueue.DelayingInterface
}

// New returns a new service controller to keep loadbalancer provider service resources
// (like load balancers) in sync with the registry.
func New(
	loadbalancer string,
	externalName string,
	dnsendpoint string,
	aranClient clientset.Interface,
	serviceInformer coreinformers.ServiceInformer,
	nodeInformer coreinformers.NodeInformer,
	clusterName string,
) (*ServiceController, error) {
	broadcaster := record.NewBroadcaster()
	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "service-controller"})

	if aranClient != nil && aranClient.Core().RESTClient().GetRateLimiter() != nil {
		metrics.RegisterMetricAndTrackRateLimiterUsage("service_controller", aranClient.Core().RESTClient().GetRateLimiter())
	}

	s := &ServiceController{
		loadbalancer:     loadbalancer,
		externalName:     externalName,
		dnsendpoint:      dnsendpoint,
		aranClient:       aranClient,
		clusterName:      clusterName,
		cache:            &serviceCache{serviceMap: make(map[string]*cachedService)},
		eventBroadcaster: broadcaster,
		eventRecorder:    recorder,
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
	/*key, err := controller.KeyFunc(obj)
	if err != nil {
		glog.Errorf("Couldn't get key for object %#v: %v", obj, err)
		return
	}
	s.workingQueue.Add(key)*/

	if ser, ok := obj.(*clientv1.Service); ok {
		s.workingQueue.Add(ser.Id)
	} else {
		glog.Errorf("couldn't get key for object %#v", obj)
		return
	}
}

func (s *ServiceController) Run(stopCh <-chan struct{}, workers int) {
	defer runtime.HandleCrash()
	defer s.workingQueue.ShutDown()

	glog.Info("Starting service controller")
	defer glog.Info("Shutting down service controller")

	if !controller.WaitForCacheSync("service", stopCh, s.serviceListerSynced) {
	}

	for i := 0; i < workers; i++ {
		go wait.Until(s.worker, time.Second, stopCh)
	}
	//rathish, whys is this commented ?
	//go wait.Until(s.nodeSyncLoop, nodeSyncPeriod, stopCh)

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
	if s.loadbalancer == "" {
		return fmt.Errorf("WARNING: no loadbalancer provider provided, services of type LoadBalancer will fail.")
	} else if s.externalName == "" {
		return fmt.Errorf("WARNING: no ExternalName provider given, services of type ExternalName will fail.")
	}
	return nil
}

func (s *ServiceController) nodeSyncLoop() {
	//rathish, why is this empty
}

func (s *ServiceController) syncService(key string) error {
	namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}

	glog.Infof("Service type is: %v", namespace)
	service, serr := s.serviceLister.Services().Get(name)
	if serr != nil {
		return serr
	}

	switch service.Spec.Type {
	case clientv1.ServiceTypeLoadBalancer:
		glog.Infof("Service type is: %v", clientv1.ServiceTypeLoadBalancer)
		if err := loadbalancer.NewClaimAttacher(s.aranClient, s.loadbalancer, service).Attach(); err != nil {
			return err
		}
	case clientv1.ServiceTypeExternalName:
		glog.Infof("Service type is: %v", clientv1.ServiceTypeExternalName)
		if err := dns.NewClaimAttacher(s.aranClient, s.externalName, s.dnsendpoint, service).Attach(); err != nil {
			return err
		}
	default:
		glog.Infof("Service type is empty")
		return nil
	}
	return nil
}
