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

package eviction

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	//	v1qos "gitlab.com/rioos/beedi/pkg/api/v1/helper/qos"
	"gitlab.com/rioos/beedi/pkg/features"
	statsapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/stats/v1"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/cm"
	evictionapi "gitlab.com/rioos/beedi/pkg/nodelet/container/eviction/api"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/metrics"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/stats"
	nodelettypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
)

const (
	assemblyCleanupTimeout  = 30 * time.Second
	assemblyCleanupPollFreq = time.Second
)

// managerImpl implements Manager
type managerImpl struct {
	//  used to track time
	clock clock.Clock
	// config is how the manager is configured
	config Config
	// the function to invoke to kill a assembly
	killAssemblyFunc KillAssemblyFunc
	// the interface that knows how to do image gc
	imageGC ImageGC
	// the interface that knows how to do image gc
	containerGC ContainerGC
	// protects access to internal state
	sync.RWMutex
	// node conditions are the set of conditions present
	nodeConditions []v1.NodeConditionType
	// captures when a node condition was last observed based on a threshold being met
	nodeConditionsLastObservedAt nodeConditionsObservedAt
	// nodeRef is a reference to the node
	nodeRef *clientv1.ObjectReference
	// used to record events about the node
	recorder record.EventRecorder
	// used to measure usage stats on system
	summaryProvider stats.SummaryProvider
	// records when a threshold was first observed
	thresholdsFirstObservedAt thresholdsObservedAt
	// records the set of thresholds that have been met (including graceperiod) but not yet resolved
	thresholdsMet []evictionapi.Threshold
	// resourceToRankFunc maps a resource to ranking function for that resource.
	resourceToRankFunc map[v1.ResourceName]rankFunc
	// resourceToNodeReclaimFuncs maps a resource to an ordered list of functions that know how to reclaim that resource.
	resourceToNodeReclaimFuncs map[v1.ResourceName]nodeReclaimFuncs
	// last observations from synchronize
	lastObservations signalObservations
	// notifiersInitialized indicates if the threshold notifiers have been initialized (i.e. synchronize() has been called once)
	notifiersInitialized bool
	// dedicatedImageFs indicates if imagefs is on a separate device from the rootfs
	dedicatedImageFs *bool
}

// ensure it implements the required interface
var _ Manager = &managerImpl{}

// NewManager returns a configured Manager and an associated admission handler to enforce eviction configuration.
func NewManager(
	summaryProvider stats.SummaryProvider,
	config Config,
	killAssemblyFunc KillAssemblyFunc,
	imageGC ImageGC,
	containerGC ContainerGC,
	recorder record.EventRecorder,
	nodeRef *clientv1.ObjectReference,
	clock clock.Clock) (Manager, lifecycle.AssemblyAdmitHandler) {
	manager := &managerImpl{
		clock:            clock,
		killAssemblyFunc: killAssemblyFunc,
		imageGC:          imageGC,
		containerGC:      containerGC,
		config:           config,
		recorder:         recorder,
		summaryProvider:  summaryProvider,
		nodeRef:          nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
		dedicatedImageFs:             nil,
	}
	return manager, manager
}

// Admit rejects a assembly if its not safe to admit for node stability.
func (m *managerImpl) Admit(attrs *lifecycle.AssemblyAdmitAttributes) lifecycle.AssemblyAdmitResult {
	m.RLock()
	defer m.RUnlock()
	if len(m.nodeConditions) == 0 {
		return lifecycle.AssemblyAdmitResult{Admit: true}
	}
	// Admit Critical assemblys even under resource pressure since they are required for system stability.
	// https://github.com/rioos/rioos/issues/40573 has more details.
	/*if utilfeature.DefaultFeatureGate.Enabled(features.ExperimentalCriticalPodAnnotation) && nodelettypes.IsCriticalAssembly(attrs.Assembly) {
		return lifecycle.AssemblyAdmitResult{Admit: true}
	}
	// the node has memory pressure, admit if not best-effort
	if hasNodeCondition(m.nodeConditions, v1.NodeMemoryPressure) {
		notBestEffort := v1.AssemblyQOSBestEffort != v1qos.GetAssemblyQOS(attrs.Assembly)
		if notBestEffort {
			return lifecycle.AssemblyAdmitResult{Admit: true}
		}
	}
	*/
	// reject assemblys when under memory pressure (if assembly is best effort), or if under disk pressure.
	//glog.Warningf("Failed to admit assembly %s - node has conditions: %v", format.Assembly(attrs.Assembly), m.nodeConditions)
	return lifecycle.AssemblyAdmitResult{
		Admit:   false,
		Reason:  reason,
		Message: fmt.Sprintf(message, m.nodeConditions),
	}
}

// Start starts the control loop to observe and response to low compute resources.
func (m *managerImpl) Start(diskInfoProvider DiskInfoProvider, assemblyFunc ActiveAssemblysFunc, assemblyCleanedUpFunc AssemblyCleanedUpFunc, nodeProvider NodeProvider, monitoringInterval time.Duration) {
	// start the eviction manager monitoring
	go func() {
		for {
			if evictedAssemblys := m.synchronize(diskInfoProvider, assemblyFunc, nodeProvider); evictedAssemblys != nil {
				glog.Infof("eviction manager: assemblys %s evicted, waiting for assembly to be cleaned up", format.Assemblys(evictedAssemblys))
				m.waitForAssemblysCleanup(assemblyCleanedUpFunc, evictedAssemblys)
			} else {
				time.Sleep(monitoringInterval)
			}
		}
	}()
}

// IsUnderMemoryPressure returns true if the node is under memory pressure.
func (m *managerImpl) IsUnderMemoryPressure() bool {
	m.RLock()
	defer m.RUnlock()
	return hasNodeCondition(m.nodeConditions, v1.NodeMemoryPressure)
}

// IsUnderDiskPressure returns true if the node is under disk pressure.
func (m *managerImpl) IsUnderDiskPressure() bool {
	m.RLock()
	defer m.RUnlock()
	return hasNodeCondition(m.nodeConditions, v1.NodeDiskPressure)
}

func startMemoryThresholdNotifier(thresholds []evictionapi.Threshold, observations signalObservations, hard bool, handler thresholdNotifierHandlerFunc) error {
	for _, threshold := range thresholds {
		if threshold.Signal != evictionapi.SignalMemoryAvailable || hard != isHardEvictionThreshold(threshold) {
			continue
		}
		observed, found := observations[evictionapi.SignalMemoryAvailable]
		if !found {
			continue
		}
		cgroups, err := cm.GetCgroupSubsystems()
		if err != nil {
			return err
		}
		// TODO add support for eviction from --cgroup-root
		cgpath, found := cgroups.MountPoints["memory"]
		if !found || len(cgpath) == 0 {
			return fmt.Errorf("memory cgroup mount point not found")
		}
		attribute := "memory.usage_in_bytes"
		quantity := evictionapi.GetThresholdQuantity(threshold.Value, observed.capacity)
		usageThreshold := resource.NewQuantity(observed.capacity.Value(), resource.DecimalSI)
		usageThreshold.Sub(*quantity)
		description := fmt.Sprintf("<%s available", formatThresholdValue(threshold.Value))
		memcgThresholdNotifier, err := NewMemCGThresholdNotifier(cgpath, attribute, usageThreshold.String(), description, handler)
		if err != nil {
			return err
		}
		go memcgThresholdNotifier.Start(wait.NeverStop)
		return nil
	}
	return nil
}

// synchronize is the main control loop that enforces eviction thresholds.
// Returns the assembly that was killed, or nil if no assembly was killed.
func (m *managerImpl) synchronize(diskInfoProvider DiskInfoProvider, assemblyFunc ActiveAssemblysFunc, nodeProvider NodeProvider) []*v1.Assembly {
	// if we have nothing to do, just return
	thresholds := m.config.Thresholds
	if len(thresholds) == 0 {
		return nil
	}

	glog.V(3).Infof("eviction manager: synchronize housekeeping")
	// build the ranking functions (if not yet known)
	// TODO: have a function in cadvisor that lets us know if global housekeeping has completed
	if m.dedicatedImageFs == nil {
		hasImageFs, ok := diskInfoProvider.HasDedicatedImageFs()
		if ok != nil {
			return nil
		}
		m.dedicatedImageFs = &hasImageFs
		m.resourceToRankFunc = buildResourceToRankFunc(hasImageFs)
		m.resourceToNodeReclaimFuncs = buildResourceToNodeReclaimFuncs(m.imageGC, m.containerGC, hasImageFs)
	}

	activeAssemblys := assemblyFunc()
	// make observations and get a function to derive assembly usage stats relative to those observations.
	observations, statsFunc, err := makeSignalObservations(m.summaryProvider, nodeProvider, activeAssemblys, *m.dedicatedImageFs)
	if err != nil {
		glog.Errorf("eviction manager: unexpected err: %v", err)
		return nil
	}
	debugLogObservations("observations", observations)

	// attempt to create a threshold notifier to improve eviction response time
	if m.config.KernelMemcgNotification && !m.notifiersInitialized {
		glog.Infof("eviction manager attempting to integrate with kernel memcg notification api")
		m.notifiersInitialized = true
		// start soft memory notification
		err = startMemoryThresholdNotifier(m.config.Thresholds, observations, false, func(desc string) {
			glog.Infof("soft memory eviction threshold crossed at %s", desc)
			// TODO wait grace period for soft memory limit
			m.synchronize(diskInfoProvider, assemblyFunc, nodeProvider)
		})
		if err != nil {
			glog.Warningf("eviction manager: failed to create hard memory threshold notifier: %v", err)
		}
		// start hard memory notification
		err = startMemoryThresholdNotifier(m.config.Thresholds, observations, true, func(desc string) {
			glog.Infof("hard memory eviction threshold crossed at %s", desc)
			m.synchronize(diskInfoProvider, assemblyFunc, nodeProvider)
		})
		if err != nil {
			glog.Warningf("eviction manager: failed to create soft memory threshold notifier: %v", err)
		}
	}

	// determine the set of thresholds met independent of grace period
	thresholds = thresholdsMet(thresholds, observations, false)
	debugLogThresholdsWithObservation("thresholds - ignoring grace period", thresholds, observations)

	// determine the set of thresholds previously met that have not yet satisfied the associated min-reclaim
	if len(m.thresholdsMet) > 0 {
		thresholdsNotYetResolved := thresholdsMet(m.thresholdsMet, observations, true)
		thresholds = mergeThresholds(thresholds, thresholdsNotYetResolved)
	}
	debugLogThresholdsWithObservation("thresholds - reclaim not satisfied", thresholds, observations)

	// determine the set of thresholds whose stats have been updated since the last sync
	thresholds = thresholdsUpdatedStats(thresholds, observations, m.lastObservations)
	debugLogThresholdsWithObservation("thresholds - updated stats", thresholds, observations)

	// track when a threshold was first observed
	now := m.clock.Now()
	thresholdsFirstObservedAt := thresholdsFirstObservedAt(thresholds, m.thresholdsFirstObservedAt, now)

	// the set of node conditions that are triggered by currently observed thresholds
	nodeConditions := nodeConditions(thresholds)
	if len(nodeConditions) > 0 {
		glog.V(3).Infof("eviction manager: node conditions - observed: %v", nodeConditions)
	}

	// track when a node condition was last observed
	nodeConditionsLastObservedAt := nodeConditionsLastObservedAt(nodeConditions, m.nodeConditionsLastObservedAt, now)

	// node conditions report true if it has been observed within the transition period window
	nodeConditions = nodeConditionsObservedSince(nodeConditionsLastObservedAt, m.config.PressureTransitionPeriod, now)
	if len(nodeConditions) > 0 {
		glog.V(3).Infof("eviction manager: node conditions - transition period not met: %v", nodeConditions)
	}

	// determine the set of thresholds we need to drive eviction behavior (i.e. all grace periods are met)
	thresholds = thresholdsMetGracePeriod(thresholdsFirstObservedAt, now)
	debugLogThresholdsWithObservation("thresholds - grace periods satisified", thresholds, observations)

	// update internal state
	m.Lock()
	m.nodeConditions = nodeConditions
	m.thresholdsFirstObservedAt = thresholdsFirstObservedAt
	m.nodeConditionsLastObservedAt = nodeConditionsLastObservedAt
	m.thresholdsMet = thresholds
	m.lastObservations = observations
	m.Unlock()

	// evict assemblys if there is a resource uage violation from local volume temporary storage
	// If eviction happenes in localVolumeEviction function, skip the rest of eviction action
	if utilfeature.DefaultFeatureGate.Enabled(features.LocalStorageCapacityIsolation) {
		if evictedAssemblys := m.localStorageEviction(activeAssemblys); len(evictedAssemblys) > 0 {
			return evictedAssemblys
		}
	}

	// determine the set of resources under starvation
	starvedResources := getStarvedResources(thresholds)
	if len(starvedResources) == 0 {
		glog.V(3).Infof("eviction manager: no resources are starved")
		return nil
	}

	// rank the resources to reclaim by eviction priority
	sort.Sort(byEvictionPriority(starvedResources))
	resourceToReclaim := starvedResources[0]
	glog.Warningf("eviction manager: attempting to reclaim %v", resourceToReclaim)

	// determine if this is a soft or hard eviction associated with the resource
	softEviction := isSoftEvictionThresholds(thresholds, resourceToReclaim)

	// record an event about the resources we are now attempting to reclaim via eviction
	m.recorder.Eventf(m.nodeRef, nil, v1.EventTypeWarning, "EvictionThresholdMet", "Attempting to reclaim %s", resourceToReclaim)

	// check if there are node-level resources we can reclaim to reduce pressure before evicting end-user assemblys.
	if m.reclaimNodeLevelResources(resourceToReclaim, observations) {
		glog.Infof("eviction manager: able to reduce %v pressure without evicting assemblys.", resourceToReclaim)
		return nil
	}

	glog.Infof("eviction manager: must evict assembly(s) to reclaim %v", resourceToReclaim)

	// rank the assemblys for eviction
	rank, ok := m.resourceToRankFunc[resourceToReclaim]
	if !ok {
		glog.Errorf("eviction manager: no ranking function for resource %s", resourceToReclaim)
		return nil
	}

	// the only candidates viable for eviction are those assemblys that had anything running.
	if len(activeAssemblys) == 0 {
		glog.Errorf("eviction manager: eviction thresholds have been met, but no assemblys are active to evict")
		return nil
	}

	// rank the running assemblys for eviction for the specified resource
	rank(activeAssemblys, statsFunc)

	glog.Infof("eviction manager: assemblys ranked for eviction: %s", format.Assemblys(activeAssemblys))

	//record age of metrics for met thresholds that we are using for evictions.
	for _, t := range thresholds {
		timeObserved := observations[t.Signal].time
		if !timeObserved.IsZero() {
			metrics.EvictionStatsAge.WithLabelValues(string(t.Signal)).Observe(metrics.SinceInMicroseconds(timeObserved.Time))
		}
	}

	// we kill at most a single assembly during each eviction interval
	for i := range activeAssemblys {
		assembly := activeAssemblys[i]
		// If the assembly is marked as critical and static, and support for critical assembly annotations is enabled,
		// do not evict such assemblys. Static assemblys are not re-admitted after evictions.
		// https://github.com/rioos/rioos/issues/40573 has more details.
		if utilfeature.DefaultFeatureGate.Enabled(features.ExperimentalCriticalPodAnnotation) &&
			nodelettypes.IsCriticalAssembly(assembly) && rioassembly.IsStaticAssembly(assembly) {
			continue
		}
		status := v1.AssemblyStatus{
			// Phase:   v1.AssemblyFailed,
			Message: fmt.Sprintf(message, resourceToReclaim),
			Reason:  reason,
		}
		// record that we are evicting the assembly
		m.recorder.Eventf(assembly, nil, v1.EventTypeWarning, reason, fmt.Sprintf(message, resourceToReclaim))
		gracePeriodOverride := int64(0)
		if softEviction {
			gracePeriodOverride = m.config.MaxAssemblyGracePeriodSeconds
		}
		// this is a blocking call and should only return when the assembly and its containers are killed.
		err := m.killAssemblyFunc(assembly, status, &gracePeriodOverride)
		if err != nil {
			glog.Warningf("eviction manager: error while evicting assembly %s: %v", format.Assembly(assembly), err)
		}
		return []*v1.Assembly{assembly}
	}
	glog.Infof("eviction manager: unable to evict any assemblys from the node")
	return nil
}

func (m *managerImpl) waitForAssemblysCleanup(assemblyCleanedUpFunc AssemblyCleanedUpFunc, assemblys []*v1.Assembly) {
	timeout := m.clock.NewTimer(assemblyCleanupTimeout)
	tick := m.clock.Tick(assemblyCleanupPollFreq)
	for {
		select {
		case <-timeout.C():
			glog.Warningf("eviction manager: timed out waiting for assemblys %s to be cleaned up", format.Assemblys(assemblys))
			return
		case <-tick:
			for i, assembly := range assemblys {
				if !assemblyCleanedUpFunc(assembly) {
					break
				}
				if i == len(assemblys)-1 {
					glog.Infof("eviction manager: assemblys %s successfully cleaned up", format.Assemblys(assemblys))
					return
				}
			}
		}
	}
}

// reclaimNodeLevelResources attempts to reclaim node level resources.  returns true if thresholds were satisfied and no assembly eviction is required.
func (m *managerImpl) reclaimNodeLevelResources(resourceToReclaim v1.ResourceName, observations signalObservations) bool {
	nodeReclaimFuncs := m.resourceToNodeReclaimFuncs[resourceToReclaim]
	for _, nodeReclaimFunc := range nodeReclaimFuncs {
		// attempt to reclaim the pressured resource.
		reclaimed, err := nodeReclaimFunc()
		if err != nil {
			glog.Warningf("eviction manager: unexpected error when attempting to reduce %v pressure: %v", resourceToReclaim, err)
		}
		// update our local observations based on the amount reported to have been reclaimed.
		// note: this is optimistic, other things could have been still consuming the pressured resource in the interim.
		signal := resourceToSignal[resourceToReclaim]
		value, ok := observations[signal]
		if !ok {
			glog.Errorf("eviction manager: unable to find value associated with signal %v", signal)
			continue
		}
		value.available.Add(*reclaimed)

		// evaluate all current thresholds to see if with adjusted observations, we think we have met min reclaim goals
		if len(thresholdsMet(m.thresholdsMet, observations, true)) == 0 {
			return true
		}
	}
	return false
}

// localStorageEviction checks the EmptyDir volume usage for each assembly and determine whether it exceeds the specified limit and needs
// to be evicted. It also checks every container in the assembly, if the container overlay usage exceeds the limit, the assembly will be evicted too.
func (m *managerImpl) localStorageEviction(assemblys []*v1.Assembly) []*v1.Assembly {
	summary, err := m.summaryProvider.Get()
	if err != nil {
		glog.Errorf("Could not get summary provider")
		return nil
	}
	glog.V(4).Infof("%v", summary)
	statsFunc := cachedStatsFunc([]statsapi.AssemblyStats{})
	evicted := []*v1.Assembly{}
	for _, assembly := range assemblys {
		assemblyStats, ok := statsFunc(assembly)
		if !ok {
			continue
		}

		if m.emptyDirLimitEviction(assemblyStats, assembly) {
			evicted = append(evicted, assembly)
			continue
		}

		if m.containerOverlayLimitEviction(assemblyStats, assembly) {
			evicted = append(evicted, assembly)
		}
	}

	return evicted
}

func (m *managerImpl) emptyDirLimitEviction(assemblyStats statsapi.AssemblyStats, assembly *v1.Assembly) bool {
	assemblyVolumeUsed := make(map[string]*resource.Quantity)
	for _, volume := range assemblyStats.VolumeStats {
		assemblyVolumeUsed[volume.Name] = resource.NewQuantity(int64(*volume.UsedBytes), resource.BinarySI)
	}
	// for i := range assembly.Spec.Volumes {
	// 	source := &assembly.Spec.Volumes[i].VolumeSource
	// 	if source.EmptyDir != nil {
	// 		size := source.EmptyDir.SizeLimit
	// 		used := assemblyVolumeUsed[assembly.Spec.Volumes[i].Name]
	// 		if used != nil && size.Sign() == 1 && used.Cmp(size) > 0 {
	// 			// the emptyDir usage exceeds the size limit, evict the assembly
	// 			return m.evictAssembly(assembly, v1.ResourceName("EmptyDir"), fmt.Sprintf("emptyDir usage exceeds the limit %q", size.String()))
	// 		}
	// 	}
	// }
	return false
}

func (m *managerImpl) containerOverlayLimitEviction(assemblyStats statsapi.AssemblyStats, assembly *v1.Assembly) bool {
	thresholdsMap := make(map[string]*resource.Quantity)
	// for _, container := range assembly.Spec.Containers {
	// 	overlayLimit := container.Resources.Limits.StorageOverlay()
	// 	if overlayLimit != nil && overlayLimit.Value() != 0 {
	// 		thresholdsMap[container.Name] = overlayLimit
	// 	}
	// }

	for _, containerStat := range assemblyStats.Containers {
		rootfs := diskUsage(containerStat.Rootfs)
		if overlayThreshold, ok := thresholdsMap[containerStat.Name]; ok {
			if overlayThreshold.Cmp(*rootfs) < 0 {
				return m.evictAssembly(assembly, v1.ResourceName("containerOverlay"), fmt.Sprintf("container's overlay usage exceeds the limit %q", overlayThreshold.String()))

			}
		}
	}
	return false
}

func (m *managerImpl) evictAssembly(assembly *v1.Assembly, resourceName v1.ResourceName, evictMsg string) bool {
	if utilfeature.DefaultFeatureGate.Enabled(features.ExperimentalCriticalPodAnnotation) &&
		nodelettypes.IsCriticalAssembly(assembly) && rioassembly.IsStaticAssembly(assembly) {
		glog.Errorf("eviction manager: cannot evict a critical assembly %s", format.Assembly(assembly))
		return false
	}
	status := v1.AssemblyStatus{
		Phase:   v1.AssemblyFailed,
		Message: fmt.Sprintf(message, resourceName),
		Reason:  reason,
	}
	// record that we are evicting the assembly
	m.recorder.Eventf(assembly, nil, v1.EventTypeWarning, reason, evictMsg)
	gracePeriod := int64(0)
	err := m.killAssemblyFunc(assembly, status, &gracePeriod)
	if err != nil {
		glog.Errorf("eviction manager: assembly %s failed to evict %v", format.Assembly(assembly), err)
	} else {
		glog.Infof("eviction manager: assembly %s is evicted successfully", format.Assembly(assembly))
	}
	return true
}
