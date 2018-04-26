/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package runtime

import (
	"fmt"
	"github.com/golang/glog"
	"sync"
	"time"
)

var (
	// TODO(yifan): Maybe set the them as parameters for NewCache().
	defaultCachePeriod = time.Second * 2
)

type RuntimeCache interface {
	GetAssemblys() ([]*Assembly, error)
	ForceUpdateIfOlder(time.Time) error
}

// NewRuntimeCache creates a container runtime cache.
func NewRuntimeCache(getters map[Virtualization]Provisioner) (RuntimeCache, error) {
	return &runtimeCache{
		getters: getters,
	}, nil
}

// runtimeCache caches a list of assemblys. It records a timestamp (cacheTime) right
// before updating the assemblys, so the timestamp is at most as new as the assemblys
// (and can be slightly older). The timestamp always moves forward. Callers are
// expected not to modify the assemblys returned from GetAssemblys.
type runtimeCache struct {
	sync.Mutex
	// The underlying container runtime used to update the cache.
	getters map[Virtualization]Provisioner
	// Last time when cache was updated.
	cacheTime time.Time
	// The content of the cache.
	assemblys []*Assembly
}

// GetAssemblys returns the cached assemblys if they are not outdated; otherwise, it
// retrieves the latest assemblys and return them.
func (r *runtimeCache) GetAssemblys() ([]*Assembly, error) {
	r.Lock()
	defer r.Unlock()
	if time.Since(r.cacheTime) > defaultCachePeriod {
		if err := r.updateCache(); err != nil {
			return nil, err
		}
	}
	return r.assemblys, nil
}

func (r *runtimeCache) ForceUpdateIfOlder(minExpectedCacheTime time.Time) error {
	r.Lock()
	defer r.Unlock()
	if r.cacheTime.Before(minExpectedCacheTime) {
		return r.updateCache()
	}
	return nil
}

func (r *runtimeCache) updateCache() error {
	assemblys, timestamp, err := r.getAssemblysWithTimestamp()
	if err != nil {
		return err
	}
	r.assemblys, r.cacheTime = assemblys, timestamp
	return nil
}

// getAssemblysWithTimestamp records a timestamp and retrieves assemblys from all getters.
func (r *runtimeCache) getAssemblysWithTimestamp() ([]*Assembly, time.Time, error) {
	// Always record the timestamp before getting the assemblys to avoid stale assemblys.
	allAssemblys := make([]*Assembly, 0)
	var errs []error
	timestamp := time.Now()

	for rtype, getter := range r.getters {
		if assemblys, err := getter.GetAssemblys(false); err != nil {
			glog.Infof("Failed to get assemblys from runtime (%s) err: [%v]", rtype, err)
			errs = append(errs, err)
		} else {
			allAssemblys = append(allAssemblys, assemblys...)
		}
	}

	if len(r.getters) == len(errs) {
		return nil, timestamp, fmt.Errorf("ERRORS [%v]", errs)
	}

	return allAssemblys, timestamp, nil
}
