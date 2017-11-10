/*
Copyright 2016 The Rioos Authors.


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

/*
import (
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	rioapi "gitlab.com/rioos/beedi/pkg/api"
	statsapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/stats/v1alpha1"
	evictionapi "gitlab.com/rioos/beedi/pkg/nodelet/container/eviction/api"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	nodelettypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
)

// mockAssemblyKiller is used to testing which assembly is killed
type mockAssemblyKiller struct {
	assembly                 *v1.Assembly
	status              v1.AssemblyStatus
	gracePeriodOverride *int64
}

// killAssemblyNow records the assembly that was killed
func (m *mockAssemblyKiller) killAssemblyNow(assembly *v1.Assembly, status v1.AssemblyStatus, gracePeriodOverride *int64) error {
	m.assembly = assembly
	m.status = status
	m.gracePeriodOverride = gracePeriodOverride
	return nil
}

// mockDiskInfoProvider is used to simulate testing.
type mockDiskInfoProvider struct {
	dedicatedImageFs bool
}

// HasDedicatedImageFs returns the mocked value
func (m *mockDiskInfoProvider) HasDedicatedImageFs() (bool, error) {
	return m.dedicatedImageFs, nil
}

func newMockNodeProvider(allocatableCapacity v1.ResourceList) *mockNodeProvider {
	return &mockNodeProvider{
		node: v1.Node{
			Status: v1.NodeStatus{
				Allocatable: allocatableCapacity,
			},
		},
	}
}

type mockNodeProvider struct {
	node v1.Node
}

func (m *mockNodeProvider) GetNode() (*v1.Node, error) {
	return &m.node, nil
}

// mockDiskGC is used to simulate invoking image and container garbage collection.
type mockDiskGC struct {
	err                error
	imageBytesFreed    int64
	imageGCInvoked     bool
	containerGCInvoked bool
}

// DeleteUnusedImages returns the mocked values.
func (m *mockDiskGC) DeleteUnusedImages() (int64, error) {
	m.imageGCInvoked = true
	return m.imageBytesFreed, m.err
}

// DeleteAllUnusedContainers returns the mocked value
func (m *mockDiskGC) DeleteAllUnusedContainers() error {
	m.containerGCInvoked = true
	return m.err
}

func makeAssemblyWithMemoryStats(name string, requests v1.ResourceList, limits v1.ResourceList, memoryWorkingSet string) (*v1.Assembly, statsapi.AssemblyStats) {
	assembly := newAssembly(name, []v1.Container{
		newContainer(name, requests, limits),
	}, nil)
	assemblyStats := newAssemblyMemoryStats(assembly, resource.MustParse(memoryWorkingSet))
	return assembly, assemblyStats
}

func makeAssemblyWithDiskStats(name string, requests v1.ResourceList, limits v1.ResourceList, rootFsUsed, logsUsed, perLocalVolumeUsed string) (*v1.Assembly, statsapi.AssemblyStats) {
	assembly := newAssembly(name, []v1.Container{
		newContainer(name, requests, limits),
	}, nil)
	assemblyStats := newAssemblyDiskStats(assembly, parseQuantity(rootFsUsed), parseQuantity(logsUsed), parseQuantity(perLocalVolumeUsed))
	return assembly, assemblyStats
}

func makeMemoryStats(nodeAvailableBytes string, assemblyStats map[*v1.Assembly]statsapi.AssemblyStats) *statsapi.Summary {
	val := resource.MustParse(nodeAvailableBytes)
	availableBytes := uint64(val.Value())
	WorkingSetBytes := uint64(val.Value())
	result := &statsapi.Summary{
		Node: statsapi.NodeStats{
			Memory: &statsapi.MemoryStats{
				AvailableBytes:  &availableBytes,
				WorkingSetBytes: &WorkingSetBytes,
			},
		},
		Assemblys: []statsapi.AssemblyStats{},
	}
	for _, assemblyStat := range assemblyStats {
		result.Assemblys = append(result.Assemblys, assemblyStat)
	}
	return result
}

func makeDiskStats(rootFsAvailableBytes, imageFsAvailableBytes string, assemblyStats map[*v1.Assembly]statsapi.AssemblyStats) *statsapi.Summary {
	rootFsVal := resource.MustParse(rootFsAvailableBytes)
	rootFsBytes := uint64(rootFsVal.Value())
	rootFsCapacityBytes := uint64(rootFsVal.Value() * 2)
	imageFsVal := resource.MustParse(imageFsAvailableBytes)
	imageFsBytes := uint64(imageFsVal.Value())
	imageFsCapacityBytes := uint64(imageFsVal.Value() * 2)
	result := &statsapi.Summary{
		Node: statsapi.NodeStats{
			Fs: &statsapi.FsStats{
				AvailableBytes: &rootFsBytes,
				CapacityBytes:  &rootFsCapacityBytes,
			},
			Runtime: &statsapi.RuntimeStats{
				ImageFs: &statsapi.FsStats{
					AvailableBytes: &imageFsBytes,
					CapacityBytes:  &imageFsCapacityBytes,
				},
			},
		},
		Assemblys: []statsapi.AssemblyStats{},
	}
	for _, assemblyStat := range assemblyStats {
		result.Assemblys = append(result.Assemblys, assemblyStat)
	}
	return result
}

type assemblyToMake struct {
	name                     string
	requests                 v1.ResourceList
	limits                   v1.ResourceList
	memoryWorkingSet         string
	rootFsUsed               string
	logsFsUsed               string
	logsFsInodesUsed         string
	rootFsInodesUsed         string
	perLocalVolumeUsed       string
	perLocalVolumeInodesUsed string
}

// TestMemoryPressure
func TestMemoryPressure(t *testing.T) {
	assemblyMaker := makeAssemblyWithMemoryStats
	summaryStatsMaker := makeMemoryStats
	assemblysToMake := []assemblyToMake{
		{name: "guaranteed-low", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "200Mi"},
		{name: "guaranteed-high", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "800Mi"},
		{name: "burstable-low", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), memoryWorkingSet: "300Mi"},
		{name: "burstable-high", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), memoryWorkingSet: "800Mi"},
		{name: "best-effort-low", requests: newResourceList("", ""), limits: newResourceList("", ""), memoryWorkingSet: "300Mi"},
		{name: "best-effort-high", requests: newResourceList("", ""), limits: newResourceList("", ""), memoryWorkingSet: "500Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.memoryWorkingSet)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}
	assemblyToEvict := assemblys[5]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	imageGC := &mockDiskGC{imageBytesFreed: int64(0), err: nil}
	nodeRef := &clientv1.ObjectReference{Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: ""}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalMemoryAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Gi"),
				},
			},
			{
				Signal:   evictionapi.SignalMemoryAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("2Gi"),
				},
				GracePeriod: time.Minute * 2,
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker("2Gi", assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         imageGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// create a best effort assembly to test admission
	bestEffortAssemblyToAdmit, _ := assemblyMaker("best-admit", newResourceList("", ""), newResourceList("", ""), "0Gi")
	burstableAssemblyToAdmit, _ := assemblyMaker("burst-admit", newResourceList("100m", "100Mi"), newResourceList("200m", "200Mi"), "0Gi")

	// synchronize
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// try to admit our assemblys (they should succeed)
	expected := []bool{true, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}

	// induce soft threshold
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure since soft threshold was met")
	}

	// verify no assembly was yet killed because there has not yet been enough time passed.
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager should not have killed a assembly yet, but killed: %v", assemblyKiller.assembly.Name)
	}

	// step forward in time pass the grace period
	fakeClock.Step(3 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure since soft threshold was met")
	}

	// verify the right assembly was killed with the right grace period.
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	if assemblyKiller.gracePeriodOverride == nil {
		t.Errorf("Manager chose to kill assembly but should have had a grace period override.")
	}
	observedGracePeriod := *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != manager.config.MaxAssemblyGracePeriodSeconds {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", manager.config.MaxAssemblyGracePeriodSeconds, observedGracePeriod)
	}
	// reset state
	assemblyKiller.assembly = nil
	assemblyKiller.gracePeriodOverride = nil

	// remove memory pressure
	fakeClock.Step(20 * time.Minute)
	summaryProvider.result = summaryStatsMaker("3Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// induce memory pressure!
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod = *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}

	// the best-effort assembly should not admit, burstable should
	expected = []bool{false, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}

	// reduce memory pressure
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("2Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure (because transition period not yet met)
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// the best-effort assembly should not admit, burstable should
	expected = []bool{false, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}

	// move the clock past transition period to ensure that we stop reporting pressure
	fakeClock.Step(5 * time.Minute)
	summaryProvider.result = summaryStatsMaker("2Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure (because transition period met)
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// all assemblys should admit now
	expected = []bool{true, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}
}

// parseQuantity parses the specified value (if provided) otherwise returns 0 value
func parseQuantity(value string) resource.Quantity {
	if len(value) == 0 {
		return resource.MustParse("0")
	}
	return resource.MustParse(value)
}

func TestDiskPressureNodeFs(t *testing.T) {
	assemblyMaker := makeAssemblyWithDiskStats
	summaryStatsMaker := makeDiskStats
	assemblysToMake := []assemblyToMake{
		{name: "guaranteed-low", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), rootFsUsed: "200Mi"},
		{name: "guaranteed-high", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), rootFsUsed: "800Mi"},
		{name: "burstable-low", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), logsFsUsed: "300Mi"},
		{name: "burstable-high", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), rootFsUsed: "800Mi"},
		{name: "best-effort-low", requests: newResourceList("", ""), limits: newResourceList("", ""), perLocalVolumeUsed: "300Mi"},
		{name: "best-effort-high", requests: newResourceList("", ""), limits: newResourceList("", ""), rootFsUsed: "500Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.rootFsUsed, assemblyToMake.logsFsUsed, assemblyToMake.perLocalVolumeUsed)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}
	assemblyToEvict := assemblys[5]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	diskGC := &mockDiskGC{imageBytesFreed: int64(0), err: nil}
	nodeRef := &clientv1.ObjectReference{Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: ""}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalNodeFsAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Gi"),
				},
			},
			{
				Signal:   evictionapi.SignalNodeFsAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("2Gi"),
				},
				GracePeriod: time.Minute * 2,
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker("16Gi", "200Gi", assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         diskGC,
		containerGC:     diskGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// create a best effort assembly to test admission
	assemblyToAdmit, _ := assemblyMaker("assembly-to-admit", newResourceList("", ""), newResourceList("", ""), "0Gi", "0Gi", "0Gi")

	// synchronize
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report disk pressure")
	}

	// try to admit our assembly (should succeed)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); !result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, true, result.Admit)
	}

	// induce soft threshold
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1.5Gi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure since soft threshold was met")
	}

	// verify no assembly was yet killed because there has not yet been enough time passed.
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager should not have killed a assembly yet, but killed: %v", assemblyKiller.assembly.Name)
	}

	// step forward in time pass the grace period
	fakeClock.Step(3 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1.5Gi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure since soft threshold was met")
	}

	// verify the right assembly was killed with the right grace period.
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	if assemblyKiller.gracePeriodOverride == nil {
		t.Errorf("Manager chose to kill assembly but should have had a grace period override.")
	}
	observedGracePeriod := *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != manager.config.MaxAssemblyGracePeriodSeconds {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", manager.config.MaxAssemblyGracePeriodSeconds, observedGracePeriod)
	}
	// reset state
	assemblyKiller.assembly = nil
	assemblyKiller.gracePeriodOverride = nil

	// remove disk pressure
	fakeClock.Step(20 * time.Minute)
	summaryProvider.result = summaryStatsMaker("16Gi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report disk pressure")
	}

	// induce disk pressure!
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("500Mi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod = *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}

	// try to admit our assembly (should fail)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, false, result.Admit)
	}

	// reduce disk pressure
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("16Gi", "200Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure (because transition period not yet met)
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// try to admit our assembly (should fail)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, false, result.Admit)
	}

	// move the clock past transition period to ensure that we stop reporting pressure
	fakeClock.Step(5 * time.Minute)
	summaryProvider.result = summaryStatsMaker("16Gi", "200Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure (because transition period met)
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report disk pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// try to admit our assembly (should succeed)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); !result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, true, result.Admit)
	}
}

// TestMinReclaim verifies that min-reclaim works as desired.
func TestMinReclaim(t *testing.T) {
	assemblyMaker := makeAssemblyWithMemoryStats
	summaryStatsMaker := makeMemoryStats
	assemblysToMake := []assemblyToMake{
		{name: "guaranteed-low", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "200Mi"},
		{name: "guaranteed-high", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "800Mi"},
		{name: "burstable-low", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), memoryWorkingSet: "300Mi"},
		{name: "burstable-high", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), memoryWorkingSet: "800Mi"},
		{name: "best-effort-low", requests: newResourceList("", ""), limits: newResourceList("", ""), memoryWorkingSet: "300Mi"},
		{name: "best-effort-high", requests: newResourceList("", ""), limits: newResourceList("", ""), memoryWorkingSet: "500Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.memoryWorkingSet)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}
	assemblyToEvict := assemblys[5]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	diskGC := &mockDiskGC{imageBytesFreed: int64(0), err: nil}
	nodeRef := &clientv1.ObjectReference{Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: ""}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalMemoryAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Gi"),
				},
				MinReclaim: &evictionapi.ThresholdValue{
					Quantity: quantityMustParse("500Mi"),
				},
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker("2Gi", assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         diskGC,
		containerGC:     diskGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// synchronize
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// induce memory pressure!
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod := *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}

	// reduce memory pressure, but not below the min-reclaim amount
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1.2Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure (because transition period not yet met)
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod = *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}

	// reduce memory pressure and ensure the min-reclaim amount
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("2Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure (because transition period not yet met)
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// move the clock past transition period to ensure that we stop reporting pressure
	fakeClock.Step(5 * time.Minute)
	summaryProvider.result = summaryStatsMaker("2Gi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure (because transition period met)
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}
}

func TestNodeReclaimFuncs(t *testing.T) {
	assemblyMaker := makeAssemblyWithDiskStats
	summaryStatsMaker := makeDiskStats
	assemblysToMake := []assemblyToMake{
		{name: "guaranteed-low", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), rootFsUsed: "200Mi"},
		{name: "guaranteed-high", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), rootFsUsed: "800Mi"},
		{name: "burstable-low", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), rootFsUsed: "300Mi"},
		{name: "burstable-high", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), rootFsUsed: "800Mi"},
		{name: "best-effort-low", requests: newResourceList("", ""), limits: newResourceList("", ""), rootFsUsed: "300Mi"},
		{name: "best-effort-high", requests: newResourceList("", ""), limits: newResourceList("", ""), rootFsUsed: "500Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.rootFsUsed, assemblyToMake.logsFsUsed, assemblyToMake.perLocalVolumeUsed)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}
	assemblyToEvict := assemblys[5]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	imageGcFree := resource.MustParse("700Mi")
	diskGC := &mockDiskGC{imageBytesFreed: imageGcFree.Value(), err: nil}
	nodeRef := &clientv1.ObjectReference{Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: ""}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalNodeFsAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Gi"),
				},
				MinReclaim: &evictionapi.ThresholdValue{
					Quantity: quantityMustParse("500Mi"),
				},
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker("16Gi", "200Gi", assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         diskGC,
		containerGC:     diskGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// synchronize
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report disk pressure")
	}

	// induce hard threshold
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker(".9Gi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure since soft threshold was met")
	}

	// verify image gc was invoked
	if !diskGC.imageGCInvoked || !diskGC.containerGCInvoked {
		t.Errorf("Manager should have invoked image gc")
	}

	// verify no assembly was killed because image gc was sufficient
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager should not have killed a assembly, but killed: %v", assemblyKiller.assembly.Name)
	}

	// reset state
	diskGC.imageGCInvoked = false
	diskGC.containerGCInvoked = false

	// remove disk pressure
	fakeClock.Step(20 * time.Minute)
	summaryProvider.result = summaryStatsMaker("16Gi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report disk pressure")
	}

	// induce disk pressure!
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("400Mi", "200Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure")
	}

	// ensure disk gc was invoked
	if !diskGC.imageGCInvoked || !diskGC.containerGCInvoked {
		t.Errorf("Manager should have invoked image gc")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod := *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}

	// reduce disk pressure
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("16Gi", "200Gi", assemblyStats)
	diskGC.imageGCInvoked = false     // reset state
	diskGC.containerGCInvoked = false // reset state
	assemblyKiller.assembly = nil               // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure (because transition period not yet met)
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report disk pressure")
	}

	// no image gc should have occurred
	if diskGC.imageGCInvoked || diskGC.containerGCInvoked {
		t.Errorf("Manager chose to perform image gc when it was not neeed")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// move the clock past transition period to ensure that we stop reporting pressure
	fakeClock.Step(5 * time.Minute)
	summaryProvider.result = summaryStatsMaker("16Gi", "200Gi", assemblyStats)
	diskGC.imageGCInvoked = false     // reset state
	diskGC.containerGCInvoked = false // reset state
	assemblyKiller.assembly = nil               // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure (because transition period met)
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report disk pressure")
	}

	// no image gc should have occurred
	if diskGC.imageGCInvoked || diskGC.containerGCInvoked {
		t.Errorf("Manager chose to perform image gc when it was not neeed")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}
}

func TestInodePressureNodeFsInodes(t *testing.T) {
	assemblyMaker := func(name string, requests v1.ResourceList, limits v1.ResourceList, rootInodes, logInodes, volumeInodes string) (*v1.Assembly, statsapi.AssemblyStats) {
		assembly := newAssembly(name, []v1.Container{
			newContainer(name, requests, limits),
		}, nil)
		assemblyStats := newAssemblyInodeStats(assembly, parseQuantity(rootInodes), parseQuantity(logInodes), parseQuantity(volumeInodes))
		return assembly, assemblyStats
	}
	summaryStatsMaker := func(rootFsInodesFree, rootFsInodes string, assemblyStats map[*v1.Assembly]statsapi.AssemblyStats) *statsapi.Summary {
		rootFsInodesFreeVal := resource.MustParse(rootFsInodesFree)
		internalRootFsInodesFree := uint64(rootFsInodesFreeVal.Value())
		rootFsInodesVal := resource.MustParse(rootFsInodes)
		internalRootFsInodes := uint64(rootFsInodesVal.Value())
		result := &statsapi.Summary{
			Node: statsapi.NodeStats{
				Fs: &statsapi.FsStats{
					InodesFree: &internalRootFsInodesFree,
					Inodes:     &internalRootFsInodes,
				},
			},
			Assemblys: []statsapi.AssemblyStats{},
		}
		for _, assemblyStat := range assemblyStats {
			result.Assemblys = append(result.Assemblys, assemblyStat)
		}
		return result
	}
	assemblysToMake := []assemblyToMake{
		{name: "guaranteed-low", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), rootFsInodesUsed: "200Mi"},
		{name: "guaranteed-high", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), rootFsInodesUsed: "800Mi"},
		{name: "burstable-low", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), rootFsInodesUsed: "300Mi"},
		{name: "burstable-high", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), rootFsInodesUsed: "800Mi"},
		{name: "best-effort-low", requests: newResourceList("", ""), limits: newResourceList("", ""), rootFsInodesUsed: "300Mi"},
		{name: "best-effort-high", requests: newResourceList("", ""), limits: newResourceList("", ""), rootFsInodesUsed: "800Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.rootFsInodesUsed, assemblyToMake.logsFsInodesUsed, assemblyToMake.perLocalVolumeInodesUsed)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}
	assemblyToEvict := assemblys[5]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	diskGC := &mockDiskGC{imageBytesFreed: int64(0), err: nil}
	nodeRef := &clientv1.ObjectReference{Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: ""}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalNodeFsInodesFree,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Mi"),
				},
			},
			{
				Signal:   evictionapi.SignalNodeFsInodesFree,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("2Mi"),
				},
				GracePeriod: time.Minute * 2,
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker("3Mi", "4Mi", assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         diskGC,
		containerGC:     diskGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// create a best effort assembly to test admission
	assemblyToAdmit, _ := assemblyMaker("assembly-to-admit", newResourceList("", ""), newResourceList("", ""), "0", "0", "0")

	// synchronize
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report inode pressure")
	}

	// try to admit our assembly (should succeed)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); !result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, true, result.Admit)
	}

	// induce soft threshold
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1.5Mi", "4Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report inode pressure since soft threshold was met")
	}

	// verify no assembly was yet killed because there has not yet been enough time passed.
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager should not have killed a assembly yet, but killed: %v", assemblyKiller.assembly.Name)
	}

	// step forward in time pass the grace period
	fakeClock.Step(3 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1.5Mi", "4Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report inode pressure since soft threshold was met")
	}

	// verify the right assembly was killed with the right grace period.
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	if assemblyKiller.gracePeriodOverride == nil {
		t.Errorf("Manager chose to kill assembly but should have had a grace period override.")
	}
	observedGracePeriod := *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != manager.config.MaxAssemblyGracePeriodSeconds {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", manager.config.MaxAssemblyGracePeriodSeconds, observedGracePeriod)
	}
	// reset state
	assemblyKiller.assembly = nil
	assemblyKiller.gracePeriodOverride = nil

	// remove inode pressure
	fakeClock.Step(20 * time.Minute)
	summaryProvider.result = summaryStatsMaker("3Mi", "4Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report inode pressure")
	}

	// induce inode pressure!
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("0.5Mi", "4Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report inode pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod = *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}

	// try to admit our assembly (should fail)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, false, result.Admit)
	}

	// reduce inode pressure
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("3Mi", "4Mi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have disk pressure (because transition period not yet met)
	if !manager.IsUnderDiskPressure() {
		t.Errorf("Manager should report inode pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// try to admit our assembly (should fail)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, false, result.Admit)
	}

	// move the clock past transition period to ensure that we stop reporting pressure
	fakeClock.Step(5 * time.Minute)
	summaryProvider.result = summaryStatsMaker("3Mi", "4Mi", assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have disk pressure (because transition period met)
	if manager.IsUnderDiskPressure() {
		t.Errorf("Manager should not report inode pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// try to admit our assembly (should succeed)
	if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assemblyToAdmit}); !result.Admit {
		t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assemblyToAdmit, true, result.Admit)
	}
}

// TestCriticalAssemblysAreNotEvicted
func TestCriticalAssemblysAreNotEvicted(t *testing.T) {
	assemblyMaker := makeAssemblyWithMemoryStats
	summaryStatsMaker := makeMemoryStats
	assemblysToMake := []assemblyToMake{
		{name: "critical", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "800Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.memoryWorkingSet)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}

	// Mark the assembly as critical
	assemblys[0].Annotations = map[string]string{
		nodelettypes.CriticalAssemblyAnnotationKey:  "",
		nodelettypes.ConfigSourceAnnotationKey: nodelettypes.FileSource,
	}
	assemblys[0].Namespace = rioapi.NamespaceSystem

	assemblyToEvict := assemblys[0]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	diskGC := &mockDiskGC{imageBytesFreed: int64(0), err: nil}
	nodeRef := &clientv1.ObjectReference{
		Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: "",
	}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalMemoryAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Gi"),
				},
			},
			{
				Signal:   evictionapi.SignalMemoryAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("2Gi"),
				},
				GracePeriod: time.Minute * 2,
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker("2Gi", assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         diskGC,
		containerGC:     diskGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// Enable critical assembly annotation feature gate
	utilfeature.DefaultFeatureGate.Set("ExperimentalCriticalAssemblyAnnotation=True")
	// induce soft threshold
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure since soft threshold was met")
	}

	// verify no assembly was yet killed because there has not yet been enough time passed.
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager should not have killed a assembly yet, but killed: %v", assemblyKiller.assembly.Name)
	}

	// step forward in time pass the grace period
	fakeClock.Step(3 * time.Minute)
	summaryProvider.result = summaryStatsMaker("1500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure since soft threshold was met")
	}

	// verify the right assembly was killed with the right grace period.
	if assemblyKiller.assembly == assemblyToEvict {
		t.Errorf("Manager chose to kill critical assembly: %v, but should have ignored it", assemblyKiller.assembly.Name)
	}
	// reset state
	assemblyKiller.assembly = nil
	assemblyKiller.gracePeriodOverride = nil

	// remove memory pressure
	fakeClock.Step(20 * time.Minute)
	summaryProvider.result = summaryStatsMaker("3Gi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// Disable critical assembly annotation feature gate
	utilfeature.DefaultFeatureGate.Set("ExperimentalCriticalAssemblyAnnotation=False")

	// induce memory pressure!
	fakeClock.Step(1 * time.Minute)
	summaryProvider.result = summaryStatsMaker("500Mi", assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
}

// TestAllocatableMemoryPressure
func TestAllocatableMemoryPressure(t *testing.T) {
	assemblyMaker := makeAssemblyWithMemoryStats
	summaryStatsMaker := makeMemoryStats
	constantCapacity := "4Gi"
	assemblysToMake := []assemblyToMake{
		{name: "guaranteed-low", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "200Mi"},
		{name: "guaranteed-high", requests: newResourceList("100m", "1Gi"), limits: newResourceList("100m", "1Gi"), memoryWorkingSet: "400Mi"},
		{name: "burstable-low", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), memoryWorkingSet: "300Mi"},
		{name: "burstable-high", requests: newResourceList("100m", "100Mi"), limits: newResourceList("200m", "1Gi"), memoryWorkingSet: "500Mi"},
		{name: "best-effort-low", requests: newResourceList("", ""), limits: newResourceList("", ""), memoryWorkingSet: "100Mi"},
		{name: "best-effort-high", requests: newResourceList("", ""), limits: newResourceList("", ""), memoryWorkingSet: "200Mi"},
	}
	assemblys := []*v1.Assembly{}
	assemblyStats := map[*v1.Assembly]statsapi.AssemblyStats{}
	for _, assemblyToMake := range assemblysToMake {
		assembly, assemblyStat := assemblyMaker(assemblyToMake.name, assemblyToMake.requests, assemblyToMake.limits, assemblyToMake.memoryWorkingSet)
		assemblys = append(assemblys, assembly)
		assemblyStats[assembly] = assemblyStat
	}
	assemblyToEvict := assemblys[5]
	activeAssemblysFunc := func() []*v1.Assembly {
		return assemblys
	}

	fakeClock := clock.NewFakeClock(time.Now())
	assemblyKiller := &mockAssemblyKiller{}
	diskInfoProvider := &mockDiskInfoProvider{dedicatedImageFs: false}
	nodeProvider := newMockNodeProvider(v1.ResourceList{v1.ResourceMemory: *quantityMustParse("2Gi")})
	diskGC := &mockDiskGC{imageBytesFreed: int64(0), err: nil}
	nodeRef := &clientv1.ObjectReference{Kind: "Node", Name: "test", UID: types.UID("test"), Namespace: ""}

	config := Config{
		MaxAssemblyGracePeriodSeconds: 5,
		PressureTransitionPeriod: time.Minute * 5,
		Thresholds: []evictionapi.Threshold{
			{
				Signal:   evictionapi.SignalAllocatableMemoryAvailable,
				Operator: evictionapi.OpLessThan,
				Value: evictionapi.ThresholdValue{
					Quantity: quantityMustParse("1Ki"),
				},
			},
		},
	}
	summaryProvider := &fakeSummaryProvider{result: summaryStatsMaker(constantCapacity, assemblyStats)}
	manager := &managerImpl{
		clock:           fakeClock,
		killAssemblyFunc:     assemblyKiller.killAssemblyNow,
		imageGC:         diskGC,
		containerGC:     diskGC,
		config:          config,
		recorder:        &record.FakeRecorder{},
		summaryProvider: summaryProvider,
		nodeRef:         nodeRef,
		nodeConditionsLastObservedAt: nodeConditionsObservedAt{},
		thresholdsFirstObservedAt:    thresholdsObservedAt{},
	}

	// create a best effort assembly to test admission
	bestEffortAssemblyToAdmit, _ := assemblyMaker("best-admit", newResourceList("", ""), newResourceList("", ""), "0Gi")
	burstableAssemblyToAdmit, _ := assemblyMaker("burst-admit", newResourceList("100m", "100Mi"), newResourceList("200m", "200Mi"), "0Gi")

	// synchronize
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// try to admit our assemblys (they should succeed)
	expected := []bool{true, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}

	// induce memory pressure!
	fakeClock.Step(1 * time.Minute)
	assembly, assemblyStat := assemblyMaker("guaranteed-high-2", newResourceList("100m", "1Gi"), newResourceList("100m", "1Gi"), "1Gi")
	assemblyStats[assembly] = assemblyStat
	summaryProvider.result = summaryStatsMaker(constantCapacity, assemblyStats)
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// check the right assembly was killed
	if assemblyKiller.assembly != assemblyToEvict {
		t.Errorf("Manager chose to kill assembly: %v, but should have chosen %v", assemblyKiller.assembly.Name, assemblyToEvict.Name)
	}
	observedGracePeriod := *assemblyKiller.gracePeriodOverride
	if observedGracePeriod != int64(0) {
		t.Errorf("Manager chose to kill assembly with incorrect grace period.  Expected: %d, actual: %d", 0, observedGracePeriod)
	}
	// reset state
	assemblyKiller.assembly = nil
	assemblyKiller.gracePeriodOverride = nil

	// the best-effort assembly should not admit, burstable should
	expected = []bool{false, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}

	// reduce memory pressure
	fakeClock.Step(1 * time.Minute)
	for assembly := range assemblyStats {
		if assembly.Name == "guaranteed-high-2" {
			delete(assemblyStats, assembly)
		}
	}
	summaryProvider.result = summaryStatsMaker(constantCapacity, assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should have memory pressure (because transition period not yet met)
	if !manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should report memory pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// the best-effort assembly should not admit, burstable should
	expected = []bool{false, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}

	// move the clock past transition period to ensure that we stop reporting pressure
	fakeClock.Step(5 * time.Minute)
	summaryProvider.result = summaryStatsMaker(constantCapacity, assemblyStats)
	assemblyKiller.assembly = nil // reset state
	manager.synchronize(diskInfoProvider, activeAssemblysFunc, nodeProvider)

	// we should not have memory pressure (because transition period met)
	if manager.IsUnderMemoryPressure() {
		t.Errorf("Manager should not report memory pressure")
	}

	// no assembly should have been killed
	if assemblyKiller.assembly != nil {
		t.Errorf("Manager chose to kill assembly: %v when no assembly should have been killed", assemblyKiller.assembly.Name)
	}

	// all assemblys should admit now
	expected = []bool{true, true}
	for i, assembly := range []*v1.Assembly{bestEffortAssemblyToAdmit, burstableAssemblyToAdmit} {
		if result := manager.Admit(&lifecycle.AssemblyAdmitAttributes{Assembly: assembly}); expected[i] != result.Admit {
			t.Errorf("Admit assembly: %v, expected: %v, actual: %v", assembly, expected[i], result.Admit)
		}
	}
}
*/
