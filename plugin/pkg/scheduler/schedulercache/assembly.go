// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import (
	"fmt"
	"sync"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

type assemblyCache struct {
	// This mutex guards all fields within this cache struct.
	mu sync.Mutex
	// a set of assumed assembly keys.
	// The key could further be used to get an entry in assemblyStates.
	assumedAssemblys map[string]bool
	// a map from assembly key to assemblyState.
	assemblyStates map[string]*assemblyState

	schedCache *schedulerCache
	*schedulerCache
}

func (cache *assemblyCache) init(schedCache *schedulerCache) *assemblyCache {
	return &assemblyCache{
		schedCache:       schedCache,
		assumedAssemblys: make(map[string]bool),
		assemblyStates:   make(map[string]*assemblyState),
		schedulerCache:   schedCache,
	}
}

type assemblyState struct {
	assembly *v1.Assembly
	// Used by assumedAssembly to determinate expiration.
	deadline *time.Time
	// Used to block cache from expiring assumedAssembly if binding still runs
	bindingFinished bool
}

func (cache *assemblyCache) List(selector labels.Selector, _ interface{}) (interface{}, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	var assemblys []*v1.Assembly
	for _, info := range cache.schedCache.ListNode() {
		for _, assembly := range info.assemblys {
			if selector.Matches(labels.Set(assembly.Labels)) {
				assemblys = append(assemblys, assembly)
			}
		}
	}
	return assemblys, nil
}

func (cache *assemblyCache) Assume(obj interface{}) error {
	assembly, _ := obj.(*v1.Assembly)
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

func (cache *assemblyCache) FinishBinding(obj interface{}) error {
	assembly, _ := obj.(*v1.Assembly)
	return cache.finishBinding(assembly, time.Now())
}

// finishBinding exists to make tests determinitistic by injecting now as an argument
func (cache *assemblyCache) finishBinding(assembly *v1.Assembly, now time.Time) error {
	key, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	glog.V(5).Infof("Finished binding for assembly %v. Can be expired.", key)
	currState, ok := cache.assemblyStates[key]
	if ok && cache.assumedAssemblys[key] {
		dl := now.Add(cache.schedCache.ttl)
		currState.bindingFinished = true
		currState.deadline = &dl
	}
	return nil
}

func (cache *assemblyCache) Forget(obj interface{}) error {
	assembly, _ := obj.(*v1.Assembly)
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
func (cache *assemblyCache) addAssembly(assembly *v1.Assembly) {
	n, ok := cache.schedCache.ListNode()[assembly.GetNodeID()]
	if !ok {
		n = NewNodeInfo()
		cache.schedCache.UpdateNodeIdToInfoMap(map[string]*NodeInfo{assembly.GetNodeID(): n})
	}
	n.addAssembly(assembly)
}

// Assumes that lock is already acquired.
func (cache *assemblyCache) updateAssembly(oldAssembly, newAssembly *v1.Assembly) error {
	if err := cache.removeAssembly(oldAssembly); err != nil {
		return err
	}
	cache.addAssembly(newAssembly)
	return nil
}

// Assumes that lock is already acquired.
func (cache *assemblyCache) removeAssembly(assembly *v1.Assembly) error {
	n, ok := cache.schedCache.ListNode()[assembly.GetNodeID()]
	if !ok {
		return fmt.Errorf("Node (%s) has been removed from cache", assembly.GetNodeID())
	}
	if err := n.removeAssembly(assembly); err != nil {
		return err
	}
	return nil
}

func (cache *assemblyCache) Add(obj interface{}) error {
	assembly, _ := obj.(*v1.Assembly)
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

func (cache *assemblyCache) Update(oldobj, newobj interface{}) error {
	newAssembly, _ := newobj.(*v1.Assembly)
	oldAssembly, _ := oldobj.(*v1.Assembly)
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

func (cache *assemblyCache) Remove(obj interface{}) error {
	assembly, _ := obj.(*v1.Assembly)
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

func (cache *assemblyCache) Run() {
	go wait.Until(cache.cleanupExpiredAssumedAssemblys, cache.schedCache.period, cache.schedCache.stop)
}

func (cache *assemblyCache) cleanupExpiredAssumedAssemblys() {
	cache.cleanupAssumedAssemblys(time.Now())
}

// cleanupAssumedAssemblys exists for making test deterministic by taking time as input argument.
func (cache *assemblyCache) cleanupAssumedAssemblys(now time.Time) {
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

func (cache *assemblyCache) expireAssembly(key string, ps *assemblyState) error {
	if err := cache.removeAssembly(ps.assembly); err != nil {
		return err
	}
	delete(cache.assumedAssemblys, key)
	delete(cache.assemblyStates, key)
	return nil
}
