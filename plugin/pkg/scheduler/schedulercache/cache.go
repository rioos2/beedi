// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import (
	"fmt"
	"sync"
	"time"

	"github.com/golang/glog"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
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

	// This mutex guards all fields within this cache struct.
	mu sync.Mutex
	// a set of assumed assembly keys.
	// The key could further be used to get an entry in assemblyStates.
	assumedAssemblys map[string]bool
	// a map from assembly key to assemblyState.
	assemblyStates map[string]*assemblyState

	nodes map[string]*NodeInfo
	// The key could further be used to get an entry in serviceStates.
	assumedServices map[string]bool
	// a map from service key to serviceState.
	serviceStates map[string]*serviceState
	// a map from build key to buildStates.
	buildStates map[string]*buildState
	// The key could further be used to get an entry in buildStates.
	assumedBuilds map[string]bool
}

type assemblyState struct {
	assembly *v1.Assembly
	// Used by assumedAssembly to determinate expiration.
	deadline *time.Time
	// Used to block cache from expiring assumedAssembly if binding still runs
	bindingFinished bool
}

type serviceState struct {
	service *v1.Service
	// Used by assumedAssembly to determinate expiration.
	deadline *time.Time
	// Used to block cache from expiring assumedService if binding still runs
	bindingFinished bool
}

type buildState struct {
	build *buildapi.Build
	// Used by assumedAssembly to determinate expiration.
	deadline *time.Time
	// Used to block cache from expiring assumedService if binding still runs
	bindingFinished bool
}

func newSchedulerCache(ttl, period time.Duration, stop <-chan struct{}) *schedulerCache {
	return &schedulerCache{
		ttl:    ttl,
		period: period,
		stop:   stop,

		nodes:            make(map[string]*NodeInfo),
		assumedAssemblys: make(map[string]bool),
		assemblyStates:   make(map[string]*assemblyState),
		assumedServices:  make(map[string]bool),
		serviceStates:    make(map[string]*serviceState),
		assumedBuilds:    make(map[string]bool),
		buildStates:      make(map[string]*buildState),
	}
}

func (cache *schedulerCache) UpdateNodeIdToInfoMap(nodeIdToInfo map[string]*NodeInfo) error {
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

func (cache *schedulerCache) ListAssembly(selector labels.Selector) ([]*v1.Assembly, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	var assemblys []*v1.Assembly
	for _, info := range cache.nodes {
		for _, assembly := range info.assemblys {
			if selector.Matches(labels.Set(assembly.Labels)) {
				assemblys = append(assemblys, assembly)
			}
		}
	}
	return assemblys, nil
}

func (cache *schedulerCache) AssumeAssembly(assembly *v1.Assembly) error {
	key, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if _, ok := cache.assemblyStates[key]; ok {
		return fmt.Errorf("assembly %v state wasn't initial but get assumed", key)
	}

	cache.addAssembly(assembly)
	ps := &assemblyState{
		assembly: assembly,
	}
	cache.assemblyStates[key] = ps
	cache.assumedAssemblys[key] = true
	return nil
}

func (cache *schedulerCache) FinishAssemblyBinding(assembly *v1.Assembly) error {
	return cache.finishBinding(assembly, time.Now())
}

// finishBinding exists to make tests determinitistic by injecting now as an argument
func (cache *schedulerCache) finishBinding(assembly *v1.Assembly, now time.Time) error {
	key, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	glog.V(5).Infof("Finished binding for assembly %v. Can be expired.", key)
	currState, ok := cache.assemblyStates[key]
	if ok && cache.assumedAssemblys[key] {
		dl := now.Add(cache.ttl)
		currState.bindingFinished = true
		currState.deadline = &dl
	}
	return nil
}

func (cache *schedulerCache) ForgetAssembly(assembly *v1.Assembly) error {
	key, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.assemblyStates[key]
	if ok && currState.assembly.GetNodeID() != assembly.GetNodeID() {
		return fmt.Errorf("assembly %v state was assumed on a different node", key)
	}

	switch {
	// Only assumed assembly can be forgotten.
	case ok && cache.assumedAssemblys[key]:
		err := cache.removeAssembly(assembly)
		if err != nil {
			return err
		}
		delete(cache.assumedAssemblys, key)
		delete(cache.assemblyStates, key)
	default:
		return fmt.Errorf("assembly %v state wasn't assumed but get forgotten", key)
	}
	return nil
}

// Assumes that lock is already acquired.
func (cache *schedulerCache) addAssembly(assembly *v1.Assembly) {
	n, ok := cache.nodes[assembly.GetNodeID()]
	if !ok {
		n = NewNodeInfo()
		cache.nodes[assembly.GetNodeID()] = n
	}
	n.addAssembly(assembly)
}

// Assumes that lock is already acquired.
func (cache *schedulerCache) updateAssembly(oldAssembly, newAssembly *v1.Assembly) error {
	if err := cache.removeAssembly(oldAssembly); err != nil {
		return err
	}
	cache.addAssembly(newAssembly)
	return nil
}

// Assumes that lock is already acquired.
func (cache *schedulerCache) removeAssembly(assembly *v1.Assembly) error {
	n := cache.nodes[assembly.GetNodeID()]
	if err := n.removeAssembly(assembly); err != nil {
		return err
	}
	if len(n.assemblys) == 0 && n.node == nil {
		delete(cache.nodes, assembly.GetNodeID())
	}
	return nil
}

func (cache *schedulerCache) AddAssembly(assembly *v1.Assembly) error {
	key, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.assemblyStates[key]
	switch {
	case ok && cache.assumedAssemblys[key]:
		if currState.assembly.GetNodeID() != assembly.GetNodeID() {
			// The assembly was added to a different node than it was assumed to.
			glog.Warningf("Assembly %v assumed to a different node than added to.", key)
			// Clean this up.
			cache.removeAssembly(currState.assembly)
			cache.addAssembly(assembly)
		}
		delete(cache.assumedAssemblys, key)
		cache.assemblyStates[key].deadline = nil
	case !ok:
		// Assembly was expired. We should add it back.
		cache.addAssembly(assembly)
		ps := &assemblyState{
			assembly: assembly,
		}
		cache.assemblyStates[key] = ps
	default:
		return fmt.Errorf("assembly was already in added state. Assembly key: %v", key)
	}
	return nil
}

func (cache *schedulerCache) UpdateAssembly(oldAssembly, newAssembly *v1.Assembly) error {
	key, err := getAssemblyKey(oldAssembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.assemblyStates[key]
	switch {
	// An assumed assembly won't have Update/Remove event. It needs to have Add event
	// before Update event, in which case the state would change from Assumed to Added.
	case ok && !cache.assumedAssemblys[key]:
		if currState.assembly.GetNodeID() != newAssembly.GetNodeID() {
			glog.Errorf("Assembly %v updated on a different node than previously added to.", key)
			glog.Fatalf("Schedulercache is corrupted and can badly affect scheduling decisions")
		}
		if err := cache.updateAssembly(oldAssembly, newAssembly); err != nil {
			return err
		}
	default:
		return fmt.Errorf("assembly %v state wasn't added but get updated", key)
	}
	return nil
}

func (cache *schedulerCache) RemoveAssembly(assembly *v1.Assembly) error {
	key, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.assemblyStates[key]
	switch {
	// An assumed assembly won't have Delete/Remove event. It needs to have Add event
	// before Remove event, in which case the state would change from Assumed to Added.
	case ok && !cache.assumedAssemblys[key]:
		if currState.assembly.GetNodeID() != assembly.GetNodeID() {
			glog.Errorf("Assembly %v removed from a different node than previously added to.", key)
			glog.Fatalf("Schedulercache is corrupted and can badly affect scheduling decisions")
		}
		err := cache.removeAssembly(currState.assembly)
		if err != nil {
			return err
		}
		delete(cache.assemblyStates, key)
	default:
		return fmt.Errorf("assembly state wasn't added but get removed. Assembly key: %v", key)
	}
	return nil
}

func (cache *schedulerCache) AddNode(node *v1.Node) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	n, ok := cache.nodes[node.Id]
	if !ok {
		n = NewNodeInfo()
		cache.nodes[node.Id] = n
	}
	return n.SetNode(node)
}

func (cache *schedulerCache) UpdateNode(oldNode, newNode *v1.Node) error {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	n, ok := cache.nodes[newNode.Id]
	if !ok {
		n = NewNodeInfo()
		cache.nodes[newNode.Id] = n
	}
	return n.SetNode(newNode)
}

func (cache *schedulerCache) RemoveNode(node *v1.Node) error {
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
	if len(n.assemblys) == 0 && n.node == nil {
		delete(cache.nodes, node.Id)
	}
	return nil
}

func (cache *schedulerCache) run() {
	go wait.Until(cache.cleanupExpiredAssumedAssemblys, cache.period, cache.stop)
	go wait.Until(cache.cleanupExpiredAssumedServices, cache.period, cache.stop)
}

func (cache *schedulerCache) cleanupExpiredAssumedAssemblys() {
	cache.cleanupAssumedAssemblys(time.Now())
}

// cleanupAssumedAssemblys exists for making test deterministic by taking time as input argument.
func (cache *schedulerCache) cleanupAssumedAssemblys(now time.Time) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	// The size of assumedAssemblys should be small
	for key := range cache.assumedAssemblys {
		ps, ok := cache.assemblyStates[key]
		if !ok {
			panic("Key found in assumed set but not in assemblyStates. Potentially a logical error.")
		}
		if !ps.bindingFinished {
			glog.Warningf("Couldn't expire cache for assembly %v/%v. Binding is still in progress.",
				ps.assembly.Namespace, ps.assembly.Name)
			continue
		}
		if now.After(*ps.deadline) {
			glog.Warningf("Assembly %s/%s expired", ps.assembly.Namespace, ps.assembly.Name)
			if err := cache.expireAssembly(key, ps); err != nil {
				glog.Errorf("ExpireAssembly failed for %s: %v", key, err)
			}
		}
	}
}

func (cache *schedulerCache) expireAssembly(key string, ps *assemblyState) error {
	if err := cache.removeAssembly(ps.assembly); err != nil {
		return err
	}
	delete(cache.assumedAssemblys, key)
	delete(cache.assemblyStates, key)
	return nil
}
