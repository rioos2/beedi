/* Copyright (c) 2018 Rio Advancement Inc. */

package schedulercache

import (
	"fmt"
	"sync"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

type buildCache struct {
	// This mutex guards all fields within this cache struct.
	mu sync.Mutex
	// a set of assumed build keys.
	buildStates map[string]*buildState
	// The key could further be used to get an entry in buildStates.
	assumedBuilds map[string]bool

	schedCache *schedulerCache
	*schedulerCache
}

type buildState struct {
	build *v1.Build
	// Used by assumedAssembly to determinate expiration.
	deadline *time.Time
	// Used to block cache from expiring assumedService if binding still runs
	bindingFinished bool
}

func (cache *buildCache) init(schedCache *schedulerCache) *buildCache {
	return &buildCache{
		schedCache:     schedCache,
		assumedBuilds:  make(map[string]bool),
		buildStates:    make(map[string]*buildState),
		schedulerCache: schedCache,
	}
}

func (cache *buildCache) List(selector labels.Selector, _ interface{}) (interface{}, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	var builds []*v1.Build
	for _, info := range cache.schedCache.ListNode() {
		for _, build := range info.builds {
			if selector.Matches(labels.Set(build.Labels)) {
				builds = append(builds, build)
			}
		}
	}
	return builds, nil
}

func (cache *buildCache) Assume(obj interface{}) error {
	build, _ := obj.(*v1.Build)
	key, err := getBuildKey(build)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if _, ok := cache.buildStates[key]; ok {
		return fmt.Errorf("build %v state wasn't initial but get assumed", key)
	} else {
	}

	cache.addBuild(build)
	ps := &buildState{
		build: build,
	}
	cache.buildStates[key] = ps
	cache.assumedBuilds[key] = true
	return nil
}

func (cache *buildCache) FinishBinding(obj interface{}) error {
	build, _ := obj.(*v1.Build)
	return cache.finishBinding(build, time.Now())
}

// finishBinding exists to make tests determinitistic by injecting now as an argument
func (cache *buildCache) finishBinding(build *v1.Build, now time.Time) error {
	key, err := getBuildKey(build)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	glog.V(5).Infof("Finished binding for build %v. Can be expired.", key)
	currState, ok := cache.buildStates[key]
	if ok && cache.assumedBuilds[key] {
		dl := now.Add(cache.schedCache.ttl)
		currState.bindingFinished = true
		currState.deadline = &dl
	}
	return nil
}

func (cache *buildCache) Forget(obj interface{}) error {
	build, _ := obj.(*v1.Build)
	key, err := getBuildKey(build)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.buildStates[key]
	if ok && currState.build.GetNodeID() != build.GetNodeID() {
		return fmt.Errorf("build %v state was assumed on a different node", key)
	}

	switch {
	// Only assumed build can be forgotten.
	case ok && cache.assumedBuilds[key]:
		err := cache.removeBuild(build)
		if err != nil {
			return err
		}
		delete(cache.assumedBuilds, key)
		delete(cache.buildStates, key)
	default:
		return fmt.Errorf("build %v state wasn't assumed but get forgotten", key)
	}
	return nil
}

// Assumes that lock is already acquired.
func (cache *buildCache) addBuild(build *v1.Build) {
	n, ok := cache.schedCache.ListNode()[build.GetNodeID()]
	if !ok {
		n = NewNodeInfo()
		cache.schedCache.UpdateNodeIdToInfoMap(map[string]*NodeInfo{build.GetNodeID(): n})
	}
	n.addBuild(build)
}

// Assumes that lock is already acquired.
func (cache *buildCache) updateBuild(oldBuild, newBuild *v1.Build) error {
	if err := cache.removeBuild(oldBuild); err != nil {
		return err
	}
	cache.addBuild(newBuild)
	return nil
}

// Assumes that lock is already acquired.
func (cache *buildCache) removeBuild(build *v1.Build) error {
	n, ok := cache.schedCache.ListNode()[build.GetNodeID()]
	if !ok {
		return fmt.Errorf("Node (%s) has been removed from cache", build.GetNodeID())
	}
	if err := n.removeBuild(build); err != nil {
		return err
	}
	return nil
}

func (cache *buildCache) Add(obj interface{}) error {
	build, _ := obj.(*v1.Build)
	key, err := getBuildKey(build)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.buildStates[key]
	switch {
	case ok && cache.assumedBuilds[key]:
		if currState.build.GetNodeID() != build.GetNodeID() {
			// The build was added to a different node than it was assumed to.
			glog.Warningf("Build %v assumed to a different node than added to.", key)
			// Clean this up.
			cache.removeBuild(currState.build)
			cache.addBuild(build)
		}
		delete(cache.assumedBuilds, key)
		cache.buildStates[key].deadline = nil
	case !ok:
		// Build was expired. We should add it back.
		cache.addBuild(build)
		ps := &buildState{
			build: build,
		}
		cache.buildStates[key] = ps
	default:
		return fmt.Errorf("build was already in added state. Build key: %v", key)
	}
	return nil
}

func (cache *buildCache) Update(oldobj, newobj interface{}) error {
	newBuild, _ := newobj.(*v1.Build)
	oldBuild, _ := oldobj.(*v1.Build)
	key, err := getBuildKey(oldBuild)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.buildStates[key]
	switch {
	// An assumed build won't have Update/Remove event. It needs to have Add event
	// before Update event, in which case the state would change from Assumed to Added.
	case ok && !cache.assumedBuilds[key]:
		if currState.build.GetNodeID() != newBuild.GetNodeID() {
			glog.Errorf("Build %v updated on a different node than previously added to.", key)
			glog.Fatalf("Schedulercache is corrupted and can badly affect scheduling decisions")
		}
		if err := cache.updateBuild(oldBuild, newBuild); err != nil {
			return err
		}
	default:
		return fmt.Errorf("build %v state wasn't added but get updated", key)
	}
	return nil
}

func (cache *buildCache) Remove(obj interface{}) error {
	build, _ := obj.(*v1.Build)
	key, err := getBuildKey(build)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.buildStates[key]
	switch {
	// An assumed build won't have Delete/Remove event. It needs to have Add event
	// before Remove event, in which case the state would change from Assumed to Added.
	case ok && !cache.assumedBuilds[key]:
		if currState.build.GetNodeID() != build.GetNodeID() {
			glog.Errorf("Build %v removed from a different node than previously added to.", key)
			glog.Fatalf("Schedulercache is corrupted and can badly affect scheduling decisions")
		}
		err := cache.removeBuild(currState.build)
		if err != nil {
			return err
		}
		delete(cache.buildStates, key)
	default:
		return fmt.Errorf("build state wasn't added but get removed. Build key: %v", key)
	}
	return nil
}

func (cache *buildCache) cleanupExpiredAssumedBuilds() {
	cache.cleanupAssumedBuilds(time.Now())
}

func (cache *buildCache) run() {
	go wait.Until(cache.cleanupExpiredAssumedBuilds, cache.schedCache.period, cache.schedCache.stop)
}

// cleanupAssumedBuilds exists for making test deterministic by taking time as input argument.
func (cache *buildCache) cleanupAssumedBuilds(now time.Time) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	// The size of assumedBuilds should be small
	for key := range cache.assumedBuilds {
		ps, ok := cache.buildStates[key]
		if !ok {
			panic("Key found in assumed set but not in buildStates. Potentially a logical error.")
		}
		if !ps.bindingFinished {
			glog.Warningf("Couldn't expire cache for build %v/%v. Binding is still in progress.",
				ps.build.Namespace, ps.build.Name)
			continue
		}
		if now.After(*ps.deadline) {
			glog.Warningf("Build %s/%s expired", ps.build.Namespace, ps.build.Name)
			if err := cache.expireBuild(key, ps); err != nil {
				glog.Errorf("ExpireBuild failed for %s: %v", key, err)
			}
		}
	}
}

func (cache *buildCache) expireBuild(key string, ps *buildState) error {
	if err := cache.removeBuild(ps.build); err != nil {
		return err
	}
	delete(cache.assumedBuilds, key)
	delete(cache.buildStates, key)
	return nil
}

// getBuildKey returns the string key of a build.
func getBuildKey(build *v1.Build) (string, error) {
	if len(build.Id) <= 0 {
		return "", fmt.Errorf("Build key is empty")
	}
	return build.Id, nil
}
