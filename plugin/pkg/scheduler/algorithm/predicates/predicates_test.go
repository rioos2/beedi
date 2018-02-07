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

package predicates

//
// import (
// 	"fmt"
// 	"reflect"
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
// 	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
// 	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
// 	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
// 	nodeletapis "gitlab.com/rioos/beedi/pkg/nodelet/apis"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// 	schedulertesting "gitlab.com/rioos/beedi/plugin/pkg/scheduler/testing"
// 	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
// )
//
// type FakeNodeInfo v1.Node
//
// func (n FakeNodeInfo) GetNodeInfo(nodeName string) (*v1.Node, error) {
// 	node := v1.Node(n)
// 	return &node, nil
// }
//
// type FakeNodeListInfo []v1.Node
//
// func (nodes FakeNodeListInfo) GetNodeInfo(nodeName string) (*v1.Node, error) {
// 	for _, node := range nodes {
// 		if node.Name == nodeName {
// 			return &node, nil
// 		}
// 	}
// 	return nil, fmt.Errorf("Unable to find node: %s", nodeName)
// }
//
// type FakePersistentVolumeClaimInfo []v1.PersistentVolumeClaim
//
// func (pvcs FakePersistentVolumeClaimInfo) GetPersistentVolumeClaimInfo(namespace string, pvcID string) (*v1.PersistentVolumeClaim, error) {
// 	for _, pvc := range pvcs {
// 		if pvc.Name == pvcID && pvc.Namespace == namespace {
// 			return &pvc, nil
// 		}
// 	}
// 	return nil, fmt.Errorf("Unable to find persistent volume claim: %s/%s", namespace, pvcID)
// }
//
// type FakePersistentVolumeInfo []v1.PersistentVolume
//
// func (pvs FakePersistentVolumeInfo) GetPersistentVolumeInfo(pvID string) (*v1.PersistentVolume, error) {
// 	for _, pv := range pvs {
// 		if pv.Name == pvID {
// 			return &pv, nil
// 		}
// 	}
// 	return nil, fmt.Errorf("Unable to find persistent volume: %s", pvID)
// }
//
// var (
// 	opaqueResourceA = v1helper.OpaqueIntResourceName("AAA")
// 	opaqueResourceB = v1helper.OpaqueIntResourceName("BBB")
// )
//
// func makeResources(milliCPU, memory, nvidiaGPUs, assemblys, opaqueA, storage int64) v1.NodeResources {
// 	return v1.NodeResources{
// 		Capacity: v1.ResourceList{
// 			v1.ResourceCPU:       *resource.NewMilliQuantity(milliCPU, resource.DecimalSI),
// 			v1.ResourceMemory:    *resource.NewQuantity(memory, resource.BinarySI),
// 			v1.ResourceAssemblys:      *resource.NewQuantity(assemblys, resource.DecimalSI),
// 			v1.ResourceNvidiaGPU: *resource.NewQuantity(nvidiaGPUs, resource.DecimalSI),
// 			opaqueResourceA:      *resource.NewQuantity(opaqueA, resource.DecimalSI),
// 			v1.ResourceStorage:   *resource.NewQuantity(storage, resource.BinarySI),
// 		},
// 	}
// }
//
// func makeAllocatableResources(milliCPU, memory, nvidiaGPUs, assemblys, opaqueA, storage int64) v1.ResourceList {
// 	return v1.ResourceList{
// 		v1.ResourceCPU:       *resource.NewMilliQuantity(milliCPU, resource.DecimalSI),
// 		v1.ResourceMemory:    *resource.NewQuantity(memory, resource.BinarySI),
// 		v1.ResourceAssemblys:      *resource.NewQuantity(assemblys, resource.DecimalSI),
// 		v1.ResourceNvidiaGPU: *resource.NewQuantity(nvidiaGPUs, resource.DecimalSI),
// 		opaqueResourceA:      *resource.NewQuantity(opaqueA, resource.DecimalSI),
// 		v1.ResourceStorage:   *resource.NewQuantity(storage, resource.BinarySI),
// 	}
// }
//
// func newResourceAssembly(usage ...schedulercache.Resource) *v1.Assembly {
// 	containers := []v1.Container{}
// 	for _, req := range usage {
// 		containers = append(containers, v1.Container{
// 			Resources: v1.ResourceRequirements{Requests: req.ResourceList()},
// 		})
// 	}
// 	return &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 		//	Containers: containers,
// 		},
// 	}
// }
//
// func addStorageLimit(assembly *v1.Assembly, sizeLimit int64, medium v1.StorageMedium) *v1.Assembly {
// 	return &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Containers: assembly.Spec.Containers,
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		Name: "emptyDirVolumeName",
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			EmptyDir: &v1.EmptyDirVolumeSource{
// 			// 				SizeLimit: *resource.NewQuantity(sizeLimit, resource.BinarySI),
// 			// 				Medium:    medium,
// 			// 			},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// }
//
// func newResourceInitAssembly(assembly *v1.Assembly, usage ...schedulercache.Resource) *v1.Assembly {
// 	// assembly.Spec.InitContainers = newResourceAssembly(usage...).Spec.Containers
// 	return assembly
// }
//
// func PredicateMetadata(p *v1.Assembly, nodeInfo map[string]*schedulercache.NodeInfo) interface{} {
// 	pm := PredicateMetadataFactory{schedulertesting.FakeAssemblyLister{p}}
// 	return pm.GetMetadata(p, nodeInfo)
// }
//
// func TestAssemblyFitsResources(t *testing.T) {
// 	enoughAssemblysTests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		fits     bool
// 		test     string
// 		reasons  []algorithm.PredicateFailureReason
// 	}{
// 		{
// 			assembly: &v1.Assembly{},
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 10, Memory: 20})),
// 			fits: true,
// 			test: "no resources requested always fits",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 10, Memory: 20})),
// 			fits: false,
// 			test: "too many resources fails",
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceCPU, 1, 10, 10),
// 				NewInsufficientResourceError(v1.ResourceMemory, 1, 20, 20),
// 			},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}), schedulercache.Resource{MilliCPU: 3, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 8, Memory: 19})),
// 			fits:    false,
// 			test:    "too many resources fails due to init container cpu",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceCPU, 3, 8, 10)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}), schedulercache.Resource{MilliCPU: 3, Memory: 1}, schedulercache.Resource{MilliCPU: 2, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 8, Memory: 19})),
// 			fits:    false,
// 			test:    "too many resources fails due to highest init container cpu",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceCPU, 3, 8, 10)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}), schedulercache.Resource{MilliCPU: 1, Memory: 3}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 19})),
// 			fits:    false,
// 			test:    "too many resources fails due to init container memory",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceMemory, 3, 19, 20)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}), schedulercache.Resource{MilliCPU: 1, Memory: 3}, schedulercache.Resource{MilliCPU: 1, Memory: 2}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 19})),
// 			fits:    false,
// 			test:    "too many resources fails due to highest init container memory",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceMemory, 3, 19, 20)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}), schedulercache.Resource{MilliCPU: 1, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 19})),
// 			fits: true,
// 			test: "init container fits because it's the max, not sum, of containers and init containers",
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}), schedulercache.Resource{MilliCPU: 1, Memory: 1}, schedulercache.Resource{MilliCPU: 1, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 19})),
// 			fits: true,
// 			test: "multiple init containers fit because it's the max, not sum, of containers and init containers",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 5})),
// 			fits: true,
// 			test: "both resources fit",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 5})),
// 			fits:    false,
// 			test:    "one resource memory fits",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceCPU, 2, 9, 10)},
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 2}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 19})),
// 			fits:    false,
// 			test:    "one resource cpu fits",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceMemory, 2, 19, 20)},
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 19})),
// 			fits: true,
// 			test: "equal edge case",
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 4, Memory: 1}), schedulercache.Resource{MilliCPU: 5, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 19})),
// 			fits: true,
// 			test: "equal edge case for init container",
// 		},
// 		{
// 			assembly:      newResourceAssembly(schedulercache.Resource{OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 1}}),
// 			nodeInfo: schedulercache.NewNodeInfo(newResourceAssembly(schedulercache.Resource{})),
// 			fits:     true,
// 			test:     "opaque resource fits",
// 		},
// 		{
// 			assembly:      newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{}), schedulercache.Resource{OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 1}}),
// 			nodeInfo: schedulercache.NewNodeInfo(newResourceAssembly(schedulercache.Resource{})),
// 			fits:     true,
// 			test:     "opaque resource fits for init container",
// 		},
// 		{
// 			assembly: newResourceAssembly(
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 10}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 0}})),
// 			fits:    false,
// 			test:    "opaque resource capacity enforced",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceA, 10, 0, 5)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{}),
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 10}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 0}})),
// 			fits:    false,
// 			test:    "opaque resource capacity enforced for init container",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceA, 10, 0, 5)},
// 		},
// 		{
// 			assembly: newResourceAssembly(
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 1}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 5}})),
// 			fits:    false,
// 			test:    "opaque resource allocatable enforced",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceA, 1, 5, 5)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{}),
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 1}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 5}})),
// 			fits:    false,
// 			test:    "opaque resource allocatable enforced for init container",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceA, 1, 5, 5)},
// 		},
// 		{
// 			assembly: newResourceAssembly(
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 3}},
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 3}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 2}})),
// 			fits:    false,
// 			test:    "opaque resource allocatable enforced for multiple containers",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceA, 6, 2, 5)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{}),
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 3}},
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 3}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 2}})),
// 			fits: true,
// 			test: "opaque resource allocatable admits multiple init containers",
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{}),
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 6}},
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 3}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceA: 2}})),
// 			fits:    false,
// 			test:    "opaque resource allocatable enforced for multiple init containers",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceA, 6, 2, 5)},
// 		},
// 		{
// 			assembly: newResourceAssembly(
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceB: 1}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0})),
// 			fits:    false,
// 			test:    "opaque resource allocatable enforced for unknown resource",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceB, 1, 0, 0)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{}),
// 				schedulercache.Resource{MilliCPU: 1, Memory: 1, OpaqueIntResources: map[v1.ResourceName]int64{opaqueResourceB: 1}}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 0, Memory: 0})),
// 			fits:    false,
// 			test:    "opaque resource allocatable enforced for unknown resource for init container",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(opaqueResourceB, 1, 0, 0)},
// 		},
// 	}
//
// 	for _, test := range enoughAssemblysTests {
// 		node := v1.Node{Status: v1.NodeStatus{Capacity: makeResources(10, 20, 0, 32, 5, 20).Capacity, Allocatable: makeAllocatableResources(10, 20, 0, 32, 5, 20)}}
// 		test.nodeInfo.SetNode(&node)
// 		fits, reasons, err := AssemblyFitsResources(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, test.reasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, test.reasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
//
// 	notEnoughAssemblysTests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		fits     bool
// 		test     string
// 		reasons  []algorithm.PredicateFailureReason
// 	}{
// 		{
// 			assembly: &v1.Assembly{},
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 10, Memory: 20})),
// 			fits:    false,
// 			test:    "even without specified resources predicate fails when there's no space for additional assembly",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceAssemblys, 1, 1, 1)},
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 5})),
// 			fits:    false,
// 			test:    "even if both resources fit predicate fails when there's no space for additional assembly",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceAssemblys, 1, 1, 1)},
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 19})),
// 			fits:    false,
// 			test:    "even for equal edge case predicate fails when there's no space for additional assembly",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceAssemblys, 1, 1, 1)},
// 		},
// 		{
// 			assembly: newResourceInitAssembly(newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 1}), schedulercache.Resource{MilliCPU: 5, Memory: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 19})),
// 			fits:    false,
// 			test:    "even for equal edge case predicate fails when there's no space for additional assembly due to init container",
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceAssemblys, 1, 1, 1)},
// 		},
// 	}
// 	for _, test := range notEnoughAssemblysTests {
// 		node := v1.Node{Status: v1.NodeStatus{Capacity: v1.ResourceList{}, Allocatable: makeAllocatableResources(10, 20, 0, 1, 0, 0)}}
// 		test.nodeInfo.SetNode(&node)
// 		fits, reasons, err := AssemblyFitsResources(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, test.reasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, test.reasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
//
// 	storageAssemblysTests := []struct {
// 		assembly           *v1.Assembly
// 		emptyDirLimit int64
// 		storageMedium v1.StorageMedium
// 		nodeInfo      *schedulercache.NodeInfo
// 		fits          bool
// 		test          string
// 		reasons       []algorithm.PredicateFailureReason
// 	}{
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1, StorageOverlay: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 10, Memory: 10, StorageOverlay: 20})),
// 			fits: false,
// 			test: "due to container scratch disk",
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceCPU, 1, 10, 10),
// 				NewInsufficientResourceError(v1.ResourceStorageScratch, 1, 20, 20),
// 			},
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1, StorageOverlay: 10}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 10})),
// 			fits: true,
// 			test: "assembly fit",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1, StorageOverlay: 18}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 2, StorageOverlay: 5})),
// 			fits: false,
// 			test: "request exceeds allocatable overlay storage resource",
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceStorageScratch, 18, 5, 20),
// 			},
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{StorageOverlay: 18}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 2, StorageOverlay: 5})),
// 			fits: false,
// 			test: "request exceeds allocatable overlay storage resource",
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceStorageScratch, 18, 5, 20),
// 			},
// 		},
// 		{
// 			assembly:           newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1, StorageOverlay: 10}),
// 			emptyDirLimit: 15,
// 			storageMedium: v1.StorageMediumDefault,
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 2, StorageOverlay: 5})),
// 			fits: false,
// 			test: "storage scratchrequest exceeds allocatable",
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceStorageScratch, 25, 5, 20),
// 			},
// 		},
// 		{
// 			assembly:           newResourceAssembly(schedulercache.Resource{}),
// 			emptyDirLimit: 25,
// 			storageMedium: v1.StorageMediumDefault,
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 2, StorageOverlay: 5})),
// 			fits: false,
// 			test: "storage scratchrequest exceeds allocatable",
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceStorageScratch, 25, 5, 20),
// 			},
// 		},
// 		{
// 			assembly:           newResourceAssembly(schedulercache.Resource{MilliCPU: 1, Memory: 1, StorageOverlay: 10}),
// 			emptyDirLimit: 15,
// 			storageMedium: v1.StorageMediumMemory,
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 2, Memory: 2, StorageOverlay: 5})),
// 			fits: true,
// 			test: "assembly fit with memory medium",
// 		},
// 	}
//
// 	for _, test := range storageAssemblysTests {
// 		node := v1.Node{Status: v1.NodeStatus{Capacity: makeResources(10, 20, 0, 32, 5, 20).Capacity, Allocatable: makeAllocatableResources(10, 20, 0, 32, 5, 20)}}
// 		test.nodeInfo.SetNode(&node)
// 		assembly := addStorageLimit(test.assembly, test.emptyDirLimit, test.storageMedium)
// 		fits, reasons, err := AssemblyFitsResources(assembly, PredicateMetadata(assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, test.reasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, test.reasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
//
// }
//
// func TestAssemblyFitsHost(t *testing.T) {
// 	tests := []struct {
// 		assembly  *v1.Assembly
// 		node *v1.Node
// 		fits bool
// 		test string
// 	}{
// 		{
// 			assembly:  &v1.Assembly{},
// 			node: &v1.Node{},
// 			fits: true,
// 			test: "no host specified",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				NodeName: "foo",
// 				Spec: v1.AssemblySpec{
// 				},
// 			},
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "foo",
// 				},
// 			},
// 			fits: true,
// 			test: "host matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				NodeName: "bar",
// 				Spec: v1.AssemblySpec{
//
// 				},
// 			},
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "foo",
// 				},
// 			},
// 			fits: false,
// 			test: "host doesn't match",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrAssemblyNotMatchHostName}
//
// 	for _, test := range tests {
// 		nodeInfo := schedulercache.NewNodeInfo()
// 		nodeInfo.SetNode(test.node)
// 		fits, reasons, err := AssemblyFitsHost(test.assembly, PredicateMetadata(test.assembly, nil), nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: unexpected difference: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func newAssembly(host string, hostPorts ...int) *v1.Assembly {
// 	networkPorts := []v1.ContainerPort{}
// 	for _, port := range hostPorts {
// 		networkPorts = append(networkPorts, v1.ContainerPort{HostPort: int32(port)})
// 	}
// 	return &v1.Assembly{
// 		NodeName: host,
// 		Spec: v1.AssemblySpec{
// 			// Containers: []v1.Container{
// 			// 	{
// 			// 		Ports: networkPorts,
// 			// 	},
// 			// },
// 		},
// 	}
// }
//
// func TestAssemblyFitsHostPorts(t *testing.T) {
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		fits     bool
// 		test     string
// 	}{
// 		{
// 			assembly:      &v1.Assembly{},
// 			nodeInfo: schedulercache.NewNodeInfo(),
// 			fits:     true,
// 			test:     "nothing running",
// 		},
// 		{
// 			assembly: newAssembly("m1", 8080),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newAssembly("m1", 9090)),
// 			fits: true,
// 			test: "other port",
// 		},
// 		{
// 			assembly: newAssembly("m1", 8080),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newAssembly("m1", 8080)),
// 			fits: false,
// 			test: "same port",
// 		},
// 		{
// 			assembly: newAssembly("m1", 8000, 8080),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newAssembly("m1", 8080)),
// 			fits: false,
// 			test: "second port",
// 		},
// 		{
// 			assembly: newAssembly("m1", 8000, 8080),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newAssembly("m1", 8001, 8080)),
// 			fits: false,
// 			test: "second port",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrAssemblyNotFitsHostPorts}
//
// 	for _, test := range tests {
// 		fits, reasons, err := AssemblyFitsHostPorts(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if test.fits != fits {
// 			t.Errorf("%s: expected %v, saw %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func TestGetUsedPorts(t *testing.T) {
// 	tests := []struct {
// 		assemblys []*v1.Assembly
//
// 		ports map[int]bool
// 	}{
// 		{
// 			[]*v1.Assembly{
// 				newAssembly("m1", 9090),
// 			},
// 			map[int]bool{9090: true},
// 		},
// 		{
// 			[]*v1.Assembly{
// 				newAssembly("m1", 9090),
// 				newAssembly("m1", 9091),
// 			},
// 			map[int]bool{9090: true, 9091: true},
// 		},
// 		{
// 			[]*v1.Assembly{
// 				newAssembly("m1", 9090),
// 				newAssembly("m2", 9091),
// 			},
// 			map[int]bool{9090: true, 9091: true},
// 		},
// 	}
//
// 	for _, test := range tests {
// 		ports := schedutil.GetUsedPorts(test.assemblys...)
// 		if !reflect.DeepEqual(test.ports, ports) {
// 			t.Errorf("%s: expected %v, got %v", "test get used ports", test.ports, ports)
// 		}
// 	}
// }
//
// func TestDiskConflicts(t *testing.T) {
// 	volState := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			GCEPersistentDisk: &v1.GCEPersistentDiskVolumeSource{
// 		// 				PDName: "foo",
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	volState2 := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			GCEPersistentDisk: &v1.GCEPersistentDiskVolumeSource{
// 		// 				PDName: "bar",
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		isOk     bool
// 		test     string
// 	}{
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(), true, "nothing"},
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "one state"},
// 		{&v1.Assembly{Spec: volState}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), false, "same state"},
// 		{&v1.Assembly{Spec: volState2}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "different state"},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrDiskConflict}
//
// 	for _, test := range tests {
// 		ok, reasons, err := NoDiskConflict(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !ok && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if test.isOk && !ok {
// 			t.Errorf("%s: expected ok, got none.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 		if !test.isOk && ok {
// 			t.Errorf("%s: expected no ok, got one.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 	}
// }
//
// func TestAWSDiskConflicts(t *testing.T) {
// 	volState := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{
// 		// 				VolumeID: "foo",
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	volState2 := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{
// 		// 				VolumeID: "bar",
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		isOk     bool
// 		test     string
// 	}{
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(), true, "nothing"},
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "one state"},
// 		{&v1.Assembly{Spec: volState}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), false, "same state"},
// 		{&v1.Assembly{Spec: volState2}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "different state"},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrDiskConflict}
//
// 	for _, test := range tests {
// 		ok, reasons, err := NoDiskConflict(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !ok && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if test.isOk && !ok {
// 			t.Errorf("%s: expected ok, got none.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 		if !test.isOk && ok {
// 			t.Errorf("%s: expected no ok, got one.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 	}
// }
//
// func TestRBDDiskConflicts(t *testing.T) {
// 	volState := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			RBD: &v1.RBDVolumeSource{
// 		// 				CephMonitors: []string{"a", "b"},
// 		// 				RBDPool:      "foo",
// 		// 				RBDImage:     "bar",
// 		// 				FSType:       "ext4",
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	volState2 := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			RBD: &v1.RBDVolumeSource{
// 		// 				CephMonitors: []string{"c", "d"},
// 		// 				RBDPool:      "foo",
// 		// 				RBDImage:     "bar",
// 		// 				FSType:       "ext4",
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		isOk     bool
// 		test     string
// 	}{
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(), true, "nothing"},
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "one state"},
// 		{&v1.Assembly{Spec: volState}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), false, "same state"},
// 		{&v1.Assembly{Spec: volState2}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "different state"},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrDiskConflict}
//
// 	for _, test := range tests {
// 		ok, reasons, err := NoDiskConflict(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !ok && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if test.isOk && !ok {
// 			t.Errorf("%s: expected ok, got none.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 		if !test.isOk && ok {
// 			t.Errorf("%s: expected no ok, got one.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 	}
// }
//
// func TestISCSIDiskConflicts(t *testing.T) {
// 	volState := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			ISCSI: &v1.ISCSIVolumeSource{
// 		// 				TargetPortal: "127.0.0.1:3260",
// 		// 				IQN:          "iqn.2016-12.server:storage.target01",
// 		// 				FSType:       "ext4",
// 		// 				Lun:          0,
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	volState2 := v1.AssemblySpec{
// 		// Volumes: []v1.Volume{
// 		// 	{
// 		// 		VolumeSource: v1.VolumeSource{
// 		// 			ISCSI: &v1.ISCSIVolumeSource{
// 		// 				TargetPortal: "127.0.0.1:3260",
// 		// 				IQN:          "iqn.2017-12.server:storage.target01",
// 		// 				FSType:       "ext4",
// 		// 				Lun:          0,
// 		// 			},
// 		// 		},
// 		// 	},
// 		// },
// 	}
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		isOk     bool
// 		test     string
// 	}{
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(), true, "nothing"},
// 		{&v1.Assembly{}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "one state"},
// 		{&v1.Assembly{Spec: volState}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), false, "same state"},
// 		{&v1.Assembly{Spec: volState2}, schedulercache.NewNodeInfo(&v1.Assembly{Spec: volState}), true, "different state"},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrDiskConflict}
//
// 	for _, test := range tests {
// 		ok, reasons, err := NoDiskConflict(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !ok && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if test.isOk && !ok {
// 			t.Errorf("%s: expected ok, got none.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 		if !test.isOk && ok {
// 			t.Errorf("%s: expected no ok, got one.  %v %s %s", test.test, test.assembly, test.nodeInfo, test.test)
// 		}
// 	}
// }
//
// func TestAssemblyFitsSelector(t *testing.T) {
// 	tests := []struct {
// 		assembly    *v1.Assembly
// 		labels map[string]string
// 		fits   bool
// 		test   string
// 	}{
// 		{
// 			assembly:  &v1.Assembly{},
// 			fits: true,
// 			test: "no selector",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					NodeSelector: map[string]string{
// 						"foo": "bar",
// 					},
// 				},
// 			},
// 			fits: false,
// 			test: "missing labels",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					NodeSelector: map[string]string{
// 						"foo": "bar",
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: true,
// 			test: "same labels",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					NodeSelector: map[string]string{
// 						"foo": "bar",
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 				"baz": "blah",
// 			},
// 			fits: true,
// 			test: "node labels are superset",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					NodeSelector: map[string]string{
// 						"foo": "bar",
// 						"baz": "blah",
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: false,
// 			test: "node labels are subset",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: v1.NodeSelectorOpIn,
// 												Values:   []string{"bar", "value2"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: true,
// 			test: "Assembly with matchExpressions using In operator that matches the existing node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "kernel-version",
// 												Operator: v1.NodeSelectorOpGt,
// 												Values:   []string{"0204"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				// We use two digit to denote major version and two digit for minor version.
// 				"kernel-version": "0206",
// 			},
// 			fits: true,
// 			test: "Assembly with matchExpressions using Gt operator that matches the existing node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "mem-type",
// 												Operator: v1.NodeSelectorOpNotIn,
// 												Values:   []string{"DDR", "DDR2"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"mem-type": "DDR3",
// 			},
// 			fits: true,
// 			test: "Assembly with matchExpressions using NotIn operator that matches the existing node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "GPU",
// 												Operator: v1.NodeSelectorOpExists,
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"GPU": "NVIDIA-GRID-K1",
// 			},
// 			fits: true,
// 			test: "Assembly with matchExpressions using Exists operator that matches the existing node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: v1.NodeSelectorOpIn,
// 												Values:   []string{"value1", "value2"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: false,
// 			test: "Assembly with affinity that don't match node's labels won't schedule onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: nil,
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: false,
// 			test: "Assembly with a nil []NodeSelectorTerm in affinity, can't match the node's labels and won't schedule onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: false,
// 			test: "Assembly with an empty []NodeSelectorTerm in affinity, can't match the node's labels and won't schedule onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: false,
// 			test: "Assembly with empty MatchExpressions is not a valid value will match no objects and won't schedule onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: true,
// 			test: "Assembly with no Affinity will schedule onto a node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: nil,
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: true,
// 			test: "Assembly with Affinity but nil NodeSelector will schedule onto a node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "GPU",
// 												Operator: v1.NodeSelectorOpExists,
// 											}, {
// 												Key:      "GPU",
// 												Operator: v1.NodeSelectorOpNotIn,
// 												Values:   []string{"AMD", "INTER"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"GPU": "NVIDIA-GRID-K1",
// 			},
// 			fits: true,
// 			test: "Assembly with multiple matchExpressions ANDed that matches the existing node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "GPU",
// 												Operator: v1.NodeSelectorOpExists,
// 											}, {
// 												Key:      "GPU",
// 												Operator: v1.NodeSelectorOpIn,
// 												Values:   []string{"AMD", "INTER"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"GPU": "NVIDIA-GRID-K1",
// 			},
// 			fits: false,
// 			test: "Assembly with multiple matchExpressions ANDed that doesn't match the existing node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: v1.NodeSelectorOpIn,
// 												Values:   []string{"bar", "value2"},
// 											},
// 										},
// 									},
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "diffkey",
// 												Operator: v1.NodeSelectorOpIn,
// 												Values:   []string{"wrong", "value2"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: true,
// 			test: "Assembly with multiple NodeSelectorTerms ORed in affinity, matches the node's labels and will schedule onto the node",
// 		},
// 		// TODO: Uncomment this test when implement RequiredDuringSchedulingRequiredDuringExecution
// 		//		{
// 		//			assembly: &v1.Assembly{
// 		//				ObjectMeta: metav1.ObjectMeta{
// 		//					Annotations: map[string]string{
// 		//						v1.AffinityAnnotationKey: `
// 		//						{"nodeAffinity": {
// 		//							"requiredDuringSchedulingRequiredDuringExecution": {
// 		//								"nodeSelectorTerms": [{
// 		//									"matchExpressions": [{
// 		//										"key": "foo",
// 		//										"operator": "In",
// 		//										"values": ["bar", "value2"]
// 		//									}]
// 		//								}]
// 		//							},
// 		//							"requiredDuringSchedulingIgnoredDuringExecution": {
// 		//								"nodeSelectorTerms": [{
// 		//									"matchExpressions": [{
// 		//										"key": "foo",
// 		//										"operator": "NotIn",
// 		//										"values": ["bar", "value2"]
// 		//									}]
// 		//								}]
// 		//							}
// 		//						}}`,
// 		//					},
// 		//				},
// 		//			},
// 		//			labels: map[string]string{
// 		//				"foo": "bar",
// 		//			},
// 		//			fits: false,
// 		//			test: "Assembly with an Affinity both requiredDuringSchedulingRequiredDuringExecution and " +
// 		//				"requiredDuringSchedulingIgnoredDuringExecution indicated that don't match node's labels and won't schedule onto the node",
// 		//		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					NodeSelector: map[string]string{
// 						"foo": "bar",
// 					},
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: v1.NodeSelectorOpExists,
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "bar",
// 			},
// 			fits: true,
// 			test: "Assembly with an Affinity and a AssemblySpec.NodeSelector(the old thing that we are deprecating) " +
// 				"both are satisfied, will schedule onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					NodeSelector: map[string]string{
// 						"foo": "bar",
// 					},
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: v1.NodeSelectorOpExists,
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			labels: map[string]string{
// 				"foo": "barrrrrr",
// 			},
// 			fits: false,
// 			test: "Assembly with an Affinity matches node's labels but the AssemblySpec.NodeSelector(the old thing that we are deprecating) " +
// 				"is not satisfied, won't schedule onto the node",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrNodeSelectorNotMatch}
//
// 	for _, test := range tests {
// 		node := v1.Node{ObjectMeta: metav1.ObjectMeta{Labels: test.labels}}
// 		nodeInfo := schedulercache.NewNodeInfo()
// 		nodeInfo.SetNode(&node)
//
// 		fits, reasons, err := AssemblyMatchNodeSelector(test.assembly, PredicateMetadata(test.assembly, nil), nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func TestNodeLabelPresence(t *testing.T) {
// 	label := map[string]string{"foo": "bar", "bar": "foo"}
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		labels   []string
// 		presence bool
// 		fits     bool
// 		test     string
// 	}{
// 		{
// 			labels:   []string{"baz"},
// 			presence: true,
// 			fits:     false,
// 			test:     "label does not match, presence true",
// 		},
// 		{
// 			labels:   []string{"baz"},
// 			presence: false,
// 			fits:     true,
// 			test:     "label does not match, presence false",
// 		},
// 		{
// 			labels:   []string{"foo", "baz"},
// 			presence: true,
// 			fits:     false,
// 			test:     "one label matches, presence true",
// 		},
// 		{
// 			labels:   []string{"foo", "baz"},
// 			presence: false,
// 			fits:     false,
// 			test:     "one label matches, presence false",
// 		},
// 		{
// 			labels:   []string{"foo", "bar"},
// 			presence: true,
// 			fits:     true,
// 			test:     "all labels match, presence true",
// 		},
// 		{
// 			labels:   []string{"foo", "bar"},
// 			presence: false,
// 			fits:     false,
// 			test:     "all labels match, presence false",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrNodeLabelPresenceViolated}
//
// 	for _, test := range tests {
// 		node := v1.Node{ObjectMeta: metav1.ObjectMeta{Labels: label}}
// 		nodeInfo := schedulercache.NewNodeInfo()
// 		nodeInfo.SetNode(&node)
//
// 		labelChecker := NodeLabelChecker{test.labels, test.presence}
// 		fits, reasons, err := labelChecker.CheckNodeLabelPresence(test.assembly, PredicateMetadata(test.assembly, nil), nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func TestServiceAffinity(t *testing.T) {
// 	selector := map[string]string{"foo": "bar"}
// 	labels1 := map[string]string{
// 		"region": "r1",
// 		"zone":   "z11",
// 	}
// 	labels2 := map[string]string{
// 		"region": "r1",
// 		"zone":   "z12",
// 	}
// 	labels3 := map[string]string{
// 		"region": "r2",
// 		"zone":   "z21",
// 	}
// 	labels4 := map[string]string{
// 		"region": "r2",
// 		"zone":   "z22",
// 	}
// 	node1 := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labels1}}
// 	node2 := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labels2}}
// 	node3 := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labels3}}
// 	node4 := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine4", Labels: labels4}}
// 	node5 := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine5", Labels: labels4}}
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		assemblys     []*v1.Assembly
// 		services []*v1.Service
// 		node     *v1.Node
// 		labels   []string
// 		fits     bool
// 		test     string
// 	}{
// 		{
// 			assembly:    new(v1.Assembly),
// 			node:   &node1,
// 			fits:   true,
// 			labels: []string{"region"},
// 			test:   "nothing scheduled",
// 		},
// 		{
// 			assembly:    &v1.Assembly{Spec: v1.AssemblySpec{NodeSelector: map[string]string{"region": "r1"}}},
// 			node:   &node1,
// 			fits:   true,
// 			labels: []string{"region"},
// 			test:   "assembly with region label match",
// 		},
// 		{
// 			assembly:    &v1.Assembly{Spec: v1.AssemblySpec{NodeSelector: map[string]string{"region": "r2"}}},
// 			node:   &node1,
// 			fits:   false,
// 			labels: []string{"region"},
// 			test:   "assembly with region label mismatch",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}}},
// 			fits:     true,
// 			labels:   []string{"region"},
// 			test:     "service assembly on same node",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine2", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}}},
// 			fits:     true,
// 			labels:   []string{"region"},
// 			test:     "service assembly on different node, region match",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector}},
// 			assemblys:     []*v1.Assembly{{ NodeName: "machine3", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}}},
// 			fits:     false,
// 			labels:   []string{"region"},
// 			test:     "service assembly on different node, region mismatch",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector, Namespace: "ns1"}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine3", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector, Namespace: "ns1"}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}, ObjectMeta: metav1.ObjectMeta{Namespace: "ns2"}}},
// 			fits:     true,
// 			labels:   []string{"region"},
// 			test:     "service in different namespace, region mismatch",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector, Namespace: "ns1"}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine3", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector, Namespace: "ns2"}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}, ObjectMeta: metav1.ObjectMeta{Namespace: "ns1"}}},
// 			fits:     true,
// 			labels:   []string{"region"},
// 			test:     "assembly in different namespace, region mismatch",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector, Namespace: "ns1"}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine3", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector, Namespace: "ns1"}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}, ObjectMeta: metav1.ObjectMeta{Namespace: "ns1"}}},
// 			fits:     false,
// 			labels:   []string{"region"},
// 			test:     "service and assembly in same namespace, region mismatch",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine2", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector}}},
// 			node:     &node1,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}}},
// 			fits:     false,
// 			labels:   []string{"region", "zone"},
// 			test:     "service assembly on different node, multiple labels, not all match",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: selector}},
// 			assemblys:     []*v1.Assembly{{NodeName: "machine5", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: selector}}},
// 			node:     &node4,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: selector}}},
// 			fits:     true,
// 			labels:   []string{"region", "zone"},
// 			test:     "service assembly on different node, multiple labels, all match",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrServiceAffinityViolated}
// 	for _, test := range tests {
// 		testIt := func(skipPrecompute bool) {
// 			nodes := []v1.Node{node1, node2, node3, node4, node5}
// 			nodeInfo := schedulercache.NewNodeInfo()
// 			nodeInfo.SetNode(test.node)
// 			nodeInfoMap := map[string]*schedulercache.NodeInfo{test.node.Name: nodeInfo}
// 			// Reimplementing the logic that the scheduler implements: Any time it makes a predicate, it registers any precomputations.
// 			predicate, precompute := NewServiceAffinityPredicate(schedulertesting.FakeAssemblyLister(test.assemblys), schedulertesting.FakeServiceLister(test.services), FakeNodeListInfo(nodes), test.labels)
// 			// Register a precomputation or Rewrite the precomputation to a no-op, depending on the state we want to test.
// 			RegisterPredicatePrecomputation("checkServiceAffinity-unitTestPredicate", func(pm *predicateMetadata) {
// 				if !skipPrecompute {
// 					precompute(pm)
// 				}
// 			})
// 			if pmeta, ok := (PredicateMetadata(test.assembly, nodeInfoMap)).(*predicateMetadata); ok {
// 				fits, reasons, err := predicate(test.assembly, pmeta, nodeInfo)
// 				if err != nil {
// 					t.Errorf("%s: unexpected error: %v", test.test, err)
// 				}
// 				if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 					t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 				}
// 				if fits != test.fits {
// 					t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 				}
// 			} else {
// 				t.Errorf("Error casting.")
// 			}
// 		}
//
// 		testIt(false) // Confirm that the predicate works without precomputed data (resilience)
// 		testIt(true)  // Confirm that the predicate works with the precomputed data (better performance)
// 	}
// }
//
// func TestEBSVolumeCountConflicts(t *testing.T) {
// 	oneVolAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{VolumeID: "ovp"},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	ebsPVCAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
// 			// 				ClaimName: "someEBSVol",
// 			// 			},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	splitPVCAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
// 			// 				ClaimName: "someNonEBSVol",
// 			// 			},
// 			// 		},
// 			// 	},
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
// 			// 				ClaimName: "someEBSVol",
// 			// 			},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	twoVolAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{VolumeID: "tvp1"},
// 			// 		},
// 			// 	},
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{VolumeID: "tvp2"},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	splitVolsAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			HostPath: &v1.HostPathVolumeSource{},
// 			// 		},
// 			// 	},
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{VolumeID: "svp"},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	nonApplicableAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			HostPath: &v1.HostPathVolumeSource{},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	deletedPVCAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
// 			// 				ClaimName: "deletedPVC",
// 			// 			},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	deletedPVAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
// 			// 				ClaimName: "pvcWithDeletedPV",
// 			// 			},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// 	emptyAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{},
// 	}
//
// 	tests := []struct {
// 		newAssembly       *v1.Assembly
// 		existingAssemblys []*v1.Assembly
// 		maxVols      int
// 		fits         bool
// 		test         string
// 	}{
// 		{
// 			newAssembly:       oneVolAssembly,
// 			existingAssemblys: []*v1.Assembly{twoVolAssembly, oneVolAssembly},
// 			maxVols:      4,
// 			fits:         true,
// 			test:         "fits when node capacity >= new assembly's EBS volumes",
// 		},
// 		{
// 			newAssembly:       twoVolAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly},
// 			maxVols:      2,
// 			fits:         false,
// 			test:         "doesn't fit when node capacity < new assembly's EBS volumes",
// 		},
// 		{
// 			newAssembly:       splitVolsAssembly,
// 			existingAssemblys: []*v1.Assembly{twoVolAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "new assembly's count ignores non-EBS volumes",
// 		},
// 		{
// 			newAssembly:       twoVolAssembly,
// 			existingAssemblys: []*v1.Assembly{splitVolsAssembly, nonApplicableAssembly, emptyAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "existing assemblys' counts ignore non-EBS volumes",
// 		},
// 		{
// 			newAssembly:       ebsPVCAssembly,
// 			existingAssemblys: []*v1.Assembly{splitVolsAssembly, nonApplicableAssembly, emptyAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "new assembly's count considers PVCs backed by EBS volumes",
// 		},
// 		{
// 			newAssembly:       splitPVCAssembly,
// 			existingAssemblys: []*v1.Assembly{splitVolsAssembly, oneVolAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "new assembly's count ignores PVCs not backed by EBS volumes",
// 		},
// 		{
// 			newAssembly:       twoVolAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, ebsPVCAssembly},
// 			maxVols:      3,
// 			fits:         false,
// 			test:         "existing assemblys' counts considers PVCs backed by EBS volumes",
// 		},
// 		{
// 			newAssembly:       twoVolAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, twoVolAssembly, ebsPVCAssembly},
// 			maxVols:      4,
// 			fits:         true,
// 			test:         "already-mounted EBS volumes are always ok to allow",
// 		},
// 		{
// 			newAssembly:       splitVolsAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, oneVolAssembly, ebsPVCAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "the same EBS volumes are not counted multiple times",
// 		},
// 		{
// 			newAssembly:       ebsPVCAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, deletedPVCAssembly},
// 			maxVols:      2,
// 			fits:         false,
// 			test:         "assembly with missing PVC is counted towards the PV limit",
// 		},
// 		{
// 			newAssembly:       ebsPVCAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, deletedPVCAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "assembly with missing PVC is counted towards the PV limit",
// 		},
// 		{
// 			newAssembly:       ebsPVCAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, deletedPVAssembly},
// 			maxVols:      2,
// 			fits:         false,
// 			test:         "assembly with missing PV is counted towards the PV limit",
// 		},
// 		{
// 			newAssembly:       ebsPVCAssembly,
// 			existingAssemblys: []*v1.Assembly{oneVolAssembly, deletedPVAssembly},
// 			maxVols:      3,
// 			fits:         true,
// 			test:         "assembly with missing PV is counted towards the PV limit",
// 		},
// 	}
//
// 	pvInfo := FakePersistentVolumeInfo{
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "someEBSVol"},
// 			Spec: v1.PersistentVolumeSpec{
// 				PersistentVolumeSource: v1.PersistentVolumeSource{
// 					AWSElasticBlockStore: &v1.AWSElasticBlockStoreVolumeSource{VolumeID: "ebsVol"},
// 				},
// 			},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "someNonEBSVol"},
// 			Spec: v1.PersistentVolumeSpec{
// 				PersistentVolumeSource: v1.PersistentVolumeSource{},
// 			},
// 		},
// 	}
//
// 	pvcInfo := FakePersistentVolumeClaimInfo{
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "someEBSVol"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "someEBSVol"},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "someNonEBSVol"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "someNonEBSVol"},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "pvcWithDeletedPV"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "pvcWithDeletedPV"},
// 		},
// 	}
//
// 	filter := VolumeFilter{
// 		FilterVolume: func(vol *v1.Volume) (string, bool) {
// 			if vol.AWSElasticBlockStore != nil {
// 				return vol.AWSElasticBlockStore.VolumeID, true
// 			}
// 			return "", false
// 		},
// 		FilterPersistentVolume: func(pv *v1.PersistentVolume) (string, bool) {
// 			if pv.Spec.AWSElasticBlockStore != nil {
// 				return pv.Spec.AWSElasticBlockStore.VolumeID, true
// 			}
// 			return "", false
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrMaxVolumeCountExceeded}
//
// 	for _, test := range tests {
// 		pred := NewMaxPDVolumeCountPredicate(filter, test.maxVols, pvInfo, pvcInfo)
// 		fits, reasons, err := pred(test.newAssembly, PredicateMetadata(test.newAssembly, nil), schedulercache.NewNodeInfo(test.existingAssemblys...))
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected %v, got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func newAssemblyWithPort(hostPorts ...int) *v1.Assembly {
// 	// networkPorts := []v1.ContainerPort{}
// 	// for _, port := range hostPorts {
// 	// 	networkPorts = append(networkPorts, v1.ContainerPort{HostPort: int32(port)})
// 	// }
// 	return &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Containers: []v1.Container{
// 			// 	{
// 			// 		Ports: networkPorts,
// 			// 	},
// 			// },
// 		},
// 	}
// }
//
// func TestRunGeneralPredicates(t *testing.T) {
// 	resourceTests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		node     *v1.Node
// 		fits     bool
// 		test     string
// 		wErr     error
// 		reasons  []algorithm.PredicateFailureReason
// 	}{
// 		{
// 			assembly: &v1.Assembly{},
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 19})),
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{Name: "machine1"},
// 				Status:     v1.NodeStatus{Capacity: makeResources(10, 20, 0, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 0, 32, 0, 0)},
// 			},
// 			fits: true,
// 			wErr: nil,
// 			test: "no resources/port/host requested always fits",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 8, Memory: 10}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 19})),
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{Name: "machine1"},
// 				Status:     v1.NodeStatus{Capacity: makeResources(10, 20, 0, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 0, 32, 0, 0)},
// 			},
// 			fits: false,
// 			wErr: nil,
// 			reasons: []algorithm.PredicateFailureReason{
// 				NewInsufficientResourceError(v1.ResourceCPU, 8, 5, 10),
// 				NewInsufficientResourceError(v1.ResourceMemory, 10, 19, 20),
// 			},
// 			test: "not enough cpu and memory resource",
// 		},
// 		{
// 			assembly: &v1.Assembly{},
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 9, Memory: 19})),
// 			node: &v1.Node{Status: v1.NodeStatus{Capacity: makeResources(10, 20, 1, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 1, 32, 0, 0)}},
// 			fits: true,
// 			wErr: nil,
// 			test: "no resources/port/host requested always fits on GPU machine",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 3, Memory: 1, NvidiaGPU: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 10, NvidiaGPU: 1})),
// 			node:    &v1.Node{Status: v1.NodeStatus{Capacity: makeResources(10, 20, 1, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 1, 32, 0, 0)}},
// 			fits:    false,
// 			wErr:    nil,
// 			reasons: []algorithm.PredicateFailureReason{NewInsufficientResourceError(v1.ResourceNvidiaGPU, 1, 1, 1)},
// 			test:    "not enough GPU resource",
// 		},
// 		{
// 			assembly: newResourceAssembly(schedulercache.Resource{MilliCPU: 3, Memory: 1, NvidiaGPU: 1}),
// 			nodeInfo: schedulercache.NewNodeInfo(
// 				newResourceAssembly(schedulercache.Resource{MilliCPU: 5, Memory: 10, NvidiaGPU: 0})),
// 			node: &v1.Node{Status: v1.NodeStatus{Capacity: makeResources(10, 20, 1, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 1, 32, 0, 0)}},
// 			fits: true,
// 			wErr: nil,
// 			test: "enough GPU resource",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				NodeName: "machine2",
// 				Spec: v1.AssemblySpec{
// 				},
// 			},
// 			nodeInfo: schedulercache.NewNodeInfo(),
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{Name: "machine1"},
// 				Status:     v1.NodeStatus{Capacity: makeResources(10, 20, 0, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 0, 32, 0, 0)},
// 			},
// 			fits:    false,
// 			wErr:    nil,
// 			reasons: []algorithm.PredicateFailureReason{ErrAssemblyNotMatchHostName},
// 			test:    "host not match",
// 		},
// 		{
// 			assembly:      newAssemblyWithPort(123),
// 			nodeInfo: schedulercache.NewNodeInfo(newAssemblyWithPort(123)),
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{Name: "machine1"},
// 				Status:     v1.NodeStatus{Capacity: makeResources(10, 20, 0, 32, 0, 0).Capacity, Allocatable: makeAllocatableResources(10, 20, 0, 32, 0, 0)},
// 			},
// 			fits:    false,
// 			wErr:    nil,
// 			reasons: []algorithm.PredicateFailureReason{ErrAssemblyNotFitsHostPorts},
// 			test:    "hostport conflict",
// 		},
// 	}
// 	for _, test := range resourceTests {
// 		test.nodeInfo.SetNode(test.node)
// 		fits, reasons, err := GeneralPredicates(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, test.reasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, test.reasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func TestInterAssemblyAffinity(t *testing.T) {
// 	assemblyLabel := map[string]string{"service": "securityscan"}
// 	labels1 := map[string]string{
// 		"region": "r1",
// 		"zone":   "z11",
// 	}
// 	assemblyLabel2 := map[string]string{"security": "S1"}
// 	node1 := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labels1}}
// 	tests := []struct {
// 		assembly  *v1.Assembly
// 		assemblys []*v1.Assembly
// 		node *v1.Node
// 		fits bool
// 		test string
// 	}{
// 		{
// 			assembly:  new(v1.Assembly),
// 			node: &node1,
// 			fits: true,
// 			test: "A assembly that has no required assembly affinity scheduling rules can schedule onto a node with no existing assemblys",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: true,
// 			test: "satisfies with requiredDuringSchedulingIgnoredDuringExecution in AssemblyAffinity using In operator that matches the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpNotIn,
// 												Values:   []string{"securityscan3", "value3"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: true,
// 			test: "satisfies the assembly with requiredDuringSchedulingIgnoredDuringExecution in AssemblyAffinity using not in operator in labelSelector that matches the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									Namespaces: []string{"DiffNameSpace"},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel, Namespace: "ns"}}},
// 			node: &node1,
// 			fits: false,
// 			test: "Does not satisfy the AssemblyAffinity with labelSelector because of diff Namespace",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"antivirusscan", "value2"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: false,
// 			test: "Doesn't satisfy the AssemblyAffinity because of unmatching labelSelector with the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpExists,
// 											}, {
// 												Key:      "wrongkey",
// 												Operator: metav1.LabelSelectorOpDoesNotExist,
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								}, {
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan"},
// 											}, {
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpNotIn,
// 												Values:   []string{"WrongValue"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: true,
// 			test: "satisfies the AssemblyAffinity with different label Operators in multiple RequiredDuringSchedulingIgnoredDuringExecution ",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpExists,
// 											}, {
// 												Key:      "wrongkey",
// 												Operator: metav1.LabelSelectorOpDoesNotExist,
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								}, {
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan2"},
// 											}, {
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpNotIn,
// 												Values:   []string{"WrongValue"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: false,
// 			test: "The labelSelector requirements(items of matchExpressions) are ANDed, the assembly cannot schedule onto the node because one of the matchExpression item don't match.",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"antivirusscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "node",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: true,
// 			test: "satisfies the AssemblyAffinity and AssemblyAntiAffinity with the existing assembly",
// 		},
// 		// TODO: Uncomment this block when implement RequiredDuringSchedulingRequiredDuringExecution.
// 		//{
// 		//	 assembly: &v1.Assembly{
// 		//		ObjectMeta: metav1.ObjectMeta{
// 		//			Labels: assemblyLabel2,
// 		//			Annotations: map[string]string{
// 		//				v1.AffinityAnnotationKey: `
// 		//				{"assemblyAffinity": {
// 		//					"requiredDuringSchedulingRequiredDuringExecution": [
// 		//						{
// 		//							"labelSelector": {
// 		//								"matchExpressions": [{
// 		//									"key": "service",
// 		//									"operator": "Exists"
// 		//								}, {
// 		//									"key": "wrongkey",
// 		//									"operator": "DoesNotExist"
// 		//								}]
// 		//							},
// 		//							"topologyKey": "region"
// 		//						}, {
// 		//							"labelSelector": {
// 		//								"matchExpressions": [{
// 		//									"key": "service",
// 		//									"operator": "In",
// 		//									"values": ["securityscan"]
// 		//								}, {
// 		//									"key": "service",
// 		//									"operator": "NotIn",
// 		//									"values": ["WrongValue"]
// 		//								}]
// 		//							},
// 		//							"topologyKey": "region"
// 		//						}
// 		//					]
// 		//				}}`,
// 		//			},
// 		//		},
// 		//	},
// 		//	assemblys: []*v1.Assembly{{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblylabel}}},
// 		//	node: &node1,
// 		//	fits: true,
// 		//	test: "satisfies the AssemblyAffinity with different Label Operators in multiple RequiredDuringSchedulingRequiredDuringExecution ",
// 		//},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"antivirusscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "node",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					NodeName: "machine1",
// 					Spec: v1.AssemblySpec{
//
// 						Affinity: &v1.Affinity{
// 							AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 								RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 									{
// 										LabelSelector: &metav1.LabelSelector{
// 											MatchExpressions: []metav1.LabelSelectorRequirement{
// 												{
// 													Key:      "service",
// 													Operator: metav1.LabelSelectorOpIn,
// 													Values:   []string{"antivirusscan", "value2"},
// 												},
// 											},
// 										},
// 										TopologyKey: "node",
// 									},
// 								},
// 							},
// 						},
// 					},
// 					ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel},
// 				},
// 			},
// 			node: &node1,
// 			fits: true,
// 			test: "satisfies the AssemblyAffinity and AssemblyAntiAffinity and AssemblyAntiAffinity symmetry with the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel2,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "zone",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: false,
// 			test: "satisfies the AssemblyAffinity but doesn't satisfies the AssemblyAntiAffinity with the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"antivirusscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "node",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					NodeName: "machine1",
// 					Spec: v1.AssemblySpec{
// 						Affinity: &v1.Affinity{
// 							AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 								RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 									{
// 										LabelSelector: &metav1.LabelSelector{
// 											MatchExpressions: []metav1.LabelSelectorRequirement{
// 												{
// 													Key:      "service",
// 													Operator: metav1.LabelSelectorOpIn,
// 													Values:   []string{"securityscan", "value2"},
// 												},
// 											},
// 										},
// 										TopologyKey: "zone",
// 									},
// 								},
// 							},
// 						},
// 					},
// 					ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel},
// 				},
// 			},
// 			node: &node1,
// 			fits: false,
// 			test: "satisfies the AssemblyAffinity and AssemblyAntiAffinity but doesn't satisfies AssemblyAntiAffinity symmetry with the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel,
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "service",
// 												Operator: metav1.LabelSelectorOpNotIn,
// 												Values:   []string{"securityscan", "value2"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{{NodeName: "machine2", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel}}},
// 			node: &node1,
// 			fits: false,
// 			test: "assembly matches its own Label in AssemblyAffinity and that matches the existing assembly Labels",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel,
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					NodeName: "machine1",
// 					Spec: v1.AssemblySpec{
// 						Affinity: &v1.Affinity{
// 							AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 								RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 									{
// 										LabelSelector: &metav1.LabelSelector{
// 											MatchExpressions: []metav1.LabelSelectorRequirement{
// 												{
// 													Key:      "service",
// 													Operator: metav1.LabelSelectorOpIn,
// 													Values:   []string{"securityscan", "value2"},
// 												},
// 											},
// 										},
// 										TopologyKey: "zone",
// 									},
// 								},
// 							},
// 						},
// 					},
// 					ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel},
// 				},
// 			},
// 			node: &node1,
// 			fits: false,
// 			test: "verify that AssemblyAntiAffinity from existing assembly is respected when assembly has no AntiAffinity constraints. doesn't satisfy AssemblyAntiAffinity symmetry with the existing assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: assemblyLabel,
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					NodeName: "machine1",
// 					Spec: v1.AssemblySpec{
// 						Affinity: &v1.Affinity{
// 							AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 								RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 									{
// 										LabelSelector: &metav1.LabelSelector{
// 											MatchExpressions: []metav1.LabelSelectorRequirement{
// 												{
// 													Key:      "service",
// 													Operator: metav1.LabelSelectorOpNotIn,
// 													Values:   []string{"securityscan", "value2"},
// 												},
// 											},
// 										},
// 										TopologyKey: "zone",
// 									},
// 								},
// 							},
// 						},
// 					},
// 					ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabel},
// 				},
// 			},
// 			node: &node1,
// 			fits: true,
// 			test: "verify that AssemblyAntiAffinity from existing assembly is respected when assembly has no AntiAffinity constraints. satisfy AssemblyAntiAffinity symmetry with the existing assembly",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrAssemblyAffinityNotMatch}
//
// 	for _, test := range tests {
// 		node := test.node
// 		var assemblysOnNode []*v1.Assembly
// 		for _, assembly := range test.assemblys {
// 			if assembly.NodeName() == node.Name {
// 				assemblysOnNode = append(assemblysOnNode, assembly)
// 			}
// 		}
//
// 		fit := AssemblyAffinityChecker{
// 			info:      FakeNodeInfo(*node),
// 			assemblyLister: schedulertesting.FakeAssemblyLister(test.assemblys),
// 		}
// 		nodeInfo := schedulercache.NewNodeInfo(assemblysOnNode...)
// 		nodeInfo.SetNode(test.node)
// 		nodeInfoMap := map[string]*schedulercache.NodeInfo{test.node.Name: nodeInfo}
// 		fits, reasons, err := fit.InterAssemblyAffinityMatches(test.assembly, PredicateMetadata(test.assembly, nodeInfoMap), nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected %v got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func TestInterAssemblyAffinityWithMultipleNodes(t *testing.T) {
// 	assemblyLabelA := map[string]string{
// 		"foo": "bar",
// 	}
// 	labelRgChina := map[string]string{
// 		"region": "China",
// 	}
// 	labelRgChinaAzAz1 := map[string]string{
// 		"region": "China",
// 		"az":     "az1",
// 	}
// 	labelRgIndia := map[string]string{
// 		"region": "India",
// 	}
// 	labelRgUS := map[string]string{
// 		"region": "US",
// 	}
//
// 	tests := []struct {
// 		assembly    *v1.Assembly
// 		assemblys   []*v1.Assembly
// 		nodes  []v1.Node
// 		fits   map[string]bool
// 		test   string
// 		nometa bool
// 	}{
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"bar"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{NodeName: "machine1", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelA}},
// 			},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgChinaAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelRgIndia}},
// 			},
// 			fits: map[string]bool{
// 				"machine1": true,
// 				"machine2": true,
// 				"machine3": false,
// 			},
// 			test: "A assembly can be scheduled onto all the nodes that have the same topology key & label value with one of them has an existing assembly that match the affinity rules",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						NodeAffinity: &v1.NodeAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: &v1.NodeSelector{
// 								NodeSelectorTerms: []v1.NodeSelectorTerm{
// 									{
// 										MatchExpressions: []v1.NodeSelectorRequirement{
// 											{
// 												Key:      "hostname",
// 												Operator: v1.NodeSelectorOpNotIn,
// 												Values:   []string{"h1"},
// 											},
// 										},
// 									},
// 								},
// 							},
// 						},
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"abc"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{NodeName: "nodeA", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "abc"}}},
// 				{NodeName: "nodeB", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "def"}}},
// 			},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeA", Labels: map[string]string{"region": "r1", "hostname": "h1"}}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeB", Labels: map[string]string{"region": "r1", "hostname": "h2"}}},
// 			},
// 			fits: map[string]bool{
// 				"nodeA": false,
// 				"nodeB": true,
// 			},
// 			test: "NodeA and nodeB have same topologyKey and label value. NodeA does not satisfy node affinity rule, but has an existing assembly that match the inter assembly affinity rule. The assembly can be scheduled onto nodeB.",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"foo": "bar",
// 					},
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAffinity: &v1.AssemblyAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"bar"},
// 											},
// 										},
// 									},
// 									TopologyKey: "zone",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeA", Labels: map[string]string{"zone": "az1", "hostname": "h1"}}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeB", Labels: map[string]string{"zone": "az2", "hostname": "h2"}}},
// 			},
// 			fits: map[string]bool{
// 				"nodeA": true,
// 				"nodeB": true,
// 			},
// 			test: "The affinity rule is to schedule all of the assemblys of this collection to the same zone. The first assembly of the collection " +
// 				"should not be blocked from being scheduled onto any node, even there's no existing assembly that match the rule anywhere.",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"abc"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{NodeName: "nodeA", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "abc"}}},
// 			},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeA", Labels: map[string]string{"region": "r1", "hostname": "nodeA"}}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeB", Labels: map[string]string{"region": "r1", "hostname": "nodeB"}}},
// 			},
// 			fits: map[string]bool{
// 				"nodeA": false,
// 				"nodeB": false,
// 			},
// 			test: "NodeA and nodeB have same topologyKey and label value. NodeA has an existing assembly that match the inter assembly affinity rule. The assembly can not be scheduled onto nodeA and nodeB.",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"abc"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{NodeName: "nodeA", Spec: v1.AssemblySpec{}, ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "abc"}}},
// 			},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeA", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeB", Labels: labelRgChinaAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeC", Labels: labelRgIndia}},
// 			},
// 			fits: map[string]bool{
// 				"nodeA": false,
// 				"nodeB": false,
// 				"nodeC": true,
// 			},
// 			test: "NodeA and nodeB have same topologyKey and label value. NodeA has an existing assembly that match the inter assembly affinity rule. The assembly can not be scheduled onto nodeA and nodeB but can be schedulerd onto nodeC",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "123"}},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"bar"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "nodeA"}, ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "bar"}}},
// 				{
// 					NodeName: "nodeC",
// 					Spec: v1.AssemblySpec{
// 						Affinity: &v1.Affinity{
// 							AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 								RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 									{
// 										LabelSelector: &metav1.LabelSelector{
// 											MatchExpressions: []metav1.LabelSelectorRequirement{
// 												{
// 													Key:      "foo",
// 													Operator: metav1.LabelSelectorOpIn,
// 													Values:   []string{"123"},
// 												},
// 											},
// 										},
// 										TopologyKey: "region",
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeA", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeB", Labels: labelRgChinaAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeC", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeD", Labels: labelRgUS}},
// 			},
// 			fits: map[string]bool{
// 				"nodeA": false,
// 				"nodeB": false,
// 				"nodeC": false,
// 				"nodeD": true,
// 			},
// 			test:   "NodeA and nodeB have same topologyKey and label value. NodeA has an existing assembly that match the inter assembly affinity rule. NodeC has an existing assembly that match the inter assembly affinity rule. The assembly can not be scheduled onto nodeA, nodeB and nodeC but can be schedulerd onto nodeD",
// 			nometa: true,
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels:    map[string]string{"foo": "123"},
// 					Namespace: "NS1",
// 				},
// 				Spec: v1.AssemblySpec{
// 					Affinity: &v1.Affinity{
// 						AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 							RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 								{
// 									LabelSelector: &metav1.LabelSelector{
// 										MatchExpressions: []metav1.LabelSelectorRequirement{
// 											{
// 												Key:      "foo",
// 												Operator: metav1.LabelSelectorOpIn,
// 												Values:   []string{"bar"},
// 											},
// 										},
// 									},
// 									TopologyKey: "region",
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					ObjectMeta: metav1.ObjectMeta{
// 						Labels:    map[string]string{"foo": "bar"},
// 						Namespace: "NS1",
// 					},
// 					NodeName: "nodeA",
// 					Spec: v1.AssemblySpec{},
// 				},
// 				{
// 					ObjectMeta: metav1.ObjectMeta{Namespace: "NS2"},
// 					NodeName: "nodeC",
// 					Spec: v1.AssemblySpec{
//
// 						Affinity: &v1.Affinity{
// 							AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 								RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 									{
// 										LabelSelector: &metav1.LabelSelector{
// 											MatchExpressions: []metav1.LabelSelectorRequirement{
// 												{
// 													Key:      "foo",
// 													Operator: metav1.LabelSelectorOpIn,
// 													Values:   []string{"123"},
// 												},
// 											},
// 										},
// 										TopologyKey: "region",
// 									},
// 								},
// 							},
// 						},
// 					},
// 				},
// 			},
// 			nodes: []v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeA", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeB", Labels: labelRgChinaAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "nodeC", Labels: labelRgIndia}},
// 			},
// 			fits: map[string]bool{
// 				"nodeA": false,
// 				"nodeB": false,
// 				"nodeC": true,
// 			},
// 			test: "NodeA and nodeB have same topologyKey and label value. NodeA has an existing assembly that match the inter assembly affinity rule. The assembly can not be scheduled onto nodeA, nodeB, but can be schedulerd onto nodeC (NodeC has an existing assembly that match the inter assembly affinity rule but in different namespace)",
// 		},
// 	}
// 	affinityExpectedFailureReasons := []algorithm.PredicateFailureReason{ErrAssemblyAffinityNotMatch}
// 	selectorExpectedFailureReasons := []algorithm.PredicateFailureReason{ErrNodeSelectorNotMatch}
//
// 	for _, test := range tests {
// 		nodeListInfo := FakeNodeListInfo(test.nodes)
// 		for _, node := range test.nodes {
// 			var assemblysOnNode []*v1.Assembly
// 			for _, assembly := range test.assemblys {
// 				if assembly.NodeName() == node.Name {
// 					assemblysOnNode = append(assemblysOnNode, assembly)
// 				}
// 			}
//
// 			testFit := AssemblyAffinityChecker{
// 				info:      nodeListInfo,
// 				assemblyLister: schedulertesting.FakeAssemblyLister(test.assemblys),
// 			}
// 			nodeInfo := schedulercache.NewNodeInfo(assemblysOnNode...)
// 			nodeInfo.SetNode(&node)
// 			nodeInfoMap := map[string]*schedulercache.NodeInfo{node.Name: nodeInfo}
//
// 			var meta interface{} = nil
//
// 			if !test.nometa {
// 				meta = PredicateMetadata(test.assembly, nodeInfoMap)
// 			}
//
// 			fits, reasons, err := testFit.InterAssemblyAffinityMatches(test.assembly, meta, nodeInfo)
// 			if err != nil {
// 				t.Errorf("%s: unexpected error %v", test.test, err)
// 			}
// 			if !fits && !reflect.DeepEqual(reasons, affinityExpectedFailureReasons) {
// 				t.Errorf("%s: unexpected failure reasons: %v", test.test, reasons)
// 			}
// 			affinity := test.assembly.Spec.Affinity
// 			if affinity != nil && affinity.NodeAffinity != nil {
// 				nodeInfo := schedulercache.NewNodeInfo()
// 				nodeInfo.SetNode(&node)
// 				nodeInfoMap := map[string]*schedulercache.NodeInfo{node.Name: nodeInfo}
// 				fits2, reasons, err := AssemblyMatchNodeSelector(test.assembly, PredicateMetadata(test.assembly, nodeInfoMap), nodeInfo)
// 				if err != nil {
// 					t.Errorf("%s: unexpected error: %v", test.test, err)
// 				}
// 				if !fits2 && !reflect.DeepEqual(reasons, selectorExpectedFailureReasons) {
// 					t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.test, reasons, selectorExpectedFailureReasons)
// 				}
// 				fits = fits && fits2
// 			}
//
// 			if fits != test.fits[node.Name] {
// 				t.Errorf("%s: expected %v for %s got %v", test.test, test.fits[node.Name], node.Name, fits)
// 			}
// 		}
// 	}
// }
//
// func TestAssemblyToleratesTaints(t *testing.T) {
// 	assemblyTolerateTaintsTests := []struct {
// 		assembly  *v1.Assembly
// 		node v1.Node
// 		fits bool
// 		test string
// 	}{
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly0",
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{{Key: "dedicated", Value: "user1", Effect: "NoSchedule"}},
// 				},
// 			},
// 			fits: false,
// 			test: "a assembly having no tolerations can't be scheduled onto a node with nonempty taints",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly1",
// 				},
// 				Spec: v1.AssemblySpec{
// 					Containers:  []v1.Container{{Image: "assembly1:V1"}},
// 					Tolerations: []v1.Toleration{{Key: "dedicated", Value: "user1", Effect: "NoSchedule"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{{Key: "dedicated", Value: "user1", Effect: "NoSchedule"}},
// 				},
// 			},
// 			fits: true,
// 			test: "a assembly which can be scheduled on a dedicated node assigned to user1 with effect NoSchedule",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 					// Containers:  []v1.Container{{Image: "assembly2:V1"}},
// 					Tolerations: []v1.Toleration{{Key: "dedicated", Operator: "Equal", Value: "user2", Effect: "NoSchedule"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{{Key: "dedicated", Value: "user1", Effect: "NoSchedule"}},
// 				},
// 			},
// 			fits: false,
// 			test: "a assembly which can't be scheduled on a dedicated node assigned to user2 with effect NoSchedule",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 					// Containers:  []v1.Container{{Image: "assembly2:V1"}},
// 					Tolerations: []v1.Toleration{{Key: "foo", Operator: "Exists", Effect: "NoSchedule"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{{Key: "foo", Value: "bar", Effect: "NoSchedule"}},
// 				},
// 			},
// 			fits: true,
// 			test: "a assembly can be scheduled onto the node, with a toleration uses operator Exists that tolerates the taints on the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 					// sContainers: []v1.Container{{Image: "assembly2:V1"}},
// 					Tolerations: []v1.Toleration{
// 						{Key: "dedicated", Operator: "Equal", Value: "user2", Effect: "NoSchedule"},
// 						{Key: "foo", Operator: "Exists", Effect: "NoSchedule"},
// 					},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{Key: "dedicated", Value: "user2", Effect: "NoSchedule"},
// 						{Key: "foo", Value: "bar", Effect: "NoSchedule"},
// 					},
// 				},
// 			},
// 			fits: true,
// 			test: "a assembly has multiple tolerations, node has multiple taints, all the taints are tolerated, assembly can be scheduled onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 				//d	Containers:  []v1.Container{{Image: "assembly2:V1"}},
// 					Tolerations: []v1.Toleration{{Key: "foo", Operator: "Equal", Value: "bar", Effect: "PreferNoSchedule"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{Key: "foo", Value: "bar", Effect: "NoSchedule"},
// 					},
// 				},
// 			},
// 			fits: false,
// 			test: "a assembly has a toleration that keys and values match the taint on the node, but (non-empty) effect doesn't match, " +
// 				"can't be scheduled onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 				//d	Containers:  []v1.Container{{Image: "assembly2:V1"}},
// 					Tolerations: []v1.Toleration{{Key: "foo", Operator: "Equal", Value: "bar"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{Key: "foo", Value: "bar", Effect: "NoSchedule"},
// 					},
// 				},
// 			},
// 			fits: true,
// 			test: "The assembly has a toleration that keys and values match the taint on the node, the effect of toleration is empty, " +
// 				"and the effect of taint is NoSchedule. Assembly can be scheduled onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 				//	Containers:  []v1.Container{{Image: "assembly2:V1"}},
// 					Tolerations: []v1.Toleration{{Key: "dedicated", Operator: "Equal", Value: "user2", Effect: "NoSchedule"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{Key: "dedicated", Value: "user1", Effect: "PreferNoSchedule"},
// 					},
// 				},
// 			},
// 			fits: true,
// 			test: "The assembly has a toleration that key and value don't match the taint on the node, " +
// 				"but the effect of taint on node is PreferNochedule. Assembly can be scheduled onto the node",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "assembly2",
// 				},
// 				Spec: v1.AssemblySpec{
// 				//	Containers: []v1.Container{{Image: "assembly2:V1"}},
// 				},
// 			},
// 			node: v1.Node{
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{Key: "dedicated", Value: "user1", Effect: "PreferNoSchedule"},
// 					},
// 				},
// 			},
// 			fits: true,
// 			test: "The assembly has no toleration, " +
// 				"but the effect of taint on node is PreferNochedule. Assembly can be scheduled onto the node",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrTaintsTolerationsNotMatch}
//
// 	for _, test := range assemblyTolerateTaintsTests {
// 		nodeInfo := schedulercache.NewNodeInfo()
// 		nodeInfo.SetNode(&test.node)
// 		fits, reasons, err := AssemblyToleratesNodeTaints(test.assembly, PredicateMetadata(test.assembly, nil), nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s, unexpected error: %v", test.test, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s, unexpected failure reason: %v, want: %v", test.test, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s, expected: %v got %v", test.test, test.fits, fits)
// 		}
// 	}
// }
//
// func makeEmptyNodeInfo(node *v1.Node) *schedulercache.NodeInfo {
// 	nodeInfo := schedulercache.NewNodeInfo()
// 	nodeInfo.SetNode(node)
// 	return nodeInfo
// }
//
// func TestAssemblySchedulesOnNodeWithMemoryPressureCondition(t *testing.T) {
// 	// specify best-effort assembly
// 	bestEffortAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Containers: []v1.Container{
// 			// 	{
// 			// 		Name:            "container",
// 			// 		Image:           "image",
// 			// 		ImagePullPolicy: "Always",
// 			// 		// no requirements -> best effort assembly
// 			// 		Resources: v1.ResourceRequirements{},
// 			// 	},
// 			// },
// 		},
// 	}
//
// 	// specify non-best-effort assembly
// 	nonBestEffortAssembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Containers: []v1.Container{
// 			// 	{
// 			// 		Name:            "container",
// 			// 		Image:           "image",
// 			// 		ImagePullPolicy: "Always",
// 			// 		// at least one requirement -> burstable assembly
// 			// 		Resources: v1.ResourceRequirements{
// 			// 			Requests: makeAllocatableResources(100, 100, 100, 100, 0, 0),
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
//
// 	// specify a node with no memory pressure condition on
// 	noMemoryPressureNode := &v1.Node{
// 		Status: v1.NodeStatus{
// 			Conditions: []v1.NodeCondition{
// 				{
// 					Type:   "Ready",
// 					Status: "True",
// 				},
// 			},
// 		},
// 	}
//
// 	// specify a node with memory pressure condition on
// 	memoryPressureNode := &v1.Node{
// 		Status: v1.NodeStatus{
// 			Conditions: []v1.NodeCondition{
// 				{
// 					Type:   "MemoryPressure",
// 					Status: "True",
// 				},
// 			},
// 		},
// 	}
//
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		fits     bool
// 		name     string
// 	}{
// 		{
// 			assembly:      bestEffortAssembly,
// 			nodeInfo: makeEmptyNodeInfo(noMemoryPressureNode),
// 			fits:     true,
// 			name:     "best-effort assembly schedulable on node without memory pressure condition on",
// 		},
// 		{
// 			assembly:      bestEffortAssembly,
// 			nodeInfo: makeEmptyNodeInfo(memoryPressureNode),
// 			fits:     false,
// 			name:     "best-effort assembly not schedulable on node with memory pressure condition on",
// 		},
// 		{
// 			assembly:      nonBestEffortAssembly,
// 			nodeInfo: makeEmptyNodeInfo(memoryPressureNode),
// 			fits:     true,
// 			name:     "non best-effort assembly schedulable on node with memory pressure condition on",
// 		},
// 		{
// 			assembly:      nonBestEffortAssembly,
// 			nodeInfo: makeEmptyNodeInfo(noMemoryPressureNode),
// 			fits:     true,
// 			name:     "non best-effort assembly schedulable on node without memory pressure condition on",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrNodeUnderMemoryPressure}
//
// 	for _, test := range tests {
// 		fits, reasons, err := CheckNodeMemoryPressurePredicate(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.name, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.name, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected %v got %v", test.name, test.fits, fits)
// 		}
// 	}
// }
//
// func TestAssemblySchedulesOnNodeWithDiskPressureCondition(t *testing.T) {
// 	assembly := &v1.Assembly{
// 		Spec: v1.AssemblySpec{
// 			// Containers: []v1.Container{
// 			// 	{
// 			// 		Name:            "container",
// 			// 		Image:           "image",
// 			// 		ImagePullPolicy: "Always",
// 			// 	},
// 			// },
// 		},
// 	}
//
// 	// specify a node with no disk pressure condition on
// 	noPressureNode := &v1.Node{
// 		Status: v1.NodeStatus{
// 			Conditions: []v1.NodeCondition{
// 				{
// 					Type:   "Ready",
// 					Status: "True",
// 				},
// 			},
// 		},
// 	}
//
// 	// specify a node with pressure condition on
// 	pressureNode := &v1.Node{
// 		Status: v1.NodeStatus{
// 			Conditions: []v1.NodeCondition{
// 				{
// 					Type:   "DiskPressure",
// 					Status: "True",
// 				},
// 			},
// 		},
// 	}
//
// 	tests := []struct {
// 		assembly      *v1.Assembly
// 		nodeInfo *schedulercache.NodeInfo
// 		fits     bool
// 		name     string
// 	}{
// 		{
// 			assembly:      assembly,
// 			nodeInfo: makeEmptyNodeInfo(noPressureNode),
// 			fits:     true,
// 			name:     "assembly schedulable on node without pressure condition on",
// 		},
// 		{
// 			assembly:      assembly,
// 			nodeInfo: makeEmptyNodeInfo(pressureNode),
// 			fits:     false,
// 			name:     "assembly not schedulable on node with pressure condition on",
// 		},
// 	}
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrNodeUnderDiskPressure}
//
// 	for _, test := range tests {
// 		fits, reasons, err := CheckNodeDiskPressurePredicate(test.assembly, PredicateMetadata(test.assembly, nil), test.nodeInfo)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.name, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.name, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.fits {
// 			t.Errorf("%s: expected %v got %v", test.name, test.fits, fits)
// 		}
// 	}
// }
//
// func createAssemblyWithVolume(assembly, pv, pvc string) *v1.Assembly {
// 	return &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{Name: assembly, Namespace: "default"},
// 		Spec: v1.AssemblySpec{
// 			// Volumes: []v1.Volume{
// 			// 	{
// 			// 		Name: pv,
// 			// 		VolumeSource: v1.VolumeSource{
// 			// 			PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
// 			// 				ClaimName: pvc,
// 			// 			},
// 			// 		},
// 			// 	},
// 			// },
// 		},
// 	}
// }
//
// func TestVolumeZonePredicate(t *testing.T) {
// 	pvInfo := FakePersistentVolumeInfo{
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "Vol_1", Labels: map[string]string{nodeletapis.LabelZoneFailureDomain: "zone_1"}},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "Vol_2", Labels: map[string]string{nodeletapis.LabelZoneRegion: "zone_2", "uselessLabel": "none"}},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "Vol_3", Labels: map[string]string{nodeletapis.LabelZoneRegion: "zone_3"}},
// 		},
// 	}
//
// 	pvcInfo := FakePersistentVolumeClaimInfo{
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "PVC_1", Namespace: "default"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "Vol_1"},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "PVC_2", Namespace: "default"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "Vol_2"},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "PVC_3", Namespace: "default"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "Vol_3"},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "PVC_4", Namespace: "default"},
// 			Spec:       v1.PersistentVolumeClaimSpec{VolumeName: "Vol_not_exist"},
// 		},
// 	}
//
// 	tests := []struct {
// 		Name string
// 		Assembly  *v1.Assembly
// 		Fits bool
// 		Node *v1.Node
// 	}{
// 		{
// 			Name: "assembly without volume",
// 			Assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{Name: "assembly_1", Namespace: "default"},
// 			},
// 			Node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name:   "host1",
// 					Labels: map[string]string{nodeletapis.LabelZoneFailureDomain: "zone_1"},
// 				},
// 			},
// 			Fits: true,
// 		},
// 		{
// 			Name: "node without labels",
// 			Assembly:  createAssemblyWithVolume("assembly_1", "vol_1", "PVC_1"),
// 			Node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: "host1",
// 				},
// 			},
// 			Fits: true,
// 		},
// 		{
// 			Name: "label zone failure domain matched",
// 			Assembly:  createAssemblyWithVolume("assembly_1", "vol_1", "PVC_1"),
// 			Node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name:   "host1",
// 					Labels: map[string]string{nodeletapis.LabelZoneFailureDomain: "zone_1", "uselessLabel": "none"},
// 				},
// 			},
// 			Fits: true,
// 		},
// 		{
// 			Name: "label zone region matched",
// 			Assembly:  createAssemblyWithVolume("assembly_1", "vol_1", "PVC_2"),
// 			Node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name:   "host1",
// 					Labels: map[string]string{nodeletapis.LabelZoneRegion: "zone_2", "uselessLabel": "none"},
// 				},
// 			},
// 			Fits: true,
// 		},
// 		{
// 			Name: "label zone region failed match",
// 			Assembly:  createAssemblyWithVolume("assembly_1", "vol_1", "PVC_2"),
// 			Node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name:   "host1",
// 					Labels: map[string]string{nodeletapis.LabelZoneRegion: "no_zone_2", "uselessLabel": "none"},
// 				},
// 			},
// 			Fits: false,
// 		},
// 		{
// 			Name: "label zone failure domain failed match",
// 			Assembly:  createAssemblyWithVolume("assembly_1", "vol_1", "PVC_1"),
// 			Node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name:   "host1",
// 					Labels: map[string]string{nodeletapis.LabelZoneFailureDomain: "no_zone_1", "uselessLabel": "none"},
// 				},
// 			},
// 			Fits: false,
// 		},
// 	}
//
// 	expectedFailureReasons := []algorithm.PredicateFailureReason{ErrVolumeZoneConflict}
//
// 	for _, test := range tests {
// 		fit := NewVolumeZonePredicate(pvInfo, pvcInfo)
// 		node := &schedulercache.NodeInfo{}
// 		node.SetNode(test.Node)
//
// 		fits, reasons, err := fit(test.Assembly, nil, node)
// 		if err != nil {
// 			t.Errorf("%s: unexpected error: %v", test.Name, err)
// 		}
// 		if !fits && !reflect.DeepEqual(reasons, expectedFailureReasons) {
// 			t.Errorf("%s: unexpected failure reasons: %v, want: %v", test.Name, reasons, expectedFailureReasons)
// 		}
// 		if fits != test.Fits {
// 			t.Errorf("%s: expected %v got %v", test.Name, test.Fits, fits)
// 		}
//
// 	}
// }
