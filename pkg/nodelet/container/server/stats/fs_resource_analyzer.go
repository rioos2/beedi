/*Copyright (c) 2018 Rio Advancement Inc.*/

package stats

import (
	"sync"
	"sync/atomic"
	"time"

	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"

	"github.com/golang/glog"
)

// Map to AssemblyVolumeStats pointers since the addresses for map values are not constant and can cause pain
// if we need ever to get a pointer to one of the values (e.g. you can't)
type Cache map[string]*volumeStatCalculator

// fsResourceAnalyzerInterface is for embedding fs functions into ResourceAnalyzer
type fsResourceAnalyzerInterface interface {
	GetAssemblyVolumeStats(uid string) (AssemblyVolumeStats, bool)
}

// diskResourceAnalyzer provider stats about fs resource usage
type fsResourceAnalyzer struct {
	statsProvider     StatsProvider
	calcPeriod        time.Duration
	cachedVolumeStats atomic.Value
	startOnce         sync.Once
}

var _ fsResourceAnalyzerInterface = &fsResourceAnalyzer{}

// newFsResourceAnalyzer returns a new fsResourceAnalyzer implementation
func newFsResourceAnalyzer(statsProvider StatsProvider, calcVolumePeriod time.Duration) *fsResourceAnalyzer {
	r := &fsResourceAnalyzer{
		statsProvider: statsProvider,
		calcPeriod:    calcVolumePeriod,
	}
	r.cachedVolumeStats.Store(make(Cache))
	return r
}

// Start eager background caching of volume stats.
func (s *fsResourceAnalyzer) Start() {
	s.startOnce.Do(func() {
		if s.calcPeriod <= 0 {
			glog.Info("Volume stats collection disabled.")
			return
		}
		glog.Info("Starting FS ResourceAnalyzer")
		go wait.Forever(func() { s.updateCachedAssemblyVolumeStats() }, s.calcPeriod)
	})
}

// updateCachedAssemblyVolumeStats calculates and caches the AssemblyVolumeStats for every Assembly known to the nodelet.
func (s *fsResourceAnalyzer) updateCachedAssemblyVolumeStats() {
	oldCache := s.cachedVolumeStats.Load().(Cache)
	newCache := make(Cache)

	// Copy existing entries to new map, creating/starting new entries for assemblys missing from the cache
	for _, assembly := range s.statsProvider.GetAssemblys() {
		if value, found := oldCache[assembly.Id]; !found {
			newCache[assembly.Id] = newVolumeStatCalculator(s.statsProvider, s.calcPeriod, assembly).StartOnce()
		} else {
			newCache[assembly.Id] = value
		}
	}

	// Stop entries for assemblys that have been deleted
	for uid, entry := range oldCache {
		if _, found := newCache[uid]; !found {
			entry.StopOnce()
		}
	}

	// Update the cache reference
	s.cachedVolumeStats.Store(newCache)
}

// GetAssemblyVolumeStats returns the AssemblyVolumeStats for a given assembly.  Results are looked up from a cache that
// is eagerly populated in the background, and never calculated on the fly.
func (s *fsResourceAnalyzer) GetAssemblyVolumeStats(uid string) (AssemblyVolumeStats, bool) {
	cache := s.cachedVolumeStats.Load().(Cache)
	if statCalc, found := cache[uid]; !found {
		// TODO: Differentiate between stats being empty
		// See issue #20679
		return AssemblyVolumeStats{}, false
	} else {
		return statCalc.GetLatest()
	}
}
