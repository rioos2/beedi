/*
Copyright 2014 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package priorities
//
// import (
// 	"reflect"
// 	"sort"
// 	"testing"
//
// 	apps "k8s.io/api/apps/v1beta1"
// 	"k8s.io/api/core/v1"
// 	extensions "k8s.io/api/extensions/v1beta1"
// 	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
// 	kubeletapis "gitlab.com/rioos/beedi/pkg/kubelet/apis"
// 	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// 	schedulertesting "gitlab.com/rioos/beedi/plugin/pkg/scheduler/testing"
// )
//
// func controllerRef(kind, name, uid string) []metav1.OwnerReference {
// 	// TODO: When ControllerRef will be implemented uncomment code below.
// 	return nil
// 	//trueVar := true
// 	//return []metav1.OwnerReference{
// 	//	{Kind: kind, Name: name, UID: types.UID(uid), Controller: &trueVar},
// 	//}
// }
//
// func TestSelectorSpreadPriority(t *testing.T) {
// 	labels1 := map[string]string{
// 		"foo": "bar",
// 		"baz": "blah",
// 	}
// 	labels2 := map[string]string{
// 		"bar": "foo",
// 		"baz": "blah",
// 	}
// 	zone1Spec := v1.AssemblySpec{
// 		NodeName: "machine1",
// 	}
// 	zone2Spec := v1.AssemblySpec{
// 		NodeName: "machine2",
// 	}
// 	tests := []struct {
// 		assembly          *v1.Assembly
// 		assemblys         []*v1.Assembly
// 		nodes        []string
// 		rcs          []*v1.ReplicationController
// 		rss          []*extensions.ReplicaSet
// 		services     []*v1.Service
// 		sss          []*apps.StatefulSet
// 		expectedList schedulerapi.HostPriorityList
// 		test         string
// 	}{
// 		{
// 			assembly:          new(v1.Assembly),
// 			nodes:        []string{"machine1", "machine2"},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}},
// 			test:         "nothing scheduled",
// 		},
// 		{
// 			assembly:          &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys:         []*v1.Assembly{{Spec: zone1Spec}},
// 			nodes:        []string{"machine1", "machine2"},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}},
// 			test:         "no services",
// 		},
// 		{
// 			assembly:          &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys:         []*v1.Assembly{{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}}},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"key": "value"}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}},
// 			test:         "different services",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}},
// 			test:         "two assemblys, one service assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: metav1.NamespaceDefault}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: "ns1"}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}},
// 			test:         "five assemblys, one service assembly in no namespace",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: metav1.NamespaceDefault}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: "ns1"}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: metav1.NamespaceDefault}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}, ObjectMeta: metav1.ObjectMeta{Namespace: metav1.NamespaceDefault}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}},
// 			test:         "four assemblys, one service assembly in default namespace",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: "ns1"}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: metav1.NamespaceDefault}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: "ns2"}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: "ns1"}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}, ObjectMeta: metav1.ObjectMeta{Namespace: "ns1"}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}},
// 			test:         "five assemblys, one service assembly in specific namespace",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}},
// 			test:         "three assemblys, two service assemblys on different machines",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 5}, {Host: "machine2", Score: 0}},
// 			test:         "four assemblys, three service assemblys",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"baz": "blah"}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "service with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			},
// 			nodes:    []string{"machine1", "machine2"},
// 			rcs:      []*v1.ReplicationController{{Spec: v1.ReplicationControllerSpec{Selector: map[string]string{"foo": "bar"}}}},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"baz": "blah"}}}},
// 			// "baz=blah" matches both labels1 and labels2, and "foo=bar" matches only labels 1. This means that we assume that we want to
// 			// do spreading between all assemblys. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "service with partial assembly label matches with service and replication controller",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			},
// 			nodes:    []string{"machine1", "machine2"},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"baz": "blah"}}}},
// 			rss:      []*extensions.ReplicaSet{{Spec: extensions.ReplicaSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}}}}},
// 			// We use ReplicaSet, instead of ReplicationController. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "service with partial assembly label matches with service and replica set",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"baz": "blah"}}}},
// 			sss:          []*apps.StatefulSet{{Spec: apps.StatefulSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "service with partial assembly label matches with service and replica set",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "bar", "bar": "foo"}, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			},
// 			nodes:    []string{"machine1", "machine2"},
// 			rcs:      []*v1.ReplicationController{{Spec: v1.ReplicationControllerSpec{Selector: map[string]string{"foo": "bar"}}}},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"bar": "foo"}}}},
// 			// Taken together Service and Replication Controller should match all Assemblys, hence result should be equal to one above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "disjoined service and replication controller should be treated equally",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "bar", "bar": "foo"}, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			},
// 			nodes:    []string{"machine1", "machine2"},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"bar": "foo"}}}},
// 			rss:      []*extensions.ReplicaSet{{Spec: extensions.ReplicaSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}}}}},
// 			// We use ReplicaSet, instead of ReplicationController. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "disjoined service and replica set should be treated equally",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "bar", "bar": "foo"}, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			services:     []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"bar": "foo"}}}},
// 			sss:          []*apps.StatefulSet{{Spec: apps.StatefulSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "disjoined service and replica set should be treated equally",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			},
// 			nodes: []string{"machine1", "machine2"},
// 			rcs:   []*v1.ReplicationController{{Spec: v1.ReplicationControllerSpec{Selector: map[string]string{"foo": "bar"}}}},
// 			// Both Nodes have one assembly from the given RC, hence both get 0 score.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}},
// 			test:         "Replication controller with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			},
// 			nodes: []string{"machine1", "machine2"},
// 			rss:   []*extensions.ReplicaSet{{Spec: extensions.ReplicaSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}}}}},
// 			// We use ReplicaSet, instead of ReplicationController. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}},
// 			test:         "Replica set with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			},
// 			nodes: []string{"machine1", "machine2"},
// 			sss:   []*apps.StatefulSet{{Spec: apps.StatefulSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}}}}},
// 			// We use StatefulSet, instead of ReplicationController. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}},
// 			test:         "StatefulSet with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicationController", "name", "abc123")}},
// 			},
// 			nodes:        []string{"machine1", "machine2"},
// 			rcs:          []*v1.ReplicationController{{Spec: v1.ReplicationControllerSpec{Selector: map[string]string{"baz": "blah"}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "Another replication controller with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("ReplicaSet", "name", "abc123")}},
// 			},
// 			nodes: []string{"machine1", "machine2"},
// 			rss:   []*extensions.ReplicaSet{{Spec: extensions.ReplicaSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"baz": "blah"}}}}},
// 			// We use ReplicaSet, instead of ReplicationController. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "Another replication set with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, OwnerReferences: controllerRef("StatefulSet", "name", "abc123")}},
// 			},
// 			nodes: []string{"machine1", "machine2"},
// 			sss:   []*apps.StatefulSet{{Spec: apps.StatefulSetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"baz": "blah"}}}}},
// 			// We use StatefulSet, instead of ReplicationController. The result should be exactly as above.
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 5}},
// 			test:         "Another stateful set with partial assembly label matches",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(test.assemblys, nil)
// 		selectorSpread := SelectorSpread{
// 			serviceLister:     schedulertesting.FakeServiceLister(test.services),
// 			controllerLister:  schedulertesting.FakeControllerLister(test.rcs),
// 			replicaSetLister:  schedulertesting.FakeReplicaSetLister(test.rss),
// 			statefulSetLister: schedulertesting.FakeStatefulSetLister(test.sss),
// 		}
// 		list, err := selectorSpread.CalculateSpreadPriority(test.assembly, nodeNameToInfo, makeNodeList(test.nodes))
// 		if err != nil {
// 			t.Errorf("unexpected error: %v", err)
// 		}
// 		if !reflect.DeepEqual(test.expectedList, list) {
// 			t.Errorf("%s: expected %#v, got %#v", test.test, test.expectedList, list)
// 		}
// 	}
// }
//
// func buildAssembly(nodeName string, labels map[string]string, ownerRefs []metav1.OwnerReference) *v1.Assembly {
// 	return &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{Labels: labels, OwnerReferences: ownerRefs},
// 		Spec:       v1.AssemblySpec{NodeName: nodeName},
// 	}
// }
//
// func TestZoneSelectorSpreadPriority(t *testing.T) {
// 	labels1 := map[string]string{
// 		"label1": "l1",
// 		"baz":    "blah",
// 	}
// 	labels2 := map[string]string{
// 		"label2": "l2",
// 		"baz":    "blah",
// 	}
//
// 	const nodeMachine1Zone1 = "machine1.zone1"
// 	const nodeMachine1Zone2 = "machine1.zone2"
// 	const nodeMachine2Zone2 = "machine2.zone2"
// 	const nodeMachine1Zone3 = "machine1.zone3"
// 	const nodeMachine2Zone3 = "machine2.zone3"
// 	const nodeMachine3Zone3 = "machine3.zone3"
//
// 	buildNodeLabels := func(failureDomain string) map[string]string {
// 		labels := map[string]string{
// 			kubeletapis.LabelZoneFailureDomain: failureDomain,
// 		}
// 		return labels
// 	}
// 	labeledNodes := map[string]map[string]string{
// 		nodeMachine1Zone1: buildNodeLabels("zone1"),
// 		nodeMachine1Zone2: buildNodeLabels("zone2"),
// 		nodeMachine2Zone2: buildNodeLabels("zone2"),
// 		nodeMachine1Zone3: buildNodeLabels("zone3"),
// 		nodeMachine2Zone3: buildNodeLabels("zone3"),
// 		nodeMachine3Zone3: buildNodeLabels("zone3"),
// 	}
//
// 	tests := []struct {
// 		assembly          *v1.Assembly
// 		assemblys         []*v1.Assembly
// 		nodes        []string
// 		rcs          []*v1.ReplicationController
// 		rss          []*extensions.ReplicaSet
// 		services     []*v1.Service
// 		sss          []*apps.StatefulSet
// 		expectedList schedulerapi.HostPriorityList
// 		test         string
// 	}{
// 		{
// 			assembly: new(v1.Assembly),
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 10},
// 				{Host: nodeMachine1Zone2, Score: 10},
// 				{Host: nodeMachine2Zone2, Score: 10},
// 				{Host: nodeMachine1Zone3, Score: 10},
// 				{Host: nodeMachine2Zone3, Score: 10},
// 				{Host: nodeMachine3Zone3, Score: 10},
// 			},
// 			test: "nothing scheduled",
// 		},
// 		{
// 			assembly:  buildAssembly("", labels1, nil),
// 			assemblys: []*v1.Assembly{buildAssembly(nodeMachine1Zone1, nil, nil)},
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 10},
// 				{Host: nodeMachine1Zone2, Score: 10},
// 				{Host: nodeMachine2Zone2, Score: 10},
// 				{Host: nodeMachine1Zone3, Score: 10},
// 				{Host: nodeMachine2Zone3, Score: 10},
// 				{Host: nodeMachine3Zone3, Score: 10},
// 			},
// 			test: "no services",
// 		},
// 		{
// 			assembly:      buildAssembly("", labels1, nil),
// 			assemblys:     []*v1.Assembly{buildAssembly(nodeMachine1Zone1, labels2, nil)},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"key": "value"}}}},
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 10},
// 				{Host: nodeMachine1Zone2, Score: 10},
// 				{Host: nodeMachine2Zone2, Score: 10},
// 				{Host: nodeMachine1Zone3, Score: 10},
// 				{Host: nodeMachine2Zone3, Score: 10},
// 				{Host: nodeMachine3Zone3, Score: 10},
// 			},
// 			test: "different services",
// 		},
// 		{
// 			assembly: buildAssembly("", labels1, nil),
// 			assemblys: []*v1.Assembly{
// 				buildAssembly(nodeMachine1Zone1, labels2, nil),
// 				buildAssembly(nodeMachine1Zone2, labels1, nil),
// 			},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 10},
// 				{Host: nodeMachine1Zone2, Score: 0}, // Already have assembly on machine
// 				{Host: nodeMachine2Zone2, Score: 3}, // Already have assembly in zone
// 				{Host: nodeMachine1Zone3, Score: 10},
// 				{Host: nodeMachine2Zone3, Score: 10},
// 				{Host: nodeMachine3Zone3, Score: 10},
// 			},
// 			test: "two assemblys, 1 matching (in z2)",
// 		},
// 		{
// 			assembly: buildAssembly("", labels1, nil),
// 			assemblys: []*v1.Assembly{
// 				buildAssembly(nodeMachine1Zone1, labels2, nil),
// 				buildAssembly(nodeMachine1Zone2, labels1, nil),
// 				buildAssembly(nodeMachine2Zone2, labels1, nil),
// 				buildAssembly(nodeMachine1Zone3, labels2, nil),
// 				buildAssembly(nodeMachine2Zone3, labels1, nil),
// 			},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 10},
// 				{Host: nodeMachine1Zone2, Score: 0}, // Assembly on node
// 				{Host: nodeMachine2Zone2, Score: 0}, // Assembly on node
// 				{Host: nodeMachine1Zone3, Score: 6}, // Assembly in zone
// 				{Host: nodeMachine2Zone3, Score: 3}, // Assembly on node
// 				{Host: nodeMachine3Zone3, Score: 6}, // Assembly in zone
// 			},
// 			test: "five assemblys, 3 matching (z2=2, z3=1)",
// 		},
// 		{
// 			assembly: buildAssembly("", labels1, nil),
// 			assemblys: []*v1.Assembly{
// 				buildAssembly(nodeMachine1Zone1, labels1, nil),
// 				buildAssembly(nodeMachine1Zone2, labels1, nil),
// 				buildAssembly(nodeMachine2Zone2, labels2, nil),
// 				buildAssembly(nodeMachine1Zone3, labels1, nil),
// 			},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 0}, // Assembly on node
// 				{Host: nodeMachine1Zone2, Score: 0}, // Assembly on node
// 				{Host: nodeMachine2Zone2, Score: 3}, // Assembly in zone
// 				{Host: nodeMachine1Zone3, Score: 0}, // Assembly on node
// 				{Host: nodeMachine2Zone3, Score: 3}, // Assembly in zone
// 				{Host: nodeMachine3Zone3, Score: 3}, // Assembly in zone
// 			},
// 			test: "four assemblys, 3 matching (z1=1, z2=1, z3=1)",
// 		},
// 		{
// 			assembly: buildAssembly("", labels1, nil),
// 			assemblys: []*v1.Assembly{
// 				buildAssembly(nodeMachine1Zone1, labels1, nil),
// 				buildAssembly(nodeMachine1Zone2, labels1, nil),
// 				buildAssembly(nodeMachine1Zone3, labels1, nil),
// 				buildAssembly(nodeMachine2Zone2, labels2, nil),
// 			},
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{
// 				{Host: nodeMachine1Zone1, Score: 0}, // Assembly on node
// 				{Host: nodeMachine1Zone2, Score: 0}, // Assembly on node
// 				{Host: nodeMachine2Zone2, Score: 3}, // Assembly in zone
// 				{Host: nodeMachine1Zone3, Score: 0}, // Assembly on node
// 				{Host: nodeMachine2Zone3, Score: 3}, // Assembly in zone
// 				{Host: nodeMachine3Zone3, Score: 3}, // Assembly in zone
// 			},
// 			test: "four assemblys, 3 matching (z1=1, z2=1, z3=1)",
// 		},
// 		{
// 			assembly: buildAssembly("", labels1, controllerRef("ReplicationController", "name", "abc123")),
// 			assemblys: []*v1.Assembly{
// 				buildAssembly(nodeMachine1Zone3, labels1, controllerRef("ReplicationController", "name", "abc123")),
// 				buildAssembly(nodeMachine1Zone2, labels1, controllerRef("ReplicationController", "name", "abc123")),
// 				buildAssembly(nodeMachine1Zone3, labels1, controllerRef("ReplicationController", "name", "abc123")),
// 			},
// 			rcs: []*v1.ReplicationController{{Spec: v1.ReplicationControllerSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{
// 				// Note that because we put two assemblys on the same node (nodeMachine1Zone3),
// 				// the values here are questionable for zone2, in particular for nodeMachine1Zone2.
// 				// However they kind of make sense; zone1 is still most-highly favored.
// 				// zone3 is in general least favored, and m1.z3 particularly low priority.
// 				// We would probably prefer to see a bigger gap between putting a second
// 				// assembly on m1.z2 and putting a assembly on m2.z2, but the ordering is correct.
// 				// This is also consistent with what we have already.
// 				{Host: nodeMachine1Zone1, Score: 10}, // No assemblys in zone
// 				{Host: nodeMachine1Zone2, Score: 5},  // Assembly on node
// 				{Host: nodeMachine2Zone2, Score: 6},  // Assembly in zone
// 				{Host: nodeMachine1Zone3, Score: 0},  // Two assemblys on node
// 				{Host: nodeMachine2Zone3, Score: 3},  // Assembly in zone
// 				{Host: nodeMachine3Zone3, Score: 3},  // Assembly in zone
// 			},
// 			test: "Replication controller spreading (z1=0, z2=1, z3=2)",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(test.assemblys, nil)
// 		selectorSpread := SelectorSpread{
// 			serviceLister:     schedulertesting.FakeServiceLister(test.services),
// 			controllerLister:  schedulertesting.FakeControllerLister(test.rcs),
// 			replicaSetLister:  schedulertesting.FakeReplicaSetLister(test.rss),
// 			statefulSetLister: schedulertesting.FakeStatefulSetLister(test.sss),
// 		}
// 		list, err := selectorSpread.CalculateSpreadPriority(test.assembly, nodeNameToInfo, makeLabeledNodeList(labeledNodes))
// 		if err != nil {
// 			t.Errorf("unexpected error: %v", err)
// 		}
// 		// sort the two lists to avoid failures on account of different ordering
// 		sort.Sort(test.expectedList)
// 		sort.Sort(list)
// 		if !reflect.DeepEqual(test.expectedList, list) {
// 			t.Errorf("%s: expected %#v, got %#v", test.test, test.expectedList, list)
// 		}
// 	}
// }
//
// func TestZoneSpreadPriority(t *testing.T) {
// 	labels1 := map[string]string{
// 		"foo": "bar",
// 		"baz": "blah",
// 	}
// 	labels2 := map[string]string{
// 		"bar": "foo",
// 		"baz": "blah",
// 	}
// 	zone1 := map[string]string{
// 		"zone": "zone1",
// 	}
// 	zone2 := map[string]string{
// 		"zone": "zone2",
// 	}
// 	nozone := map[string]string{
// 		"name": "value",
// 	}
// 	zone0Spec := v1.AssemblySpec{
// 		NodeName: "machine01",
// 	}
// 	zone1Spec := v1.AssemblySpec{
// 		NodeName: "machine11",
// 	}
// 	zone2Spec := v1.AssemblySpec{
// 		NodeName: "machine21",
// 	}
// 	labeledNodes := map[string]map[string]string{
// 		"machine01": nozone, "machine02": nozone,
// 		"machine11": zone1, "machine12": zone1,
// 		"machine21": zone2, "machine22": zone2,
// 	}
// 	tests := []struct {
// 		assembly          *v1.Assembly
// 		assemblys         []*v1.Assembly
// 		nodes        map[string]map[string]string
// 		services     []*v1.Service
// 		expectedList schedulerapi.HostPriorityList
// 		test         string
// 	}{
// 		{
// 			assembly:   new(v1.Assembly),
// 			nodes: labeledNodes,
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 10}, {Host: "machine12", Score: 10},
// 				{Host: "machine21", Score: 10}, {Host: "machine22", Score: 10},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "nothing scheduled",
// 		},
// 		{
// 			assembly:   &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys:  []*v1.Assembly{{Spec: zone1Spec}},
// 			nodes: labeledNodes,
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 10}, {Host: "machine12", Score: 10},
// 				{Host: "machine21", Score: 10}, {Host: "machine22", Score: 10},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "no services",
// 		},
// 		{
// 			assembly:      &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys:     []*v1.Assembly{{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}}},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"key": "value"}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 10}, {Host: "machine12", Score: 10},
// 				{Host: "machine21", Score: 10}, {Host: "machine22", Score: 10},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "different services",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone0Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 10}, {Host: "machine12", Score: 10},
// 				{Host: "machine21", Score: 0}, {Host: "machine22", Score: 0},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "three assemblys, one service assembly",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 5}, {Host: "machine12", Score: 5},
// 				{Host: "machine21", Score: 5}, {Host: "machine22", Score: 5},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "three assemblys, two service assemblys on different machines",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: metav1.NamespaceDefault}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: metav1.NamespaceDefault}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1, Namespace: "ns1"}},
// 			},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}, ObjectMeta: metav1.ObjectMeta{Namespace: metav1.NamespaceDefault}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 0}, {Host: "machine12", Score: 0},
// 				{Host: "machine21", Score: 10}, {Host: "machine22", Score: 10},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "three service label match assemblys in different namespaces",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 6}, {Host: "machine12", Score: 6},
// 				{Host: "machine21", Score: 3}, {Host: "machine22", Score: 3},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "four assemblys, three service assemblys",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels2}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: map[string]string{"baz": "blah"}}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 3}, {Host: "machine12", Score: 3},
// 				{Host: "machine21", Score: 6}, {Host: "machine22", Score: 6},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "service with partial assembly label matches",
// 		},
// 		{
// 			assembly: &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: zone0Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone1Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 				{Spec: zone2Spec, ObjectMeta: metav1.ObjectMeta{Labels: labels1}},
// 			},
// 			nodes:    labeledNodes,
// 			services: []*v1.Service{{Spec: v1.ServiceSpec{Selector: labels1}}},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine11", Score: 7}, {Host: "machine12", Score: 7},
// 				{Host: "machine21", Score: 5}, {Host: "machine22", Score: 5},
// 				{Host: "machine01", Score: 0}, {Host: "machine02", Score: 0}},
// 			test: "service assembly on non-zoned node",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(test.assemblys, nil)
// 		zoneSpread := ServiceAntiAffinity{assemblyLister: schedulertesting.FakeAssemblyLister(test.assemblys), serviceLister: schedulertesting.FakeServiceLister(test.services), label: "zone"}
// 		list, err := zoneSpread.CalculateAntiAffinityPriority(test.assembly, nodeNameToInfo, makeLabeledNodeList(test.nodes))
// 		if err != nil {
// 			t.Errorf("unexpected error: %v", err)
// 		}
// 		// sort the two lists to avoid failures on account of different ordering
// 		sort.Sort(test.expectedList)
// 		sort.Sort(list)
// 		if !reflect.DeepEqual(test.expectedList, list) {
// 			t.Errorf("%s: expected %#v, got %#v", test.test, test.expectedList, list)
// 		}
// 	}
// }
//
// func TestGetNodeClassificationByLabels(t *testing.T) {
// 	const machine01 = "machine01"
// 	const machine02 = "machine02"
// 	const zoneA = "zoneA"
// 	zone1 := map[string]string{
// 		"zone": zoneA,
// 	}
// 	labeledNodes := map[string]map[string]string{
// 		machine01: zone1,
// 	}
// 	expectedNonLabeledNodes := []string{machine02}
// 	serviceAffinity := ServiceAntiAffinity{label: "zone"}
// 	newLabeledNodes, noNonLabeledNodes := serviceAffinity.getNodeClassificationByLabels(makeLabeledNodeList(labeledNodes))
// 	noLabeledNodes, newnonLabeledNodes := serviceAffinity.getNodeClassificationByLabels(makeNodeList(expectedNonLabeledNodes))
// 	label, _ := newLabeledNodes[machine01]
// 	if label != zoneA && len(noNonLabeledNodes) != 0 {
// 		t.Errorf("Expected only labeled node with label zoneA and no noNonLabeledNodes")
// 	}
// 	if len(noLabeledNodes) != 0 && newnonLabeledNodes[0] != machine02 {
// 		t.Errorf("Expected only non labled nodes")
// 	}
// }
//
// func makeLabeledNodeList(nodeMap map[string]map[string]string) []*v1.Node {
// 	nodes := make([]*v1.Node, 0, len(nodeMap))
// 	for nodeName, labels := range nodeMap {
// 		nodes = append(nodes, &v1.Node{ObjectMeta: metav1.ObjectMeta{Name: nodeName, Labels: labels}})
// 	}
// 	return nodes
// }
//
// func makeNodeList(nodeNames []string) []*v1.Node {
// 	nodes := make([]*v1.Node, 0, len(nodeNames))
// 	for _, nodeName := range nodeNames {
// 		nodes = append(nodes, &v1.Node{ObjectMeta: metav1.ObjectMeta{Name: nodeName}})
// 	}
// 	return nodes
// }
