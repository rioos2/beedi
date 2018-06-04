// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import (
	"fmt"
	"sync"
	"time"

	// "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	// buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

var (
	cleanAssumedPeriod = 1 * time.Second
)

// New returns a Cache implementation.
// It automatically starts a go routine that manages expiration of assumed assemblys.
// "ttl" is how long the assumed assembly will get expired.
// "stop" is the channel that would close the background goroutine.
func New(ttl time.Duration, stop <-chan struct{}) Cache {
	cache := newSchedulerCache(ttl, cleanAssumedPeriod, stop)
	cache.run()
	return cache
}

type schedulerCache struct {
	stop   <-chan struct{}
	ttl    time.Duration
	period time.Duration
	*nodeCache
	caches map[string]Cache
}

type nodeCache struct {
	// This mutex guards all fields within this cache struct.
	mu    sync.Mutex
	nodes map[string]*NodeInfo
}

func newSchedulerCache(ttl, period time.Duration, stop <-chan struct{}) *schedulerCache {
	cache := &schedulerCache{
		ttl:       ttl,
		period:    period,
		stop:      stop,
		nodeCache: new(nodeCache).init(),
	}
	cache.caches = map[string]Cache{
		apihelpers.KindAssembly: new(assemblyCache).init(cache),
		apihelpers.KindService:  new(serviceCache).init(cache),
		apihelpers.KindBuild:    new(buildCache).init(cache),
	}
	return cache
}

func (sched *schedulerCache) run() {
	for _, c := range sched.caches {
		c.run()
	}
}

func (sched *schedulerCache) getCache(obj interface{}) (Cache, error) {
	kind := apihelpers.GetKind(obj)
	if c, ok := sched.caches[kind]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("Unsupported scheduler (%s) cache", kind)
}

func (sched *schedulerCache) Assume(obj interface{}) error {
	cache, err := sched.getCache(obj)
	if err != nil {
		return err
	}
	return cache.Assume(obj)
}

func (sched *schedulerCache) FinishBinding(obj interface{}) error {
	cache, err := sched.getCache(obj)
	if err != nil {
		return err
	}
	return cache.FinishBinding(obj)
}

func (sched *schedulerCache) Forget(obj interface{}) error {
	cache, err := sched.getCache(obj)
	if err != nil {
		return err
	}
	return cache.Forget(obj)
}

func (sched *schedulerCache) Add(object interface{}) error {
	cache, err := sched.getCache(object)
	if err != nil {
		return err
	}
	return cache.Add(object)
}

func (sched *schedulerCache) Update(oldObj, newObj interface{}) error {
	cache, err := sched.getCache(oldObj)
	if err != nil {
		return err
	}
	return cache.Update(oldObj, newObj)
}

func (sched *schedulerCache) Remove(obj interface{}) error {
	cache, err := sched.getCache(obj)
	if err != nil {
		return err
	}
	return cache.Remove(obj)
}

func (sched *schedulerCache) List(selector labels.Selector, obj interface{}) (interface{}, error) {
	cache, err := sched.getCache(obj)
	if err != nil {
		return nil, err
	}
	return cache.List(selector, obj)
}

func (cache *nodeCache) init() *nodeCache {
	return &nodeCache{
		nodes: make(map[string]*NodeInfo, 0),
	}
}

func (cache *nodeCache) UpdateNodeIdToInfoMap(nodeIdToInfo map[string]*NodeInfo) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	for id, info := range cache.nodes {
		if current, ok := nodeIdToInfo[id]; !ok || current.generation != info.generation {
			nodeIdToInfo[id] = info.Clone()
		}
	}
	for id := range nodeIdToInfo {
		if _, ok := cache.nodes[id]; !ok {
			delete(nodeIdToInfo, id)
		}
	}
	return nil
}

func (cache *nodeCache) AddNode(node *v1.Node) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	n, ok := cache.nodes[node.Id]
	if !ok {
		n = NewNodeInfo()
		cache.nodes[node.Id] = n
	}
	return n.SetNode(node)
}

func (cache *nodeCache) ListNode() map[string]*NodeInfo {
	if cache.nodes != nil {
		return cache.nodes
	}
	return make(map[string]*NodeInfo, 0)
}

func (cache *nodeCache) UpdateNode(oldNode, newNode *v1.Node) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	n, ok := cache.nodes[newNode.Id]
	if !ok {
		n = NewNodeInfo()
		cache.nodes[newNode.Id] = n
	}
	return n.SetNode(newNode)
}

func (cache *nodeCache) RemoveNode(node *v1.Node) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	n := cache.nodes[node.Id]
	if err := n.RemoveNode(node); err != nil {
		return err
	}
	// We remove NodeInfo for this node only if there aren't any assemblys on this node.
	// We can't do it unconditionally, because notifications about assemblys are delivered
	// in a different watch, and thus can potentially be observed later, even though
	// they happened before node removal.
	if (len(n.assemblys) == 0 && len(n.builds) == 0 && len(n.services) == 0) && n.node == nil {
		delete(cache.nodes, node.Id)
	}
	return nil
}
