/* Copyright (c) 2018 Rio Advancement Inc. */

// Package factory can set up a scheduler. This code is here instead of
// plugin/cmd/scheduler for both testability and reuse.
package factory

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	buildinformers "gitlab.com/rioos/beedi/pkg/client/informers/build/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/extensions/v1beta1"
	buildlisters "gitlab.com/rioos/beedi/pkg/client/listers/build/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	extensionslisters "gitlab.com/rioos/beedi/pkg/client/listers/extensions/v1beta1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/api/validation"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/core"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
)

const (
	initialGetBackoff = 100 * time.Millisecond
	maximalGetBackoff = time.Minute
)

// ConfigFactory is the default implementation of the scheduler.Configurator interface.
// TODO make this private if possible, so that only its interface is externally used.
type ConfigFactory struct {
	client clientset.Interface
	// queue for assemblys that need scheduling
	assemblyQueue *cache.FIFO
	// queue for services that need scheduling
	serviceQueue *cache.FIFO
	// queue for build that need scheduling
	buildQueue *cache.FIFO
	// a means to list all known scheduled assemblys.
	scheduledAssemblyLister corelisters.AssemblyLister
	// a means to list all known scheduled assemblys and assemblys assumed to have been scheduled.
	assemblyLister algorithm.AssemblyLister
	// a means to list all assemblyFactorys
	assemblyFactoryLister corelisters.AssemblyFactoryLister
	// a means to list all known scheduled assemblys and assemblys assumed to have been scheduled.
	buildLister algorithm.BuildLister
	// a means to list all known scheduled assemblys.
	scheduledBuildLister buildlisters.BuildLister
	// a means to list all nodes
	nodeLister corelisters.NodeLister
	// a means to list all PersistentVolumes
	pVLister corelisters.PersistentVolumeLister
	// a means to list all PersistentVolumeClaims
	pVCLister corelisters.PersistentVolumeClaimLister
	// a means to list all services
	serviceLister corelisters.ServiceLister
	// a means to list all known scheduled services.
	scheduledServiceLister corelisters.ServiceLister
	// a means to list all controllers
	controllerLister corelisters.ReplicationControllerLister
	// a means to list all replicasets
	replicaSetLister extensionslisters.ReplicaSetLister

	// Close this to stop all reflectors
	StopEverything chan struct{}

	scheduledAssemblysHasSynced cache.InformerSynced

	scheduledServicesHasSynced cache.InformerSynced

	scheduledBuildsHasSynced cache.InformerSynced

	schedulerCache schedulercache.Cache

	// SchedulerName of a scheduler is used to select which assemblys will be
	// processed by this scheduler, based on assemblys's "spec.SchedulerName".
	schedulerName string

	// RequiredDuringScheduling affinity is not symmetric, but there is an implicit PreferredDuringScheduling affinity rule
	// corresponding to every RequiredDuringScheduling affinity rule.
	// HardAssemblyAffinitySymmetricWeight represents the weight of implicit PreferredDuringScheduling affinity rule, in the range 0-100.
	hardAssemblyAffinitySymmetricWeight int

	// Equivalence class cache
	equivalenceAssemblyCache *core.EquivalenceCache
}

// NewConfigFactory initializes the default implementation of a Configurator To encourage eventual privatization of the struct type, we only
// return the interface.
func NewConfigFactory(
	schedulerName string,
	client clientset.Interface,
	nodeInformer coreinformers.NodeInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	assemblyFactoryInformer coreinformers.AssemblyFactoryInformer,
	buildInformer buildinformers.BuildInformer,
	pvInformer coreinformers.PersistentVolumeInformer,
	pvcInformer coreinformers.PersistentVolumeClaimInformer,
	replicationControllerInformer coreinformers.ReplicationControllerInformer,
	replicaSetInformer extensionsinformers.ReplicaSetInformer,
	serviceInformer coreinformers.ServiceInformer,
	hardAssemblyAffinitySymmetricWeight int,
) scheduler.Configurator {
	stopEverything := make(chan struct{})
	schedulerCache := schedulercache.New(30*time.Second, stopEverything)

	c := &ConfigFactory{
		client:                              client,
		assemblyLister:                      schedulerCache,
		assemblyFactoryLister:               assemblyFactoryInformer.Lister(),
		assemblyQueue:                       cache.NewFIFO(cache.MetaNamespaceKeyFunc),
		serviceQueue:                        cache.NewFIFO(cache.MetaNamespaceKeyFunc),
		buildQueue:                          cache.NewFIFO(cache.MetaNamespaceKeyFunc),
		pVLister:                            pvInformer.Lister(),
		pVCLister:                           pvcInformer.Lister(),
		serviceLister:                       serviceInformer.Lister(),
		buildLister:                         buildInformer.Lister(),
		controllerLister:                    replicationControllerInformer.Lister(),
		replicaSetLister:                    replicaSetInformer.Lister(),
		schedulerCache:                      schedulerCache,
		StopEverything:                      stopEverything,
		schedulerName:                       schedulerName,
		hardAssemblyAffinitySymmetricWeight: hardAssemblyAffinitySymmetricWeight,
	}

	c.scheduledAssemblysHasSynced = assemblyInformer.Informer().HasSynced
	// scheduled assembly cache
	assemblyInformer.Informer().AddEventHandler(
		cache.FilteringResourceEventHandler{
			FilterFunc: func(obj interface{}) bool {
				switch t := obj.(type) {
				case *v1.Assembly:
					return assignedNonTerminatedAssembly(t)
				default:
					runtime.HandleError(fmt.Errorf("unable to handle object in %T: %T", c, obj))
					return false
				}
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc:    c.addAssemblyToCache,
				UpdateFunc: c.updateAssemblyInCache,
				DeleteFunc: c.deleteAssemblyFromCache,
			},
		},
	)
	// unscheduled assembly queue
	assemblyInformer.Informer().AddEventHandler(
		cache.FilteringResourceEventHandler{
			FilterFunc: func(obj interface{}) bool {
				switch t := obj.(type) {
				case *v1.Assembly:
					return unassignedNonTerminatedAssembly(t)
				default:
					runtime.HandleError(fmt.Errorf("unable to handle object in %T: %T", c, obj))
					return false
				}
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc: func(obj interface{}) {
					if err := c.assemblyQueue.Add(obj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to queue %T: %v", obj, err))
					}
				},
				UpdateFunc: func(oldObj, newObj interface{}) {
					if err := c.assemblyQueue.Update(newObj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to update %T: %v", newObj, err))
					}
				},
				DeleteFunc: func(obj interface{}) {
					if err := c.assemblyQueue.Delete(obj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to dequeue %T: %v", obj, err))
					}
				},
			},
		},
	)
	// ScheduledAssemblyLister is something we provide to plug-in functions that
	// they may need to call.
	c.scheduledAssemblyLister = assignedAssemblyLister{assemblyInformer.Lister()}
	// Only nodes in the "Ready" condition with status == "True" are schedulable
	nodeInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    c.addNodeToCache,
			UpdateFunc: c.updateNodeInCache,
			DeleteFunc: c.deleteNodeFromCache,
		},
		0,
	)
	c.scheduledServicesHasSynced = serviceInformer.Informer().HasSynced
	// scheduled service cache
	serviceInformer.Informer().AddEventHandler(
		cache.FilteringResourceEventHandler{
			FilterFunc: func(obj interface{}) bool {
				switch t := obj.(type) {
				case *v1.Service:
					return assignedNonTerminatedService(t)
				default:
					runtime.HandleError(fmt.Errorf("unable to handle object in %T: %T", c, obj))
					return false
				}
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc:    c.addServiceToCache,
				UpdateFunc: c.updateServiceInCache,
				DeleteFunc: c.deleteServiceFromCache,
			},
		},
	)
	// unscheduled service queue
	serviceInformer.Informer().AddEventHandler(
		cache.FilteringResourceEventHandler{
			FilterFunc: func(obj interface{}) bool {
				switch t := obj.(type) {
				case *v1.Service:
					return unassignedNonTerminatedService(t)
				default:
					runtime.HandleError(fmt.Errorf("unable to handle object in %T: %T", c, obj))
					return false
				}
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc: func(obj interface{}) {
					if err := c.serviceQueue.Add(obj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to queue %T: %v", obj, err))
					}
				},
				UpdateFunc: func(oldObj, newObj interface{}) {
					if err := c.serviceQueue.Update(newObj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to update %T: %v", newObj, err))
					}
				},
				DeleteFunc: func(obj interface{}) {
					if err := c.serviceQueue.Delete(obj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to dequeue %T: %v", obj, err))
					}
				},
			},
		},
	)
	c.scheduledBuildsHasSynced = buildInformer.Informer().HasSynced
	// scheduled build cache
	buildInformer.Informer().AddEventHandler(
		cache.FilteringResourceEventHandler{
			FilterFunc: func(obj interface{}) bool {
				switch t := obj.(type) {
				case *buildapi.Build:
					return assignedNonTerminatedBuild(t)
				default:
					runtime.HandleError(fmt.Errorf("unable to handle object in %T: %T", c, obj))
					return false
				}
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc:    c.addBuildToCache,
				UpdateFunc: c.updateBuildInCache,
				DeleteFunc: c.deleteBuildFromCache,
			},
		},
	)
	// unscheduled build queue
	buildInformer.Informer().AddEventHandler(
		cache.FilteringResourceEventHandler{
			FilterFunc: func(obj interface{}) bool {
				switch t := obj.(type) {
				case *buildapi.Build:
					return unassignedNonTerminatedBuild(t)
				default:
					runtime.HandleError(fmt.Errorf("unable to handle object in %T: %T", c, obj))
					return false
				}
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc: func(obj interface{}) {
					if err := c.buildQueue.Add(obj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to queue %T: %v", obj, err))
					}
				},
				UpdateFunc: func(oldObj, newObj interface{}) {
					if err := c.buildQueue.Update(newObj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to update %T: %v", newObj, err))
					}
				},
				DeleteFunc: func(obj interface{}) {
					if err := c.buildQueue.Delete(obj); err != nil {
						runtime.HandleError(fmt.Errorf("unable to dequeue %T: %v", obj, err))
					}
				},
			},
		},
	)
	// ScheduledServiceLister is something we provide to plug-in functions that
	// they may need to call.
	// c.scheduledServiceLister = assignedServiceLister{serviceInformer.Lister()}
	// Only nodes in the "Ready" condition with status == "True" are schedulable
	nodeInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    c.addNodeToCache,
			UpdateFunc: c.updateNodeInCache,
			DeleteFunc: c.deleteNodeFromCache,
		},
		0,
	)

	c.nodeLister = nodeInformer.Lister()

	// TODO(harryz) need to fill all the handlers here and below for equivalence cache

	return c
}

// GetNodeStore provides the cache to the nodes, mostly internal use, but may also be called by mock-tests.
func (c *ConfigFactory) GetNodeLister() corelisters.NodeLister {
	return c.nodeLister
}

func (c *ConfigFactory) GetHardAssemblyAffinitySymmetricWeight() int {
	return c.hardAssemblyAffinitySymmetricWeight
}

func (f *ConfigFactory) GetSchedulerName() string {
	return f.schedulerName
}

// GetClient provides a rioos client, mostly internal use, but may also be called by mock-tests.
func (f *ConfigFactory) GetClient() clientset.Interface {
	return f.client
}

// GetScheduledAssemblyListerIndexer provides a assembly lister, mostly internal use, but may also be called by mock-tests.
func (c *ConfigFactory) GetScheduledAssemblyLister() corelisters.AssemblyLister {
	return c.scheduledAssemblyLister
}

// TODO(resouer) need to update all the handlers here and below for equivalence cache
func (c *ConfigFactory) addAssemblyToCache(obj interface{}) {
	assembly, ok := obj.(*v1.Assembly)
	if !ok {
		glog.Errorf("cannot convert to *v1.Assembly: %v", obj)
		return
	}

	if err := c.schedulerCache.AddAssembly(assembly); err != nil {
		glog.Errorf("scheduler cache AddAssembly failed: %v", err)
	}
}

func (c *ConfigFactory) updateAssemblyInCache(oldObj, newObj interface{}) {
	oldAssembly, ok := oldObj.(*v1.Assembly)
	if !ok {
		glog.Errorf("cannot convert oldObj to *v1.Assembly: %v", oldObj)
		return
	}
	newAssembly, ok := newObj.(*v1.Assembly)
	if !ok {
		glog.Errorf("cannot convert newObj to *v1.Assembly: %v", newObj)
		return
	}

	if err := c.schedulerCache.UpdateAssembly(oldAssembly, newAssembly); err != nil {
		glog.Errorf("scheduler cache UpdateAssembly failed: %v", err)
	}
}

func (c *ConfigFactory) deleteAssemblyFromCache(obj interface{}) {
	var assembly *v1.Assembly
	switch t := obj.(type) {
	case *v1.Assembly:
		assembly = t
	case cache.DeletedFinalStateUnknown:
		var ok bool
		assembly, ok = t.Obj.(*v1.Assembly)
		if !ok {
			glog.Errorf("cannot convert to *v1.Assembly: %v", t.Obj)
			return
		}
	default:
		glog.Errorf("cannot convert to *v1.Assembly: %v", t)
		return
	}
	if err := c.schedulerCache.RemoveAssembly(assembly); err != nil {
		glog.Errorf("scheduler cache RemoveAssembly failed: %v", err)
	}
}

// TODO(resouer) need to update all the handlers here and below for equivalence cache
func (c *ConfigFactory) addServiceToCache(obj interface{}) {
	service, ok := obj.(*v1.Service)
	if !ok {
		glog.Errorf("cannot convert to *v1.Service: %v", obj)
		return
	}

	if err := c.schedulerCache.AddService(service); err != nil {
		glog.Errorf("scheduler cache AddService failed: %v", err)
	}
}

func (c *ConfigFactory) updateServiceInCache(oldObj, newObj interface{}) {
	oldService, ok := oldObj.(*v1.Service)
	if !ok {
		glog.Errorf("cannot convert oldObj to *v1.Service: %v", oldObj)
		return
	}
	newService, ok := newObj.(*v1.Service)
	if !ok {
		glog.Errorf("cannot convert newObj to *v1.Service: %v", newObj)
		return
	}

	if err := c.schedulerCache.UpdateService(oldService, newService); err != nil {
		glog.Errorf("scheduler cache UpdateService failed: %v", err)
	}
}

func (c *ConfigFactory) deleteServiceFromCache(obj interface{}) {
	var service *v1.Service
	switch t := obj.(type) {
	case *v1.Service:
		service = t
	case cache.DeletedFinalStateUnknown:
		var ok bool
		service, ok = t.Obj.(*v1.Service)
		if !ok {
			glog.Errorf("cannot convert to *v1.Service: %v", t.Obj)
			return
		}
	default:
		glog.Errorf("cannot convert to *v1.Service: %v", t)
		return
	}
	if err := c.schedulerCache.RemoveService(service); err != nil {
		glog.Errorf("scheduler cache RemoveService failed: %v", err)
	}
}

// TODO(resouer) need to update all the handlers here and below for equivalence cache
func (c *ConfigFactory) addBuildToCache(obj interface{}) {
	build, ok := obj.(*buildapi.Build)
	if !ok {
		glog.Errorf("cannot convert to *buildapi.Build: %v", obj)
		return
	}

	if err := c.schedulerCache.AddBuild(build); err != nil {
		glog.Errorf("scheduler cache AddBuild failed: %v", err)
	}
}

func (c *ConfigFactory) updateBuildInCache(oldObj, newObj interface{}) {
	oldBuild, ok := oldObj.(*buildapi.Build)
	if !ok {
		glog.Errorf("cannot convert oldObj to *buildapi.Build: %v", oldObj)
		return
	}
	newBuild, ok := newObj.(*buildapi.Build)
	if !ok {
		glog.Errorf("cannot convert newObj to *buildapi.Build: %v", newObj)
		return
	}

	if err := c.schedulerCache.UpdateBuild(oldBuild, newBuild); err != nil {
		glog.Errorf("scheduler cache UpdateBuild failed: %v", err)
	}
}

func (c *ConfigFactory) deleteBuildFromCache(obj interface{}) {
	var build *buildapi.Build
	switch t := obj.(type) {
	case *buildapi.Build:
		build = t
	case cache.DeletedFinalStateUnknown:
		var ok bool
		build, ok = t.Obj.(*buildapi.Build)
		if !ok {
			glog.Errorf("cannot convert to *buildapi.Build: %v", t.Obj)
			return
		}
	default:
		glog.Errorf("cannot convert to *buildapi.Build: %v", t)
		return
	}
	if err := c.schedulerCache.RemoveBuild(build); err != nil {
		glog.Errorf("scheduler cache RemoveBuild failed: %v", err)
	}
}

func (c *ConfigFactory) addNodeToCache(obj interface{}) {
	node, ok := obj.(*v1.Node)
	if !ok {
		glog.Errorf("cannot convert to *v1.Node: %v", obj)
		return
	}

	if err := c.schedulerCache.AddNode(node); err != nil {
		glog.Errorf("scheduler cache AddNode failed: %v", err)
	}
}

func (c *ConfigFactory) updateNodeInCache(oldObj, newObj interface{}) {
	oldNode, ok := oldObj.(*v1.Node)
	if !ok {
		glog.Errorf("cannot convert oldObj to *v1.Node: %v", oldObj)
		return
	}
	newNode, ok := newObj.(*v1.Node)
	if !ok {
		glog.Errorf("cannot convert newObj to *v1.Node: %v", newObj)
		return
	}

	if err := c.schedulerCache.UpdateNode(oldNode, newNode); err != nil {
		glog.Errorf("scheduler cache UpdateNode failed: %v", err)
	}
}

func (c *ConfigFactory) deleteNodeFromCache(obj interface{}) {
	var node *v1.Node
	switch t := obj.(type) {
	case *v1.Node:
		node = t
	case cache.DeletedFinalStateUnknown:
		var ok bool
		node, ok = t.Obj.(*v1.Node)
		if !ok {
			glog.Errorf("cannot convert to *v1.Node: %v", t.Obj)
			return
		}
	default:
		glog.Errorf("cannot convert to *v1.Node: %v", t)
		return
	}
	if err := c.schedulerCache.RemoveNode(node); err != nil {
		glog.Errorf("scheduler cache RemoveNode failed: %v", err)
	}
}

// Create creates a scheduler with the default algorithm provider.
func (f *ConfigFactory) Create() (*scheduler.Config, error) {
	return f.CreateFromProvider(DefaultProvider)
}

// Creates a scheduler from the name of a registered algorithm provider.
func (f *ConfigFactory) CreateFromProvider(providerName string) (*scheduler.Config, error) {
	glog.V(2).Infof("Creating scheduler from algorithm provider '%v'", providerName)
	provider, err := GetAlgorithmProvider(providerName)
	if err != nil {
		return nil, err
	}

	return f.CreateFromKeys(provider.FitPredicateKeys, provider.PriorityFunctionKeys, []algorithm.SchedulerExtender{})
}

// Creates a scheduler from the configuration file
func (f *ConfigFactory) CreateFromConfig(policy schedulerapi.Policy) (*scheduler.Config, error) {
	glog.V(2).Infof("Creating scheduler from configuration: %v", policy)

	// validate the policy configuration
	if err := validation.ValidatePolicy(policy); err != nil {
		return nil, err
	}

	predicateKeys := sets.NewString()
	for _, predicate := range policy.Predicates {
		glog.V(2).Infof("Registering predicate: %s", predicate.Name)
		predicateKeys.Insert(RegisterCustomFitPredicate(predicate))
	}

	priorityKeys := sets.NewString()
	for _, priority := range policy.Priorities {
		glog.V(2).Infof("Registering priority: %s", priority.Name)
		priorityKeys.Insert(RegisterCustomPriorityFunction(priority))
	}

	extenders := make([]algorithm.SchedulerExtender, 0)
	if len(policy.ExtenderConfigs) != 0 {
		for ii := range policy.ExtenderConfigs {
			glog.V(2).Infof("Creating extender with config %+v", policy.ExtenderConfigs[ii])
			if extender, err := core.NewHTTPExtender(&policy.ExtenderConfigs[ii]); err != nil {
				return nil, err
			} else {
				extenders = append(extenders, extender)
			}
		}
	}
	// Providing HardAssemblyAffinitySymmetricWeight in the policy config is the new and preferred way of providing the value.
	// Give it higher precedence than scheduler CLI configuration when it is provided.
	if policy.HardAssemblyAffinitySymmetricWeight != 0 {
		f.hardAssemblyAffinitySymmetricWeight = policy.HardAssemblyAffinitySymmetricWeight
	}
	return f.CreateFromKeys(predicateKeys, priorityKeys, extenders)
}

// getBinder returns an extender that supports bind or a default binder.
func (f *ConfigFactory) getBinder(extenders []algorithm.SchedulerExtender) scheduler.Binder {
	for i := range extenders {
		if extenders[i].IsBinder() {
			return extenders[i]
		}
	}
	return &binder{f.client}
}

// Creates a scheduler from a set of registered fit predicate keys and priority keys.
func (f *ConfigFactory) CreateFromKeys(predicateKeys, priorityKeys sets.String, extenders []algorithm.SchedulerExtender) (*scheduler.Config, error) {
	glog.V(2).Infof("Creating scheduler with fit predicates '%v' and priority functions '%v", predicateKeys, priorityKeys)

	if f.GetHardAssemblyAffinitySymmetricWeight() < 1 || f.GetHardAssemblyAffinitySymmetricWeight() > 100 {
		return nil, fmt.Errorf("invalid hardAssemblyAffinitySymmetricWeight: %d, must be in the range 1-100", f.GetHardAssemblyAffinitySymmetricWeight())
	}

	predicateFuncs, err := f.GetPredicates(predicateKeys)
	if err != nil {
		return nil, err
	}

	priorityConfigs, err := f.GetPriorityFunctionConfigs(priorityKeys)
	if err != nil {
		return nil, err
	}

	priorityMetaProducer, err := f.GetPriorityMetadataProducer()
	if err != nil {
		return nil, err
	}

	predicateMetaProducer, err := f.GetPredicateMetadataProducer()
	if err != nil {
		return nil, err
	}

	// TODO(resouer) use equivalence cache instead of nil here when #36238 get merged
	algo := core.NewGenericScheduler(f.schedulerCache, nil, predicateFuncs, predicateMetaProducer, priorityConfigs, priorityMetaProducer, f.client, extenders)
	assemblyBackoff := util.CreateDefaultAssemblyBackoff()
	return &scheduler.Config{
		SchedulerCache: f.schedulerCache,
		// The scheduler only needs to consider schedulable nodes.
		NodeLister: &nodePredicateLister{f.nodeLister},
		Algorithm:  algo,
		Binder:     f.getBinder(extenders),
		AssemblyConditionUpdater: &assemblyConditionUpdater{f.client},
		WaitForCacheSyncAssembly: func() bool {
			return cache.WaitForCacheSync(f.StopEverything, f.scheduledAssemblysHasSynced)
		},
		NextAssembly: func() *v1.Assembly {
			return f.getNextAssembly()
		},
		WaitForCacheSyncService: func() bool {
			return cache.WaitForCacheSync(f.StopEverything, f.scheduledServicesHasSynced)
		},
		NextService: func() *v1.Service {
			return f.getNextService()
		},
		WaitForCacheSyncBuild: func() bool {
			return cache.WaitForCacheSync(f.StopEverything, f.scheduledBuildsHasSynced)
		},
		NextBuild: func() *buildapi.Build {
			return f.getNextBuild()
		},
		Error:          f.MakeDefaultErrorFunc(assemblyBackoff, f.assemblyQueue),
		StopEverything: f.StopEverything,
		ApiClient:      f.GetClient(),
	}, nil
}

type nodePredicateLister struct {
	corelisters.NodeLister
}

func (n *nodePredicateLister) List() ([]*v1.Node, error) {
	return n.ListWithPredicate(getNodeConditionPredicate())
}

func (f *ConfigFactory) GetPriorityFunctionConfigs(priorityKeys sets.String) ([]algorithm.PriorityConfig, error) {
	pluginArgs, err := f.getPluginArgs()
	if err != nil {
		return nil, err
	}

	return getPriorityFunctionConfigs(priorityKeys, *pluginArgs)
}

func (f *ConfigFactory) GetPriorityMetadataProducer() (algorithm.MetadataProducer, error) {
	pluginArgs, err := f.getPluginArgs()
	if err != nil {
		return nil, err
	}

	return getPriorityMetadataProducer(*pluginArgs)
}

func (f *ConfigFactory) GetPredicateMetadataProducer() (algorithm.MetadataProducer, error) {
	pluginArgs, err := f.getPluginArgs()
	if err != nil {
		return nil, err
	}
	return getPredicateMetadataProducer(*pluginArgs)
}

func (f *ConfigFactory) GetPredicates(predicateKeys sets.String) (map[string]algorithm.FitPredicate, error) {
	pluginArgs, err := f.getPluginArgs()
	if err != nil {
		return nil, err
	}

	return getFitPredicateFunctions(predicateKeys, *pluginArgs)
}

func (f *ConfigFactory) getPluginArgs() (*PluginFactoryArgs, error) {
	return &PluginFactoryArgs{
		AssemblyLister:        f.assemblyLister,
		AssemblyFactoryLister: f.assemblyFactoryLister,
		ServiceLister:         f.serviceLister,
		BuildLister:           f.buildLister,
		ControllerLister:      f.controllerLister,
		ReplicaSetLister:      f.replicaSetLister,
		// All fit predicates only need to consider schedulable nodes.
		NodeLister: &nodePredicateLister{f.nodeLister},
		NodeInfo:   &predicates.CachedNodeInfo{NodeLister: f.nodeLister},
		PVInfo:     &predicates.CachedPersistentVolumeInfo{PersistentVolumeLister: f.pVLister},
		PVCInfo:    &predicates.CachedPersistentVolumeClaimInfo{PersistentVolumeClaimLister: f.pVCLister},
		HardAssemblyAffinitySymmetricWeight: f.hardAssemblyAffinitySymmetricWeight,
	}, nil
}

func (f *ConfigFactory) getNextAssembly() *v1.Assembly {
	for {
		assembly := cache.Pop(f.assemblyQueue).(*v1.Assembly)
		if f.ResponsibleForAssembly(assembly) {
			glog.V(4).Infof("About to try and schedule assembly %v", assembly.Name)
			return assembly
		}
	}
}

// ** RioOS ** have to decide assembly can proceed or not. that may based on status
func (f *ConfigFactory) ResponsibleForAssembly(assembly *v1.Assembly) bool {
	return assembly != nil // f.schedulerName == assembly.Spec.SchedulerName
}

func (f *ConfigFactory) getNextService() *v1.Service {
	for {
		service := cache.Pop(f.serviceQueue).(*v1.Service)
		if f.ResponsibleForService(service) {
			glog.V(4).Infof("About to try and schedule service %v", service.Name)
			return service
		}
	}
}

// ** RioOS ** have to decide service can proceed or not. that may based on status
func (f *ConfigFactory) ResponsibleForService(service *v1.Service) bool {
	return service != nil // f.schedulerName == service.Spec.SchedulerName
}

func (f *ConfigFactory) getNextBuild() *buildapi.Build {
	for {
		build := cache.Pop(f.buildQueue).(*buildapi.Build)
		if f.ResponsibleForBuild(build) {
			glog.V(4).Infof("About to try and schedule build %v", build.Name)
			return build
		}
	}
}

// ** RioOS ** have to decide service can proceed or not. that may based on status
func (f *ConfigFactory) ResponsibleForBuild(build *buildapi.Build) bool {
	return build != nil // f.schedulerName == service.Spec.SchedulerName
}

func getNodeConditionPredicate() corelisters.NodeConditionPredicate {
	return func(node *v1.Node) bool {
		for i := range node.Status.Conditions {
			cond := &node.Status.Conditions[i]
			// We consider the node for scheduling only when its:
			// - NodeReady condition status is ConditionTrue,
			// - NodeOutOfDisk condition status is ConditionFalse,
			// - NodeNetworkUnavailable condition status is ConditionFalse.
			if cond.Type == v1.NodeReady && cond.Status != v1.ConditionTrue {
				glog.V(4).Infof("Ignoring node %v with %v condition status %v", node.Name, cond.Type, cond.Status)
				return false
			} else if cond.Type == v1.NodeOutOfDisk && cond.Status != v1.ConditionFalse {
				glog.V(4).Infof("Ignoring node %v with %v condition status %v", node.Name, cond.Type, cond.Status)
				return false
			} else if cond.Type == v1.NodeNetworkUnavailable && cond.Status != v1.ConditionFalse {
				glog.V(4).Infof("Ignoring node %v with %v condition status %v", node.Name, cond.Type, cond.Status)
				return false
			}
		}
		// Ignore nodes that are marked unschedulable
		if node.Spec.Unschedulable {
			glog.V(4).Infof("Ignoring node %v since it is unschedulable", node.Name)
			return false
		}
		return true
	}
}

// unassignedNonTerminatedAssembly selects assemblys that are unassigned and non-terminal.
func unassignedNonTerminatedAssembly(assembly *v1.Assembly) bool {
	if len(assembly.NodeName()) != 0 {
		return false
	}
	if assembly.Status.Phase == v1.AssemblyTerminating || assembly.Status.Phase == v1.AssemblyFailed {
		return false
	}
	return true
}

// assignedNonTerminatedAssembly selects assemblys that are assigned and non-terminal (scheduled and running).
func assignedNonTerminatedAssembly(assembly *v1.Assembly) bool {
	if len(assembly.NodeName()) == 0 {
		return false
	}
	if assembly.Status.Phase == v1.AssemblyTerminating || assembly.Status.Phase == v1.AssemblyFailed {
		return false
	}
	return true
}

// assignedAssemblyLister filters the assemblys returned from a AssemblyLister to
// only include those that have a node name set.
type assignedAssemblyLister struct {
	corelisters.AssemblyLister
}

// List lists all Assemblys in the indexer for a given namespace.
func (l assignedAssemblyLister) List(selector labels.Selector) ([]*v1.Assembly, error) {
	list, err := l.AssemblyLister.List(selector)
	if err != nil {
		return nil, err
	}
	filtered := make([]*v1.Assembly, 0, len(list))
	for _, assembly := range list {
		if len(assembly.NodeName()) > 0 {
			filtered = append(filtered, assembly)
		}
	}
	return filtered, nil
}

// List lists all Assemblys in the indexer for a given namespace.
func (l assignedAssemblyLister) Assemblys(namespace string) corelisters.AssemblyNamespaceLister {
	return assignedAssemblyNamespaceLister{l.AssemblyLister.Assemblys(namespace)}
}

// assignedAssemblyNamespaceLister filters the assemblys returned from a AssemblyNamespaceLister to
// only include those that have a node name set.
type assignedAssemblyNamespaceLister struct {
	corelisters.AssemblyNamespaceLister
}

// List lists all Assemblys in the indexer for a given namespace.
func (l assignedAssemblyNamespaceLister) List(selector labels.Selector) (ret []*v1.Assembly, err error) {
	list, err := l.AssemblyNamespaceLister.List(selector)
	if err != nil {
		return nil, err
	}
	filtered := make([]*v1.Assembly, 0, len(list))
	for _, assembly := range list {
		if len(assembly.NodeName()) > 0 {
			filtered = append(filtered, assembly)
		}
	}
	return filtered, nil
}

// Get retrieves the Assembly from the indexer for a given namespace and name.
func (l assignedAssemblyNamespaceLister) Get(name string) (*v1.Assembly, error) {
	assembly, err := l.AssemblyNamespaceLister.Get(name)
	if err != nil {
		return nil, err
	}
	if len(assembly.NodeName()) > 0 {
		return assembly, nil
	}
	return nil, errors.NewNotFound(schema.GroupResource{Resource: "assemblys"}, name)
}

type assemblyInformer struct {
	informer cache.SharedIndexInformer
}

func (i *assemblyInformer) Informer() cache.SharedIndexInformer {
	return i.informer
}

func (i *assemblyInformer) Lister() corelisters.AssemblyLister {
	return corelisters.NewAssemblyLister(i.informer.GetIndexer())
}

// NewAssemblyInformer creates a shared index informer that returns only non-terminal assemblys.
func NewAssemblyInformer(client clientset.Interface, resyncPeriod time.Duration) coreinformers.AssemblyInformer {
	// we don't need any selector
	//selector := fields.ParseSelectorOrDie("status.phase!=" + string(v1.AssemblyTerminating) + ",status.phase!=" + string(v1.AssemblyFailed))
	lw := cache.NewListWatchFromClient(client.Core().RESTClient(), "assemblys", metav1.NamespaceAll, nil)
	return &assemblyInformer{
		informer: cache.NewSharedIndexInformer(lw, &v1.Assembly{}, resyncPeriod, cache.Indexers{cache.NamespaceIndex: cache.MetaNamespaceIndexFunc}),
	}
}

// unassignedNonTerminatedService selects services that are unassigned and non-terminal.
func unassignedNonTerminatedService(service *v1.Service) bool {
	if len(service.Spec.Selector[v1.NodeID]) != 0 {
		return false
	}
	if service.Status.Phase == v1.ServiceScheduled || service.Status.Phase == v1.ServiceFailed {
		return false
	}
	return true
}

// assignedNonTerminatedService selects services that are assigned and non-terminal (scheduled and running).
func assignedNonTerminatedService(service *v1.Service) bool {
	if len(service.Spec.Selector[v1.NodeID]) == 0 {
		return false
	}
	if service.Status.Phase == v1.ServiceScheduled || service.Status.Phase == v1.ServiceFailed {
		return false
	}
	return true
}

// assignedServiceLister filters the services returned from a ServiceLister to
// only include those that have a node name set.
type assignedServiceLister struct {
	corelisters.ServiceLister
}

// List lists all Services in the indexer for a given namespace.
func (l assignedServiceLister) List(selector labels.Selector) ([]*v1.Service, error) {
	list, err := l.ServiceLister.List(selector)
	if err != nil {
		return nil, err
	}
	filtered := make([]*v1.Service, 0, len(list))
	for _, service := range list {
		if len(service.Spec.Selector[v1.NodeID]) > 0 {
			filtered = append(filtered, service)
		}
	}
	return filtered, nil
}

// List lists all Services in the indexer for a given namespace.
// func (l assignedServiceLister) Services() corelisters.ServiceNamespaceLister {
// 	return assignedServiceNamespaceLister{l.ServiceLister.Services()}
// }

// assignedServiceNamespaceLister filters the services returned from a ServiceNamespaceLister to
// only include those that have a node name set.
type assignedServiceNamespaceLister struct {
	corelisters.ServiceNamespaceLister
}

// List lists all Services in the indexer for a given namespace.
func (l assignedServiceNamespaceLister) List(selector labels.Selector) (ret []*v1.Service, err error) {
	list, err := l.ServiceNamespaceLister.List(selector)
	if err != nil {
		return nil, err
	}
	filtered := make([]*v1.Service, 0, len(list))
	for _, service := range list {
		if len(service.Spec.Selector[v1.NodeID]) > 0 {
			filtered = append(filtered, service)
		}
	}
	return filtered, nil
}

// Get retrieves the Service from the indexer for a given namespace and name.
func (l assignedServiceNamespaceLister) Get(name string) (*v1.Service, error) {
	service, err := l.ServiceNamespaceLister.Get(name)
	if err != nil {
		return nil, err
	}
	if len(service.Spec.Selector[v1.NodeID]) > 0 {
		return service, nil
	}
	return nil, errors.NewNotFound(schema.GroupResource{Resource: "services"}, name)
}

type serviceInformer struct {
	informer cache.SharedIndexInformer
}

func (i *serviceInformer) Informer() cache.SharedIndexInformer {
	return i.informer
}

func (i *serviceInformer) Lister() corelisters.ServiceLister {
	return corelisters.NewServiceLister(i.informer.GetIndexer())
}

// NewServiceInformer creates a shared index informer that returns only non-terminal services.
func NewServiceInformer(client clientset.Interface, resyncPeriod time.Duration) coreinformers.ServiceInformer {
	// we don't need any selector
	//selector := fields.ParseSelectorOrDie("status.phase!=" + string(v1.ServiceSucceeded) + ",status.phase!=" + string(v1.ServiceFailed))
	lw := cache.NewListWatchFromClient(client.Core().RESTClient(), "services", metav1.NamespaceAll, nil)
	return &serviceInformer{
		informer: cache.NewSharedIndexInformer(lw, &v1.Service{}, resyncPeriod, cache.Indexers{cache.NamespaceIndex: cache.MetaNamespaceIndexFunc}),
	}
}

// unassignedNonTerminatedABuild selects assemblys that are unassigned and non-terminal.
func unassignedNonTerminatedBuild(build *buildapi.Build) bool {
	if len(build.NodeName()) != 0 {
		return false
	}
	if build.Status.Phase == buildapi.BuildPhaseCancelled || build.Status.Phase == buildapi.BuildPhaseFailed {
		return false
	}
	return true
}

// assignedNonTerminatedAssembly selects assemblys that are assigned and non-terminal (scheduled and running).
func assignedNonTerminatedBuild(build *buildapi.Build) bool {
	if len(build.NodeName()) == 0 {
		return false
	}
	if build.Status.Phase == buildapi.BuildPhaseCancelled || build.Status.Phase == buildapi.BuildPhaseFailed {
		return false
	}
	return true
}

// assignedBuildLister filters the builds returned from a BuildLister to
// only include those that have a node name set.
type assignedBuildLister struct {
	buildlisters.BuildLister
}

// List lists all Builds in the indexer for a given namespace.
func (l assignedBuildLister) List(selector labels.Selector) ([]*buildapi.Build, error) {
	list, err := l.BuildLister.List(selector)
	if err != nil {
		return nil, err
	}
	filtered := make([]*buildapi.Build, 0, len(list))
	for _, build := range list {
		if len(build.NodeName()) > 0 {
			filtered = append(filtered, build)
		}
	}
	return filtered, nil
}

// List lists all Builds in the indexer for a given namespace.
func (l assignedBuildLister) Builds(namespace string) buildlisters.BuildLister {
	return assignedBuildLister{l.BuildLister}
}

type buildInformer struct {
	informer cache.SharedIndexInformer
}

func (i *buildInformer) Informer() cache.SharedIndexInformer {
	return i.informer
}

func (i *buildInformer) Lister() buildlisters.BuildLister {
	return buildlisters.NewBuildLister(i.informer.GetIndexer())
}

// NewBuildInformer creates a shared index informer that returns only non-terminal builds.
func NewBuildInformer(client clientset.Interface, resyncPeriod time.Duration) buildinformers.BuildInformer {
	// we don't need any selector
	//selector := fields.ParseSelectorOrDie("status.phase!=" + string(buildapi.BuildTerminating) + ",status.phase!=" + string(buildapi.BuildPhaseFailed))
	lw := cache.NewListWatchFromClient(client.Core().RESTClient(), "builds", metav1.NamespaceAll, nil)
	return &buildInformer{
		informer: cache.NewSharedIndexInformer(lw, &buildapi.Build{}, resyncPeriod, cache.Indexers{cache.NamespaceIndex: cache.MetaNamespaceIndexFunc}),
	}
}

func (factory *ConfigFactory) MakeDefaultErrorFunc(backoff *util.AssemblyBackoff, assemblyQueue *cache.FIFO) func(assembly *v1.Assembly, err error) {
	return func(assembly *v1.Assembly, err error) {
		if err == core.ErrNoNodesAvailable {
			glog.V(4).Infof("Unable to schedule %v %v: no nodes are registered to the cluster; waiting", assembly.Namespace, assembly.Name)
		} else {
			if _, ok := err.(*core.FitError); ok {
				glog.V(4).Infof("Unable to schedule %v %v: no fit: %v; waiting", assembly.Namespace, assembly.Name, err)
			} else {
				glog.Errorf("Error scheduling %v %v: %v; retrying", assembly.Namespace, assembly.Name, err)
			}
		}
		backoff.Gc()
		// Retry asynchronously.
		// Note that this is extremely rudimentary and we need a more real error handling path.
		go func() {
			defer runtime.HandleCrash()
			assemblyID := types.NamespacedName{
				Namespace: assembly.Namespace,
				Name:      assembly.Name,
			}

			entry := backoff.GetEntry(assemblyID)
			if !entry.TryWait(backoff.MaxDuration()) {
				glog.Warningf("Request for assembly %v already in flight, abandoning", assemblyID)
				return
			}
			// Get the assembly again; it may have changed/been scheduled already.
			getBackoff := initialGetBackoff
			for { //assemblyID.Namespace
				assembly, err := factory.client.Core().Assemblys().Get(assemblyID.Name, metav1.GetOptions{})
				if err == nil {
					if len(assembly.NodeName()) == 0 {
						assemblyQueue.AddIfNotPresent(assembly)
					}
					break
				}
				if errors.IsNotFound(err) {
					glog.Warningf("A assembly %v no longer exists", assemblyID)
					return
				}
				glog.Errorf("Error getting assembly %v for retry: %v; retrying...", assemblyID, err)
				if getBackoff = getBackoff * 2; getBackoff > maximalGetBackoff {
					getBackoff = maximalGetBackoff
				}
				time.Sleep(getBackoff)
			}
		}()
	}
}

// nodeEnumerator allows a cache.Poller to enumerate items in an v1.NodeList
type nodeEnumerator struct {
	*v1.NodeList
}

// Len returns the number of items in the node list.
func (ne *nodeEnumerator) Len() int {
	if ne.NodeList == nil {
		return 0
	}
	return len(ne.Items)
}

// Get returns the item (and ID) with the particular index.
func (ne *nodeEnumerator) Get(index int) interface{} {
	return &ne.Items[index]
}

type binder struct {
	Client clientset.Interface
}

// Bind just does a POST binding RPC.
func (b *binder) Bind(binding *v1.Binding) error {
	glog.V(3).Infof("Attempting to bind %v to %v", binding.Name, binding.Target.Name)
	// binding.Namespace
	return b.Client.CoreV1().Assemblys().Bind(binding)
}

type assemblyConditionUpdater struct {
	Client clientset.Interface
}

func (p *assemblyConditionUpdater) Update(assembly *v1.Assembly, condition *v1.AssemblyCondition) error {
	glog.V(2).Infof("Updating assembly condition for %s/%s to (%s==%s)", assembly.Namespace, assembly.Name, condition.ConditionType, condition.Status)
	if assemblyutil.UpdateAssemblyCondition(assembly.Status, condition) {
		// assembly.Namespace
		_, err := p.Client.Core().Assemblys().UpdateStatus(assembly)
		return err
	}
	return nil
}
