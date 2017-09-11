/*
Copyright 2015 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package metrics
/*
import (
	"sync"
	"time"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	 riovirt "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

const (
	NodeletSubsystem           = "nodelet"
	AssemblyWorkerLatencyKey        = "assembly_worker_latency_microseconds"
	AssemblyStartLatencyKey         = "assembly_start_latency_microseconds"
	CgroupManagerOperationsKey = "cgroup_manager_latency_microseconds"
	LibvirtOperationsLatencyKey = "docker_operations_latency_microseconds"
	LibvirtOperationsKey        = "docker_operations"
	LibvirtOperationsErrorsKey  = "docker_operations_errors"
	LibvirtOperationsTimeoutKey = "docker_operations_timeout"
	AssemblyWorkerStartLatencyKey   = "assembly_worker_start_latency_microseconds"
	PLEGRelistLatencyKey       = "pleg_relist_latency_microseconds"
	PLEGRelistIntervalKey      = "pleg_relist_interval_microseconds"
	EvictionStatsAgeKey        = "eviction_stats_age_microseconds"
	// Metrics keys of remote runtime operations
	RuntimeOperationsKey        = "runtime_operations"
	RuntimeOperationsLatencyKey = "runtime_operations_latency_microseconds"
	RuntimeOperationsErrorsKey  = "runtime_operations_errors"
)

var (
	// ContainersPerAssemblyCount = prometheus.NewSummary(
	// 	prometheus.SummaryOpts{
	// 		Subsystem: NodeletSubsystem,
	// 		Name:      "containers_per_assembly_count",
	// 		Help:      "The number of containers per assembly.",
	// 	},
	// )
	AssemblyWorkerLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      AssemblyWorkerLatencyKey,
			Help:      "Latency in microseconds to sync a single assembly. Broken down by operation type: create, update, or sync",
		},
		[]string{"operation_type"},
	)
	AssemblyStartLatency = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      AssemblyStartLatencyKey,
			Help:      "Latency in microseconds for a single assembly to go from pending to running. Broken down by assemblyname.",
		},
	)
	CgroupManagerLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      CgroupManagerOperationsKey,
			Help:      "Latency in microseconds for cgroup manager operations. Broken down by method.",
		},
		[]string{"operation_type"},
	)
	AssemblyWorkerStartLatency = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      AssemblyWorkerStartLatencyKey,
			Help:      "Latency in microseconds from seeing a assembly to starting a worker.",
		},
	)
	// TODO(random-liu): Move the following docker metrics into shim once dockertools is deprecated.
	LibvirtOperationsLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      LibvirtOperationsLatencyKey,
			Help:      "Latency in microseconds of Libvirt operations. Broken down by operation type.",
		},
		[]string{"operation_type"},
	)
	LibvirtOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      LibvirtOperationsKey,
			Help:      "Cumulative number of Libvirt operations by operation type.",
		},
		[]string{"operation_type"},
	)
	LibvirtOperationsErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      LibvirtOperationsErrorsKey,
			Help:      "Cumulative number of Libvirt operation errors by operation type.",
		},
		[]string{"operation_type"},
	)
	LibvirtOperationsTimeout = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      LibvirtOperationsTimeoutKey,
			Help:      "Cumulative number of Libvirt operation timeout by operation type.",
		},
		[]string{"operation_type"},
	)
	PLEGRelistLatency = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      PLEGRelistLatencyKey,
			Help:      "Latency in microseconds for relisting assemblys in PLEG.",
		},
	)
	PLEGRelistInterval = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      PLEGRelistIntervalKey,
			Help:      "Interval in microseconds between relisting in PLEG.",
		},
	)
	// Metrics of remote runtime operations.
	RuntimeOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      RuntimeOperationsKey,
			Help:      "Cumulative number of runtime operations by operation type.",
		},
		[]string{"operation_type"},
	)
	RuntimeOperationsLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      RuntimeOperationsLatencyKey,
			Help:      "Latency in microseconds of runtime operations. Broken down by operation type.",
		},
		[]string{"operation_type"},
	)
	RuntimeOperationsErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      RuntimeOperationsErrorsKey,
			Help:      "Cumulative number of runtime operation errors by operation type.",
		},
		[]string{"operation_type"},
	)
	EvictionStatsAge = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      EvictionStatsAgeKey,
			Help:      "Time between when stats are collected, and when assembly is evicted based on those stats by eviction signal",
		},
		[]string{"eviction_signal"},
	)
)

var registerMetrics sync.Once

// Register all metrics.
func Register(containerCache riovirt.RuntimeCache) {
	// Register the metrics.
	registerMetrics.Do(func() {
		prometheus.MustRegister(AssemblyWorkerLatency)
		prometheus.MustRegister(AssemblyStartLatency)
		prometheus.MustRegister(LibvirtOperationsLatency)
		prometheus.MustRegister(CgroupManagerLatency)
		prometheus.MustRegister(AssemblyWorkerStartLatency)
		prometheus.MustRegister(ContainersPerAssemblyCount)
		prometheus.MustRegister(LibvirtOperations)
		prometheus.MustRegister(LibvirtOperationsErrors)
		prometheus.MustRegister(LibvirtOperationsTimeout)
		// prometheus.MustRegister(newAssemblyAndContainerCollector(containerCache))
		prometheus.MustRegister(PLEGRelistLatency)
		prometheus.MustRegister(PLEGRelistInterval)
		prometheus.MustRegister(RuntimeOperations)
		prometheus.MustRegister(RuntimeOperationsLatency)
		prometheus.MustRegister(RuntimeOperationsErrors)
		prometheus.MustRegister(EvictionStatsAge)
	})
}

// Gets the time since the specified start in microseconds.
func SinceInMicroseconds(start time.Time) float64 {
	return float64(time.Since(start).Nanoseconds() / time.Microsecond.Nanoseconds())
}

func newAssemblyAndContainerCollector(containerCache riovirt.RuntimeCache) *assemblyAndContainerCollector {
	return &assemblyAndContainerCollector{
		containerCache: containerCache,
	}
}

// Custom collector for current assembly and container counts.
type assemblyAndContainerCollector struct {
	// Cache for accessing information about running containers.
	containerCache riovirt.RuntimeCache
}

// TODO(vmarmol): Split by source?
var (
	runningAssemblyCountDesc = prometheus.NewDesc(
		prometheus.BuildFQName("", NodeletSubsystem, "running_assembly_count"),
		"Number of assemblys currently running",
		nil, nil)
	runningContainerCountDesc = prometheus.NewDesc(
		prometheus.BuildFQName("", NodeletSubsystem, "running_container_count"),
		"Number of containers currently running",
		nil, nil)
)

func (pc *assemblyAndContainerCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- runningAssemblyCountDesc
	ch <- runningContainerCountDesc
}

func (pc *assemblyAndContainerCollector) Collect(ch chan<- prometheus.Metric) {
	runningAssemblys, err := pc.containerCache.GetAssemblys()
	if err != nil {
		glog.Warningf("Failed to get running container information while collecting metrics: %v", err)
		return
	}

	runningContainers := 0
	for _, p := range runningAssemblys {
		runningContainers += len(p.Containers)
	}
	ch <- prometheus.MustNewConstMetric(
		runningAssemblyCountDesc,
		prometheus.GaugeValue,
		float64(len(runningAssemblys)))
	ch <- prometheus.MustNewConstMetric(
		runningContainerCountDesc,
		prometheus.GaugeValue,
		float64(runningContainers))
}

*/
