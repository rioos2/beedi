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

package schedulercache
//
// import (
// 	"fmt"
// 	"reflect"
// 	"testing"
// 	"time"
//
// 	"k8s.io/api/core/v1"
// 	"k8s.io/apimachinery/pkg/api/resource"
// 	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
// 	"k8s.io/apimachinery/pkg/labels"
// 	priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
// 	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
// )
//
// func deepEqualWithoutGeneration(t *testing.T, testcase int, actual, expected *NodeInfo) {
// 	// Ignore generation field.
// 	if actual != nil {
// 		actual.generation = 0
// 	}
// 	if !reflect.DeepEqual(actual, expected) {
// 		t.Errorf("#%d: node info get=%s, want=%s", testcase, actual, expected)
// 	}
// }
//
// // TestAssumeAssemblyScheduled tests that after a assembly is assumed, its information is aggregated
// // on node level.
// func TestAssumeAssemblyScheduled(t *testing.T) {
// 	nodeName := "node"
// 	testAssemblys := []*v1.Assembly{
// 		makeBaseAssembly(nodeName, "test", "100m", "500", []v1.ContainerPort{{HostPort: 80}}),
// 		makeBaseAssembly(nodeName, "test-1", "100m", "500", []v1.ContainerPort{{HostPort: 80}}),
// 		makeBaseAssembly(nodeName, "test-2", "200m", "1Ki", []v1.ContainerPort{{HostPort: 8080}}),
// 		makeBaseAssembly(nodeName, "test-nonzero", "", "", []v1.ContainerPort{{HostPort: 80}}),
// 	}
//
// 	tests := []struct {
// 		assemblys []*v1.Assembly
//
// 		wNodeInfo *NodeInfo
// 	}{{
// 		assemblys: []*v1.Assembly{testAssemblys[0]},
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[0]},
// 			usedPorts:           map[int]bool{80: true},
// 		},
// 	}, {
// 		assemblys: []*v1.Assembly{testAssemblys[1], testAssemblys[2]},
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 300,
// 				Memory:   1524,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 300,
// 				Memory:   1524,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[1], testAssemblys[2]},
// 			usedPorts:           map[int]bool{80: true, 8080: true},
// 		},
// 	}, { // test non-zero request
// 		assemblys: []*v1.Assembly{testAssemblys[3]},
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 0,
// 				Memory:   0,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: priorityutil.DefaultMilliCpuRequest,
// 				Memory:   priorityutil.DefaultMemoryRequest,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[3]},
// 			usedPorts:           map[int]bool{80: true},
// 		},
// 	}}
//
// 	for i, tt := range tests {
// 		cache := newSchedulerCache(time.Second, time.Second, nil)
// 		for _, assembly := range tt.assemblys {
// 			if err := cache.AssumeAssembly(assembly); err != nil {
// 				t.Fatalf("AssumeAssembly failed: %v", err)
// 			}
// 		}
// 		n := cache.nodes[nodeName]
// 		deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo)
//
// 		for _, assembly := range tt.assemblys {
// 			if err := cache.ForgetAssembly(assembly); err != nil {
// 				t.Fatalf("ForgetAssembly failed: %v", err)
// 			}
// 		}
// 		if cache.nodes[nodeName] != nil {
// 			t.Errorf("NodeInfo should be cleaned for %s", nodeName)
// 		}
// 	}
// }
//
// type testExpireAssemblyStruct struct {
// 	assembly         *v1.Assembly
// 	assumedTime time.Time
// }
//
// func assumeAndFinishBinding(cache *schedulerCache, assembly *v1.Assembly, assumedTime time.Time) error {
// 	if err := cache.AssumeAssembly(assembly); err != nil {
// 		return err
// 	}
// 	return cache.finishBinding(assembly, assumedTime)
// }
//
// // TestExpireAssembly tests that assumed assemblys will be removed if expired.
// // The removal will be reflected in node info.
// func TestExpireAssembly(t *testing.T) {
// 	nodeName := "node"
// 	testAssemblys := []*v1.Assembly{
// 		makeBaseAssembly(nodeName, "test-1", "100m", "500", []v1.ContainerPort{{HostPort: 80}}),
// 		makeBaseAssembly(nodeName, "test-2", "200m", "1Ki", []v1.ContainerPort{{HostPort: 8080}}),
// 	}
// 	now := time.Now()
// 	ttl := 10 * time.Second
// 	tests := []struct {
// 		assemblys        []*testExpireAssemblyStruct
// 		cleanupTime time.Time
//
// 		wNodeInfo *NodeInfo
// 	}{{ // assumed assembly would expires
// 		assemblys: []*testExpireAssemblyStruct{
// 			{assembly: testAssemblys[0], assumedTime: now},
// 		},
// 		cleanupTime: now.Add(2 * ttl),
// 		wNodeInfo:   nil,
// 	}, { // first one would expire, second one would not.
// 		assemblys: []*testExpireAssemblyStruct{
// 			{assembly: testAssemblys[0], assumedTime: now},
// 			{assembly: testAssemblys[1], assumedTime: now.Add(3 * ttl / 2)},
// 		},
// 		cleanupTime: now.Add(2 * ttl),
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 200,
// 				Memory:   1024,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 200,
// 				Memory:   1024,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[1]},
// 			usedPorts:           map[int]bool{80: false, 8080: true},
// 		},
// 	}}
//
// 	for i, tt := range tests {
// 		cache := newSchedulerCache(ttl, time.Second, nil)
//
// 		for _, assembly := range tt.assemblys {
// 			if err := assumeAndFinishBinding(cache, assembly.assembly, assembly.assumedTime); err != nil {
// 				t.Fatalf("assumeAssembly failed: %v", err)
// 			}
// 		}
// 		// assemblys that have assumedTime + ttl < cleanupTime will get expired and removed
// 		cache.cleanupAssumedAssemblys(tt.cleanupTime)
// 		n := cache.nodes[nodeName]
// 		deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo)
// 	}
// }
//
// // TestAddAssemblyWillConfirm tests that a assembly being Add()ed will be confirmed if assumed.
// // The assembly info should still exist after manually expiring unconfirmed assemblys.
// func TestAddAssemblyWillConfirm(t *testing.T) {
// 	nodeName := "node"
// 	now := time.Now()
// 	ttl := 10 * time.Second
//
// 	testAssemblys := []*v1.Assembly{
// 		makeBaseAssembly(nodeName, "test-1", "100m", "500", []v1.ContainerPort{{HostPort: 80}}),
// 		makeBaseAssembly(nodeName, "test-2", "200m", "1Ki", []v1.ContainerPort{{HostPort: 8080}}),
// 	}
// 	tests := []struct {
// 		assemblysToAssume []*v1.Assembly
// 		assemblysToAdd    []*v1.Assembly
//
// 		wNodeInfo *NodeInfo
// 	}{{ // two assembly were assumed at same time. But first one is called Add() and gets confirmed.
// 		assemblysToAssume: []*v1.Assembly{testAssemblys[0], testAssemblys[1]},
// 		assemblysToAdd:    []*v1.Assembly{testAssemblys[0]},
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[0]},
// 			usedPorts:           map[int]bool{80: true, 8080: false},
// 		},
// 	}}
//
// 	for i, tt := range tests {
// 		cache := newSchedulerCache(ttl, time.Second, nil)
// 		for _, assemblyToAssume := range tt.assemblysToAssume {
// 			if err := assumeAndFinishBinding(cache, assemblyToAssume, now); err != nil {
// 				t.Fatalf("assumeAssembly failed: %v", err)
// 			}
// 		}
// 		for _, assemblyToAdd := range tt.assemblysToAdd {
// 			if err := cache.AddAssembly(assemblyToAdd); err != nil {
// 				t.Fatalf("AddAssembly failed: %v", err)
// 			}
// 		}
// 		cache.cleanupAssumedAssemblys(now.Add(2 * ttl))
// 		// check after expiration. confirmed assemblys shouldn't be expired.
// 		n := cache.nodes[nodeName]
// 		deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo)
// 	}
// }
//
// // TestAddAssemblyAfterExpiration tests that a assembly being Add()ed will be added back if expired.
// func TestAddAssemblyAfterExpiration(t *testing.T) {
// 	nodeName := "node"
// 	ttl := 10 * time.Second
// 	baseAssembly := makeBaseAssembly(nodeName, "test", "100m", "500", []v1.ContainerPort{{HostPort: 80}})
// 	tests := []struct {
// 		assembly *v1.Assembly
//
// 		wNodeInfo *NodeInfo
// 	}{{
// 		assembly: baseAssembly,
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{baseAssembly},
// 			usedPorts:           map[int]bool{80: true},
// 		},
// 	}}
//
// 	now := time.Now()
// 	for i, tt := range tests {
// 		cache := newSchedulerCache(ttl, time.Second, nil)
// 		if err := assumeAndFinishBinding(cache, tt.assembly, now); err != nil {
// 			t.Fatalf("assumeAssembly failed: %v", err)
// 		}
// 		cache.cleanupAssumedAssemblys(now.Add(2 * ttl))
// 		// It should be expired and removed.
// 		n := cache.nodes[nodeName]
// 		if n != nil {
// 			t.Errorf("#%d: expecting nil node info, but get=%v", i, n)
// 		}
// 		if err := cache.AddAssembly(tt.assembly); err != nil {
// 			t.Fatalf("AddAssembly failed: %v", err)
// 		}
// 		// check after expiration. confirmed assemblys shouldn't be expired.
// 		n = cache.nodes[nodeName]
// 		deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo)
// 	}
// }
//
// // TestUpdateAssembly tests that a assembly will be updated if added before.
// func TestUpdateAssembly(t *testing.T) {
// 	nodeName := "node"
// 	ttl := 10 * time.Second
// 	testAssemblys := []*v1.Assembly{
// 		makeBaseAssembly(nodeName, "test", "100m", "500", []v1.ContainerPort{{HostPort: 80}}),
// 		makeBaseAssembly(nodeName, "test", "200m", "1Ki", []v1.ContainerPort{{HostPort: 8080}}),
// 	}
// 	tests := []struct {
// 		assemblysToAssume []*v1.Assembly
// 		assemblysToAdd    []*v1.Assembly
// 		assemblysToUpdate []*v1.Assembly
//
// 		wNodeInfo []*NodeInfo
// 	}{{ // add a assembly and then update it twice
// 		assemblysToAdd:    []*v1.Assembly{testAssemblys[0]},
// 		assemblysToUpdate: []*v1.Assembly{testAssemblys[0], testAssemblys[1], testAssemblys[0]},
// 		wNodeInfo: []*NodeInfo{{
// 			requestedResource: &Resource{
// 				MilliCPU: 200,
// 				Memory:   1024,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 200,
// 				Memory:   1024,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[1]},
// 			usedPorts:           map[int]bool{8080: true},
// 		}, {
// 			requestedResource: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[0]},
// 			usedPorts:           map[int]bool{80: true},
// 		}},
// 	}}
//
// 	for _, tt := range tests {
// 		cache := newSchedulerCache(ttl, time.Second, nil)
// 		for _, assemblyToAdd := range tt.assemblysToAdd {
// 			if err := cache.AddAssembly(assemblyToAdd); err != nil {
// 				t.Fatalf("AddAssembly failed: %v", err)
// 			}
// 		}
//
// 		for i := range tt.assemblysToUpdate {
// 			if i == 0 {
// 				continue
// 			}
// 			if err := cache.UpdateAssembly(tt.assemblysToUpdate[i-1], tt.assemblysToUpdate[i]); err != nil {
// 				t.Fatalf("UpdateAssembly failed: %v", err)
// 			}
// 			// check after expiration. confirmed assemblys shouldn't be expired.
// 			n := cache.nodes[nodeName]
// 			deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo[i-1])
// 		}
// 	}
// }
//
// // TestExpireAddUpdateAssembly test the sequence that a assembly is expired, added, then updated
// func TestExpireAddUpdateAssembly(t *testing.T) {
// 	nodeName := "node"
// 	ttl := 10 * time.Second
// 	testAssemblys := []*v1.Assembly{
// 		makeBaseAssembly(nodeName, "test", "100m", "500", []v1.ContainerPort{{HostPort: 80}}),
// 		makeBaseAssembly(nodeName, "test", "200m", "1Ki", []v1.ContainerPort{{HostPort: 8080}}),
// 	}
// 	tests := []struct {
// 		assemblysToAssume []*v1.Assembly
// 		assemblysToAdd    []*v1.Assembly
// 		assemblysToUpdate []*v1.Assembly
//
// 		wNodeInfo []*NodeInfo
// 	}{{ // Assembly is assumed, expired, and added. Then it would be updated twice.
// 		assemblysToAssume: []*v1.Assembly{testAssemblys[0]},
// 		assemblysToAdd:    []*v1.Assembly{testAssemblys[0]},
// 		assemblysToUpdate: []*v1.Assembly{testAssemblys[0], testAssemblys[1], testAssemblys[0]},
// 		wNodeInfo: []*NodeInfo{{
// 			requestedResource: &Resource{
// 				MilliCPU: 200,
// 				Memory:   1024,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 200,
// 				Memory:   1024,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[1]},
// 			usedPorts:           map[int]bool{8080: true},
// 		}, {
// 			requestedResource: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{testAssemblys[0]},
// 			usedPorts:           map[int]bool{80: true},
// 		}},
// 	}}
//
// 	now := time.Now()
// 	for _, tt := range tests {
// 		cache := newSchedulerCache(ttl, time.Second, nil)
// 		for _, assemblyToAssume := range tt.assemblysToAssume {
// 			if err := assumeAndFinishBinding(cache, assemblyToAssume, now); err != nil {
// 				t.Fatalf("assumeAssembly failed: %v", err)
// 			}
// 		}
// 		cache.cleanupAssumedAssemblys(now.Add(2 * ttl))
//
// 		for _, assemblyToAdd := range tt.assemblysToAdd {
// 			if err := cache.AddAssembly(assemblyToAdd); err != nil {
// 				t.Fatalf("AddAssembly failed: %v", err)
// 			}
// 		}
//
// 		for i := range tt.assemblysToUpdate {
// 			if i == 0 {
// 				continue
// 			}
// 			if err := cache.UpdateAssembly(tt.assemblysToUpdate[i-1], tt.assemblysToUpdate[i]); err != nil {
// 				t.Fatalf("UpdateAssembly failed: %v", err)
// 			}
// 			// check after expiration. confirmed assemblys shouldn't be expired.
// 			n := cache.nodes[nodeName]
// 			deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo[i-1])
// 		}
// 	}
// }
//
// // TestRemoveAssembly tests after added assembly is removed, its information should also be subtracted.
// func TestRemoveAssembly(t *testing.T) {
// 	nodeName := "node"
// 	baseAssembly := makeBaseAssembly(nodeName, "test", "100m", "500", []v1.ContainerPort{{HostPort: 80}})
// 	tests := []struct {
// 		assembly       *v1.Assembly
// 		wNodeInfo *NodeInfo
// 	}{{
// 		assembly: baseAssembly,
// 		wNodeInfo: &NodeInfo{
// 			requestedResource: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			nonzeroRequest: &Resource{
// 				MilliCPU: 100,
// 				Memory:   500,
// 			},
// 			allocatableResource: &Resource{},
// 			assemblys:                []*v1.Assembly{baseAssembly},
// 			usedPorts:           map[int]bool{80: true},
// 		},
// 	}}
//
// 	for i, tt := range tests {
// 		cache := newSchedulerCache(time.Second, time.Second, nil)
// 		if err := cache.AddAssembly(tt.assembly); err != nil {
// 			t.Fatalf("AddAssembly failed: %v", err)
// 		}
// 		n := cache.nodes[nodeName]
// 		deepEqualWithoutGeneration(t, i, n, tt.wNodeInfo)
//
// 		if err := cache.RemoveAssembly(tt.assembly); err != nil {
// 			t.Fatalf("RemoveAssembly failed: %v", err)
// 		}
//
// 		n = cache.nodes[nodeName]
// 		if n != nil {
// 			t.Errorf("#%d: expecting assembly deleted and nil node info, get=%s", i, n)
// 		}
// 	}
// }
//
// func TestForgetAssembly(t *testing.T) {
// 	nodeName := "node"
// 	baseAssembly := makeBaseAssembly(nodeName, "test", "100m", "500", []v1.ContainerPort{{HostPort: 80}})
// 	tests := []struct {
// 		assemblys []*v1.Assembly
// 	}{{
// 		assemblys: []*v1.Assembly{baseAssembly},
// 	}}
// 	now := time.Now()
// 	ttl := 10 * time.Second
//
// 	for i, tt := range tests {
// 		cache := newSchedulerCache(ttl, time.Second, nil)
// 		for _, assembly := range tt.assemblys {
// 			if err := assumeAndFinishBinding(cache, assembly, now); err != nil {
// 				t.Fatalf("assumeAssembly failed: %v", err)
// 			}
// 		}
// 		for _, assembly := range tt.assemblys {
// 			if err := cache.ForgetAssembly(assembly); err != nil {
// 				t.Fatalf("ForgetAssembly failed: %v", err)
// 			}
// 		}
// 		cache.cleanupAssumedAssemblys(now.Add(2 * ttl))
// 		if n := cache.nodes[nodeName]; n != nil {
// 			t.Errorf("#%d: expecting assembly deleted and nil node info, get=%s", i, n)
// 		}
// 	}
// }
//
// // getResourceRequest returns the resource request of all containers in Assemblys;
// // excuding initContainers.
// func getResourceRequest(assembly *v1.Assembly) v1.ResourceList {
// 	result := &Resource{}
// 	// for _, container := range assembly.Spec.Containers {
// 	// 	result.Add(container.Resources.Requests)
// 	// }
//
// 	return result.ResourceList()
// }
//
// // buildNodeInfo creates a NodeInfo by simulating node operations in cache.
// func buildNodeInfo(node *v1.Node, assemblys []*v1.Assembly) *NodeInfo {
// 	expected := NewNodeInfo()
//
// 	// Simulate SetNode.
// 	expected.node = node
// 	expected.allocatableResource = NewResource(node.Status.Allocatable)
// 	expected.taints = node.Spec.Taints
// 	expected.generation++
//
// 	for _, assembly := range assemblys {
// 		// Simulate AddAssembly
// 		expected.assemblys = append(expected.assemblys, assembly)
// 		expected.requestedResource.Add(getResourceRequest(assembly))
// 		expected.nonzeroRequest.Add(getResourceRequest(assembly))
// 		expected.usedPorts = schedutil.GetUsedPorts(assembly)
// 		expected.generation++
// 	}
//
// 	return expected
// }
//
// // TestNodeOperators tests node operations of cache, including add, update
// // and remove.
// func TestNodeOperators(t *testing.T) {
// 	// Test datas
// 	nodeName := "test-node"
// 	cpu_1 := resource.MustParse("1000m")
// 	mem_100m := resource.MustParse("100m")
// 	// cpu_half := resource.MustParse("500m")
// 	mem_50m := resource.MustParse("50m")
// 	resourceFooName := "assembly.alpha.kubernetes.io/opaque-int-resource-foo"
// 	resourceFoo := resource.MustParse("1")
//
// 	tests := []struct {
// 		node *v1.Node
// 		assemblys []*v1.Assembly
// 	}{
// 		{
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: nodeName,
// 				},
// 				Status: v1.NodeStatus{
// 					Allocatable: v1.ResourceList{
// 						v1.ResourceCPU:                   cpu_1,
// 						v1.ResourceMemory:                mem_100m,
// 						v1.ResourceName(resourceFooName): resourceFoo,
// 					},
// 				},
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{
// 							Key:    "test-key",
// 							Value:  "test-value",
// 							Effect: v1.TaintEffectPreferNoSchedule,
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					ObjectMeta: metav1.ObjectMeta{
// 						Name: "assembly1",
// 					},
// 					NodeName: nodeName,
// 					Spec: v1.AssemblySpec{
// 						// Containers: []v1.Container{
// 						// 	{
// 						// 		Resources: v1.ResourceRequirements{
// 						// 			Requests: v1.ResourceList{
// 						// 				v1.ResourceCPU:    cpu_half,
// 						// 				v1.ResourceMemory: mem_50m,
// 						// 			},
// 						// 		},
// 						// 		Ports: []v1.ContainerPort{
// 						// 			{
// 						// 				Name:          "http",
// 						// 				HostPort:      80,
// 						// 				ContainerPort: 80,
// 						// 			},
// 						// 		},
// 						// 	},
// 						// },
// 					},
// 				},
// 			},
// 		},
// 		{
// 			node: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Name: nodeName,
// 				},
// 				Status: v1.NodeStatus{
// 					Allocatable: v1.ResourceList{
// 						v1.ResourceCPU:                   cpu_1,
// 						v1.ResourceMemory:                mem_100m,
// 						v1.ResourceName(resourceFooName): resourceFoo,
// 					},
// 				},
// 				Spec: v1.NodeSpec{
// 					Taints: []v1.Taint{
// 						{
// 							Key:    "test-key",
// 							Value:  "test-value",
// 							Effect: v1.TaintEffectPreferNoSchedule,
// 						},
// 					},
// 				},
// 			},
// 			assemblys: []*v1.Assembly{
// 				{
// 					ObjectMeta: metav1.ObjectMeta{
// 						Name: "assembly1",
// 					},
// 					NodeName: nodeName,
// 					Spec: v1.AssemblySpec{
//
// 						// Containers: []v1.Container{
// 						// 	{
// 						// 		Resources: v1.ResourceRequirements{
// 						// 			Requests: v1.ResourceList{
// 						// 				v1.ResourceCPU:    cpu_half,
// 						// 				v1.ResourceMemory: mem_50m,
// 						// 			},
// 						// 		},
// 						// 	},
// 						// },
// 					},
// 				},
// 				{
// 					ObjectMeta: metav1.ObjectMeta{
// 						Name: "assembly2",
// 					},
// 					NodeName: nodeName,
// 					Spec: v1.AssemblySpec{
// 						// Containers: []v1.Container{
// 						// 	{
// 						// 		Resources: v1.ResourceRequirements{
// 						// 			Requests: v1.ResourceList{
// 						// 				v1.ResourceCPU:    cpu_half,
// 						// 				v1.ResourceMemory: mem_50m,
// 						// 			},
// 						// 		},
// 						// 	},
// 						// },
// 					},
// 				},
// 			},
// 		},
// 	}
//
// 	for _, test := range tests {
// 		expected := buildNodeInfo(test.node, test.assemblys)
// 		node := test.node
//
// 		cache := newSchedulerCache(time.Second, time.Second, nil)
// 		cache.AddNode(node)
// 		for _, assembly := range test.assemblys {
// 			cache.AddAssembly(assembly)
// 		}
//
// 		// Case 1: the node was added into cache successfully.
// 		got, found := cache.nodes[node.Name]
// 		if !found {
// 			t.Errorf("Failed to find node %v in schedulercache.", node.Name)
// 		}
//
// 		if !reflect.DeepEqual(got, expected) {
// 			t.Errorf("Failed to add node into schedulercache:\n got: %+v \nexpected: %+v", got, expected)
// 		}
//
// 		// Case 2: dump cached nodes successfully.
// 		cachedNodes := map[string]*NodeInfo{}
// 		cache.UpdateNodeNameToInfoMap(cachedNodes)
// 		newNode, found := cachedNodes[node.Name]
// 		if !found || len(cachedNodes) != 1 {
// 			t.Errorf("failed to dump cached nodes:\n got: %v \nexpected: %v", cachedNodes, cache.nodes)
// 		}
// 		if !reflect.DeepEqual(newNode, expected) {
// 			t.Errorf("Failed to clone node:\n got: %+v, \n expected: %+v", newNode, expected)
// 		}
//
// 		// Case 3: update node attribute successfully.
// 		node.Status.Allocatable[v1.ResourceMemory] = mem_50m
// 		expected.allocatableResource.Memory = mem_50m.Value()
// 		expected.generation++
// 		cache.UpdateNode(nil, node)
// 		got, found = cache.nodes[node.Name]
// 		if !found {
// 			t.Errorf("Failed to find node %v in schedulercache after UpdateNode.", node.Name)
// 		}
//
// 		if !reflect.DeepEqual(got, expected) {
// 			t.Errorf("Failed to update node in schedulercache:\n got: %+v \nexpected: %+v", got, expected)
// 		}
//
// 		// Case 4: the node can not be removed if assemblys is not empty.
// 		cache.RemoveNode(node)
// 		if _, found := cache.nodes[node.Name]; !found {
// 			t.Errorf("The node %v should not be removed if assemblys is not empty.", node.Name)
// 		}
// 	}
// }
//
// func BenchmarkList1kNodes30kAssemblys(b *testing.B) {
// 	cache := setupCacheOf1kNodes30kAssemblys(b)
// 	b.ResetTimer()
// 	for n := 0; n < b.N; n++ {
// 		cache.List(labels.Everything())
// 	}
// }
//
// func BenchmarkExpire100Assemblys(b *testing.B) {
// 	benchmarkExpire(b, 100)
// }
//
// func BenchmarkExpire1kAssemblys(b *testing.B) {
// 	benchmarkExpire(b, 1000)
// }
//
// func BenchmarkExpire10kAssemblys(b *testing.B) {
// 	benchmarkExpire(b, 10000)
// }
//
// func benchmarkExpire(b *testing.B, assemblyNum int) {
// 	now := time.Now()
// 	for n := 0; n < b.N; n++ {
// 		b.StopTimer()
// 		cache := setupCacheWithAssumedAssemblys(b, assemblyNum, now)
// 		b.StartTimer()
// 		cache.cleanupAssumedAssemblys(now.Add(2 * time.Second))
// 	}
// }
//
// func makeBaseAssembly(nodeName, objName, cpu, mem string, ports []v1.ContainerPort) *v1.Assembly {
// 	// req := v1.ResourceList{}
// 	if cpu != "" {
// 		req = v1.ResourceList{
// 			v1.ResourceCPU:    resource.MustParse(cpu),
// 			v1.ResourceMemory: resource.MustParse(mem),
// 		}
// 	}
// 	return &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{
// 			Namespace: "node_info_cache_test",
// 			Name:      objName,
// 		},
// 		NodeName: nodeName,
// 		Spec: v1.AssemblySpec{
// 			// Containers: []v1.Container{{
// 			// 	Resources: v1.ResourceRequirements{
// 			// 		Requests: req,
// 			// 	},
// 			// 	Ports: ports,
// 			// }},
//
// 		},
// 	}
// }
//
// func setupCacheOf1kNodes30kAssemblys(b *testing.B) Cache {
// 	cache := newSchedulerCache(time.Second, time.Second, nil)
// 	for i := 0; i < 1000; i++ {
// 		nodeName := fmt.Sprintf("node-%d", i)
// 		for j := 0; j < 30; j++ {
// 			objName := fmt.Sprintf("%s-assembly-%d", nodeName, j)
// 			assembly := makeBaseAssembly(nodeName, objName, "0", "0", nil)
//
// 			if err := cache.AddAssembly(assembly); err != nil {
// 				b.Fatalf("AddAssembly failed: %v", err)
// 			}
// 		}
// 	}
// 	return cache
// }
//
// func setupCacheWithAssumedAssemblys(b *testing.B, assemblyNum int, assumedTime time.Time) *schedulerCache {
// 	cache := newSchedulerCache(time.Second, time.Second, nil)
// 	for i := 0; i < assemblyNum; i++ {
// 		nodeName := fmt.Sprintf("node-%d", i/10)
// 		objName := fmt.Sprintf("%s-assembly-%d", nodeName, i%10)
// 		assembly := makeBaseAssembly(nodeName, objName, "0", "0", nil)
//
// 		err := assumeAndFinishBinding(cache, assembly, assumedTime)
// 		if err != nil {
// 			b.Fatalf("assumeAssembly failed: %v", err)
// 		}
// 	}
// 	return cache
// }
