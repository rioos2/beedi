/*Copyright (c) 2018 Rio Advancement Inc.*/

package metrics

import (
	"sync"
	"time"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/log"
	"github.com/prometheus/common/version"
	riocadvisor "gitlab.com/rioos/beedi/pkg/cadvisor"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodemetrics"
	"gopkg.in/alecthomas/kingpin.v2"
)

const (
	NodeletSubsystem           = "nodelet"
	PodWorkerLatencyKey        = "pod_worker_latency_microseconds"
	PodStartLatencyKey         = "pod_start_latency_microseconds"
	CgroupManagerOperationsKey = "cgroup_manager_latency_microseconds"
	DockerOperationsLatencyKey = "docker_operations_latency_microseconds"
	DockerOperationsKey        = "docker_operations"
	DockerOperationsErrorsKey  = "docker_operations_errors"
	DockerOperationsTimeoutKey = "docker_operations_timeout"
	PodWorkerStartLatencyKey   = "pod_worker_start_latency_microseconds"
	PLEGRelistLatencyKey       = "pleg_relist_latency_microseconds"
	PLEGRelistIntervalKey      = "pleg_relist_interval_microseconds"
	EvictionStatsAgeKey        = "eviction_stats_age_microseconds"
	// Metrics keys of remote runtime operations
	RuntimeOperationsKey        = "runtime_operations"
	RuntimeOperationsLatencyKey = "runtime_operations_latency_microseconds"
	RuntimeOperationsErrorsKey  = "runtime_operations_errors"

	VolumeStatsCapacityBytesKey  = "volume_stats_capacity_bytes"
	VolumeStatsAvailableBytesKey = "volume_stats_available_bytes"
	VolumeStatsUsedBytesKey      = "volume_stats_used_bytes"
	VolumeStatsInodesKey         = "volume_stats_inodes"
	VolumeStatsInodesFreeKey     = "volume_stats_inodes_free"
	VolumeStatsInodesUsedKey     = "volume_stats_inodes_used"
	// Metrics keys of device plugin operations
	DevicePluginRegistrationCountKey = "device_plugin_registration_count"
	DevicePluginAllocationLatencyKey = "device_plugin_alloc_latency_microseconds"
)

func init() {
	prometheus.MustRegister(version.NewCollector("node_exporter"))
}

var (
	ContainersPerPodCount = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      "containers_per_pod_count",
			Help:      "The number of containers per pod.",
		},
	)
	PodWorkerLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      PodWorkerLatencyKey,
			Help:      "Latency in microseconds to sync a single pod. Broken down by operation type: create, update, or sync",
		},
		[]string{"operation_type"},
	)
	PodStartLatency = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      PodStartLatencyKey,
			Help:      "Latency in microseconds for a single pod to go from pending to running. Broken down by podname.",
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
	PodWorkerStartLatency = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      PodWorkerStartLatencyKey,
			Help:      "Latency in microseconds from seeing a pod to starting a worker.",
		},
	)
	// TODO(random-liu): Move the following docker metrics into shim once dockertools is deprecated.
	DockerOperationsLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      DockerOperationsLatencyKey,
			Help:      "Latency in microseconds of Docker operations. Broken down by operation type.",
		},
		[]string{"operation_type"},
	)
	DockerOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      DockerOperationsKey,
			Help:      "Cumulative number of Docker operations by operation type.",
		},
		[]string{"operation_type"},
	)
	DockerOperationsErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      DockerOperationsErrorsKey,
			Help:      "Cumulative number of Docker operation errors by operation type.",
		},
		[]string{"operation_type"},
	)
	DockerOperationsTimeout = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      DockerOperationsTimeoutKey,
			Help:      "Cumulative number of Docker operation timeout by operation type.",
		},
		[]string{"operation_type"},
	)
	PLEGRelistLatency = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      PLEGRelistLatencyKey,
			Help:      "Latency in microseconds for relisting pods in PLEG.",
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
			Help:      "Time between when stats are collected, and when pod is evicted based on those stats by eviction signal",
		},
		[]string{"eviction_signal"},
	)
	DevicePluginRegistrationCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: NodeletSubsystem,
			Name:      DevicePluginRegistrationCountKey,
			Help:      "Cumulative number of device plugin registrations. Broken down by resource name.",
		},
		[]string{"resource_name"},
	)
	DevicePluginAllocationLatency = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Subsystem: NodeletSubsystem,
			Name:      DevicePluginAllocationLatencyKey,
			Help:      "Latency in microseconds to serve a device plugin Allocation request. Broken down by resource name.",
		},
		[]string{"resource_name"},
	)
)

var registerMetrics sync.Once

// Register all metrics.
func Register(containerCache rioruntime.RuntimeCache, cadvisor riocadvisor.Interface, collectors ...prometheus.Collector) error {
	// Register the metrics.
	nc, err := newAssemblyAndContainerCollector(containerCache, cadvisor)
	if err != nil {
		return err
	}
	registerMetrics.Do(func() {
		prometheus.MustRegister(PodWorkerLatency)
		prometheus.MustRegister(PodStartLatency)
		prometheus.MustRegister(DockerOperationsLatency)
		prometheus.MustRegister(CgroupManagerLatency)
		prometheus.MustRegister(PodWorkerStartLatency)
		prometheus.MustRegister(ContainersPerPodCount)
		prometheus.MustRegister(DockerOperations)
		prometheus.MustRegister(DockerOperationsErrors)
		prometheus.MustRegister(DockerOperationsTimeout)
		prometheus.MustRegister(nc)
		prometheus.MustRegister(PLEGRelistLatency)
		prometheus.MustRegister(PLEGRelistInterval)
		prometheus.MustRegister(RuntimeOperations)
		prometheus.MustRegister(RuntimeOperationsLatency)
		prometheus.MustRegister(RuntimeOperationsErrors)
		prometheus.MustRegister(EvictionStatsAge)
		for _, collector := range collectors {
			prometheus.MustRegister(collector)
		}
	})
	return nil
}

// Gets the time since the specified start in microseconds.
func SinceInMicroseconds(start time.Time) float64 {
	return float64(time.Since(start).Nanoseconds() / time.Microsecond.Nanoseconds())
}

func newAssemblyAndContainerCollector(containerCache rioruntime.RuntimeCache, cadvisor riocadvisor.Interface) (*podAndContainerCollector, error) {
	defaultEnabled := true
	log.AddFlags(kingpin.CommandLine)
	log.Infoln("Starting node_exporter", version.Info())
	log.Infoln("Build context", version.BuildContext())
	nodemetrics.RegisterCollector("cpu", defaultEnabled, nodemetrics.NewCPUCollector)
	nodemetrics.RegisterCollector("diskstats", defaultEnabled, nodemetrics.NewDiskstatsCollector)
	nodemetrics.RegisterCollector("meminfo", defaultEnabled, nodemetrics.NewMeminfoCollector)
	nodemetrics.RegisterCollector("procfs", defaultEnabled, nodemetrics.NewProcinfoCollector)
	nodemetrics.RegisterCollector("filesystem", defaultEnabled, nodemetrics.NewFilesystemCollector)
	nodemetrics.RegisterCollector("netdev", defaultEnabled, nodemetrics.NewNetDevCollector)

	nc, err := nodemetrics.NewNodeCollector()
	if err != nil {
		return nil, err
	}
	return &podAndContainerCollector{
		containerCache: containerCache,
		cadvisor:       cadvisor,
		nodeCollector:  nc,
	}, nil
}

// Custom collector for current pod and container counts.
type podAndContainerCollector struct {
	// Cache for accessing information about running containers.
	containerCache rioruntime.RuntimeCache
	cadvisor       riocadvisor.Interface
	nodeCollector  nodemetrics.NodeCollector
}

// TODO(vmarmol): Split by source?
var (
	runningPodCountDesc = prometheus.NewDesc(
		prometheus.BuildFQName("", NodeletSubsystem, "running_pod_count"),
		"Number of pods currently running",
		nil, nil)
	runningContainerCountDesc = prometheus.NewDesc(
		prometheus.BuildFQName("", NodeletSubsystem, "running_container_count"),
		"Number of containers currently running",
		nil, nil)

	machineInfoCoresDesc = prometheus.NewDesc("cpu_total",
		"Number of CPU cores on the machine.", nil, nil)
	machineInfoMemoryDesc = prometheus.NewDesc("memory_total",
		"Amount of memory installed on the machine.", nil, nil)
)

func (pc *podAndContainerCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- runningPodCountDesc
	ch <- runningContainerCountDesc
	pc.nodeCollector.Describe(ch)
}

func (pc *podAndContainerCollector) Collect(ch chan<- prometheus.Metric) {
	glog.Infof("nodelet collect metrics start")
	// // TODO: get container (assembly) list on runtime not yet implemented
	// runningPods, err := pc.containerCache.GetPods()
	// if err != nil {
	// 	glog.Warningf("Failed to get running container information while collecting metrics: %v", err)
	// 	return
	// }
	// runningContainers := 0
	// for _, p := range runningPods {
	// 	runningContainers += len(p.Containers)
	// }
	// ch <- prometheus.MustNewConstMetric(
	// 	runningPodCountDesc,
	// 	prometheus.GaugeValue,
	// 	float64(len(runningPods)))
	// ch <- prometheus.MustNewConstMetric(
	// 	runningContainerCountDesc,
	// 	prometheus.GaugeValue,
	// 	float64(runningContainers))

	pc.nodeCollector.Collect(ch)
}
