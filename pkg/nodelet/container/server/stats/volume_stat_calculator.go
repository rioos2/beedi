/*
Copyright (c) 2018 Rio Advancement Inc.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package stats

import (
	"sync"
	"sync/atomic"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	stats "gitlab.com/rioos/beedi/pkg/nodelet/apis/stats/v1alpha1"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"

	"github.com/golang/glog"
)

// volumeStatCalculator calculates volume metrics for a given assembly periodically in the background and caches the result
type volumeStatCalculator struct {
	statsProvider StatsProvider
	jitterPeriod  time.Duration
	assembly      *v1.Assembly
	stopChannel   chan struct{}
	startO        sync.Once
	stopO         sync.Once
	latest        atomic.Value
}

// AssemblyVolumeStats encapsulates all VolumeStats for a assembly
type AssemblyVolumeStats struct {
	Volumes []stats.VolumeStats
}

// newVolumeStatCalculator creates a new VolumeStatCalculator
func newVolumeStatCalculator(statsProvider StatsProvider, jitterPeriod time.Duration, assembly *v1.Assembly) *volumeStatCalculator {
	return &volumeStatCalculator{
		statsProvider: statsProvider,
		jitterPeriod:  jitterPeriod,
		assembly:      assembly,
		stopChannel:   make(chan struct{}),
	}
}

// StartOnce starts assembly volume calc that will occur periodically in the background until s.StopOnce is called
func (s *volumeStatCalculator) StartOnce() *volumeStatCalculator {
	s.startO.Do(func() {
		go wait.JitterUntil(func() {
			s.calcAndStoreStats()
		}, s.jitterPeriod, 1.0, true, s.stopChannel)
	})
	return s
}

// StopOnce stops background assembly volume calculation.  Will not stop a currently executing calculations until
// they complete their current iteration.
func (s *volumeStatCalculator) StopOnce() *volumeStatCalculator {
	s.stopO.Do(func() {
		close(s.stopChannel)
	})
	return s
}

// getLatest returns the most recent AssemblyVolumeStats from the cache
func (s *volumeStatCalculator) GetLatest() (AssemblyVolumeStats, bool) {
	if result := s.latest.Load(); result == nil {
		return AssemblyVolumeStats{}, false
	} else {
		return result.(AssemblyVolumeStats), true
	}
}

// calcAndStoreStats calculates AssemblyVolumeStats for a given assembly and writes the result to the s.latest cache.
func (s *volumeStatCalculator) calcAndStoreStats() {
	// Find all Volumes for the Assembly
	volumes, found := s.statsProvider.ListVolumesForAssembly(s.assembly.UID)
	if !found {
		return
	}

	// Call GetMetrics on each Volume and copy the result to a new VolumeStats.FsStats
	stats := make([]stats.VolumeStats, 0, len(volumes))
	for name, v := range volumes {
		metric, err := v.GetMetrics()
		if err != nil {
			// Expected for Volumes that don't support Metrics
			if !volume.IsNotSupported(err) {
				glog.V(4).Infof("Failed to calculate volume metrics for assembly %s volume %s: %+v", format.Assembly(s.assembly), name, err)
			}
			continue
		}
		stats = append(stats, s.parseAssemblyVolumeStats(name, metric))
	}

	// Store the new stats
	s.latest.Store(AssemblyVolumeStats{Volumes: stats})
}

// parseAssemblyVolumeStats converts (internal) volume.Metrics to (external) stats.VolumeStats structures
func (s *volumeStatCalculator) parseAssemblyVolumeStats(assemblyName string, metric *volume.Metrics) stats.VolumeStats {
	available := uint64(metric.Available.Value())
	capacity := uint64(metric.Capacity.Value())
	used := uint64(metric.Used.Value())
	inodes := uint64(metric.Inodes.Value())
	inodesFree := uint64(metric.InodesFree.Value())
	inodesUsed := uint64(metric.InodesUsed.Value())
	return stats.VolumeStats{
		Name: assemblyName,
		FsStats: stats.FsStats{Time: metric.Time, AvailableBytes: &available, CapacityBytes: &capacity,
			UsedBytes: &used, Inodes: &inodes, InodesFree: &inodesFree, InodesUsed: &inodesUsed},
	}
}
