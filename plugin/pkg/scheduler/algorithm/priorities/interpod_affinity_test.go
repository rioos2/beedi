/*
Copyright 2016 The Kubernetes Authors.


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
// 	"fmt"
// 	"reflect"
// 	"testing"
//
// 	"k8s.io/api/core/v1"
// 	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
// 	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// 	schedulertesting "gitlab.com/rioos/beedi/plugin/pkg/scheduler/testing"
// )
//
// type FakeNodeListInfo []*v1.Node
//
// func (nodes FakeNodeListInfo) GetNodeInfo(nodeName string) (*v1.Node, error) {
// 	for _, node := range nodes {
// 		if node.Name == nodeName {
// 			return node, nil
// 		}
// 	}
// 	return nil, fmt.Errorf("Unable to find node: %s", nodeName)
// }
//
// func TestInterAssemblyAffinityPriority(t *testing.T) {
// 	labelRgChina := map[string]string{
// 		"region": "China",
// 	}
// 	labelRgIndia := map[string]string{
// 		"region": "India",
// 	}
// 	labelAzAz1 := map[string]string{
// 		"az": "az1",
// 	}
// 	labelAzAz2 := map[string]string{
// 		"az": "az2",
// 	}
// 	labelRgChinaAzAz1 := map[string]string{
// 		"region": "China",
// 		"az":     "az1",
// 	}
// 	assemblyLabelSecurityS1 := map[string]string{
// 		"security": "S1",
// 	}
// 	assemblyLabelSecurityS2 := map[string]string{
// 		"security": "S2",
// 	}
// 	// considered only preferredDuringSchedulingIgnoredDuringExecution in assembly affinity
// 	stayWithS1InRegion := &v1.Affinity{
// 		AssemblyAffinity: &v1.AssemblyAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 5,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S1"},
// 								},
// 							},
// 						},
// 						TopologyKey: "region",
// 					},
// 				},
// 			},
// 		},
// 	}
// 	stayWithS2InRegion := &v1.Affinity{
// 		AssemblyAffinity: &v1.AssemblyAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 6,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S2"},
// 								},
// 							},
// 						},
// 						TopologyKey: "region",
// 					},
// 				},
// 			},
// 		},
// 	}
// 	affinity3 := &v1.Affinity{
// 		AssemblyAffinity: &v1.AssemblyAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 8,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpNotIn,
// 									Values:   []string{"S1"},
// 								}, {
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S2"},
// 								},
// 							},
// 						},
// 						TopologyKey: "region",
// 					},
// 				}, {
// 					Weight: 2,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpExists,
// 								}, {
// 									Key:      "wrongkey",
// 									Operator: metav1.LabelSelectorOpDoesNotExist,
// 								},
// 							},
// 						},
// 						TopologyKey: "region",
// 					},
// 				},
// 			},
// 		},
// 	}
// 	hardAffinity := &v1.Affinity{
// 		AssemblyAffinity: &v1.AssemblyAffinity{
// 			RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 				{
// 					LabelSelector: &metav1.LabelSelector{
// 						MatchExpressions: []metav1.LabelSelectorRequirement{
// 							{
// 								Key:      "security",
// 								Operator: metav1.LabelSelectorOpIn,
// 								Values:   []string{"S1", "value2"},
// 							},
// 						},
// 					},
// 					TopologyKey: "region",
// 				}, {
// 					LabelSelector: &metav1.LabelSelector{
// 						MatchExpressions: []metav1.LabelSelectorRequirement{
// 							{
// 								Key:      "security",
// 								Operator: metav1.LabelSelectorOpExists,
// 							}, {
// 								Key:      "wrongkey",
// 								Operator: metav1.LabelSelectorOpDoesNotExist,
// 							},
// 						},
// 					},
// 					TopologyKey: "region",
// 				},
// 			},
// 		},
// 	}
// 	awayFromS1InAz := &v1.Affinity{
// 		AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 5,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S1"},
// 								},
// 							},
// 						},
// 						TopologyKey: "az",
// 					},
// 				},
// 			},
// 		},
// 	}
// 	// to stay away from security S2 in any az.
// 	awayFromS2InAz := &v1.Affinity{
// 		AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 5,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S2"},
// 								},
// 							},
// 						},
// 						TopologyKey: "az",
// 					},
// 				},
// 			},
// 		},
// 	}
// 	// to stay with security S1 in same region, stay away from security S2 in any az.
// 	stayWithS1InRegionAwayFromS2InAz := &v1.Affinity{
// 		AssemblyAffinity: &v1.AssemblyAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 8,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S1"},
// 								},
// 							},
// 						},
// 						TopologyKey: "region",
// 					},
// 				},
// 			},
// 		},
// 		AssemblyAntiAffinity: &v1.AssemblyAntiAffinity{
// 			PreferredDuringSchedulingIgnoredDuringExecution: []v1.WeightedAssemblyAffinityTerm{
// 				{
// 					Weight: 5,
// 					AssemblyAffinityTerm: v1.AssemblyAffinityTerm{
// 						LabelSelector: &metav1.LabelSelector{
// 							MatchExpressions: []metav1.LabelSelectorRequirement{
// 								{
// 									Key:      "security",
// 									Operator: metav1.LabelSelectorOpIn,
// 									Values:   []string{"S2"},
// 								},
// 							},
// 						},
// 						TopologyKey: "az",
// 					},
// 				},
// 			},
// 		},
// 	}
//
// 	tests := []struct {
// 		assembly          *v1.Assembly
// 		assemblys         []*v1.Assembly
// 		nodes        []*v1.Node
// 		expectedList schedulerapi.HostPriorityList
// 		test         string
// 	}{
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: ""}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 0}},
// 			test:         "all machines are same priority as Affinity is nil",
// 		},
// 		// the node(machine1) that have the label {"region": "China"} (match the topology key) and that have existing assemblys that match the labelSelector get high score
// 		// the node(machine3) that don't have the label {"region": "whatever the value is"} (mismatch the topology key) but that have existing assemblys that match the labelSelector get low score
// 		// the node(machine2) that have the label {"region": "China"} (match the topology key) but that have existing assemblys that mismatch the labelSelector get low score
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: stayWithS1InRegion}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine3"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 0}},
// 			test: "Affinity: assembly that matches topology key & assemblys in nodes will get high score comparing to others" +
// 				"which doesn't match either assemblys in nodes or in topology key",
// 		},
// 		// the node1(machine1) that have the label {"region": "China"} (match the topology key) and that have existing assemblys that match the labelSelector get high score
// 		// the node2(machine2) that have the label {"region": "China"}, match the topology key and have the same label value with node1, get the same high score with node1
// 		// the node3(machine3) that have the label {"region": "India"}, match the topology key but have a different label value, don't have existing assemblys that match the labelSelector,
// 		// get a low score.
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: stayWithS1InRegion}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgChinaAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelRgIndia}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 0}},
// 			test:         "All the nodes that have the same topology key & label value with one of them has an existing assembly that match the affinity rules, have the same score",
// 		},
// 		// there are 2 regions, say regionChina(machine1,machine3,machine4) and regionIndia(machine2,machine5), both regions have nodes that match the preference.
// 		// But there are more nodes(actually more existing assemblys) in regionChina that match the preference than regionIndia.
// 		// Then, nodes in regionChina get higher score than nodes in regionIndia, and all the nodes in regionChina should get a same score(high score),
// 		// while all the nodes in regionIndia should get another same score(low score).
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: stayWithS2InRegion}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine3"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine4"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine5"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine4", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine5", Labels: labelRgIndia}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 5}, {Host: "machine3", Score: 10}, {Host: "machine4", Score: 10}, {Host: "machine5", Score: 5}},
// 			test:         "Affinity: nodes in one region has more matching assemblys comparing to other reqion, so the region which has more macthes will get high score",
// 		},
// 		// Test with the different operators and values for assembly affinity scheduling preference, including some match failures.
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: affinity3}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine3"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 2}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 0}},
// 			test:         "Affinity: different Label operators and values for assembly affinity scheduling preference, including some match failures ",
// 		},
// 		// Test the symmetry cases for affinity, the difference between affinity and symmetry is not the assembly wants to run together with some existing assemblys,
// 		// but the existing assemblys have the inter assembly affinity preference while the assembly to schedule satisfy the preference.
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: ""}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1", Affinity: stayWithS1InRegion}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2", Affinity: stayWithS2InRegion}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 0}},
// 			test:         "Affinity symmetry: considred only the preferredDuringSchedulingIgnoredDuringExecution in assembly affinity symmetry",
// 		},
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: ""}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1", Affinity: hardAffinity}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2", Affinity: hardAffinity}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 0}},
// 			test:         "Affinity symmetry: considred RequiredDuringSchedulingIgnoredDuringExecution in assembly affinity symmetry",
// 		},
//
// 		// The assembly to schedule prefer to stay away from some existing assemblys at node level using the assembly anti affinity.
// 		// the nodes that have the label {"node": "bar"} (match the topology key) and that have existing assemblys that match the labelSelector get low score
// 		// the nodes that don't have the label {"node": "whatever the value is"} (mismatch the topology key) but that have existing assemblys that match the labelSelector get high score
// 		// the nodes that have the label {"node": "bar"} (match the topology key) but that have existing assemblys that mismatch the labelSelector get high score
// 		// there are 2 nodes, say node1 and node2, both nodes have assemblys that match the labelSelector and have topology-key in node.Labels.
// 		// But there are more assemblys on node1 that match the preference than node2. Then, node1 get a lower score than node2.
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: awayFromS1InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgChina}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}},
// 			test:         "Anti Affinity: assembly that doesnot match existing assemblys in node will get high score ",
// 		},
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: awayFromS1InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgChina}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}},
// 			test:         "Anti Affinity: assembly that does not matches topology key & matches the assemblys in nodes will get higher score comparing to others ",
// 		},
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: awayFromS1InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}},
// 			test:         "Anti Affinity: one node has more matching assemblys comparing to other node, so the node which has more unmacthes will get high score",
// 		},
// 		// Test the symmetry cases for anti affinity
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: ""}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1", Affinity: awayFromS2InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2", Affinity: awayFromS1InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelAzAz2}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}},
// 			test:         "Anti Affinity symmetry: the existing assemblys in node which has anti affinity match will get high score",
// 		},
// 		// Test both  affinity and anti-affinity
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: stayWithS1InRegionAwayFromS2InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelAzAz1}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}},
// 			test:         "Affinity and Anti Affinity: considered only preferredDuringSchedulingIgnoredDuringExecution in both assembly affinity & anti affinity",
// 		},
// 		// Combined cases considering both affinity and anti-affinity, the assembly to schedule and existing assemblys have the same labels (they are in the same RC/service),
// 		// the assembly prefer to run together with its brother assemblys in the same region, but wants to stay away from them at node level,
// 		// so that all the assemblys of a RC/service can stay in a same region but trying to separate with each other
// 		// machine-1,machine-3,machine-4 are in ChinaRegion others machin-2,machine-5 are in IndiaRegion
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: stayWithS1InRegionAwayFromS2InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine3"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine3"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine4"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine5"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChinaAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine4", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine5", Labels: labelRgIndia}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 4}, {Host: "machine3", Score: 10}, {Host: "machine4", Score: 10}, {Host: "machine5", Score: 4}},
// 			test:         "Affinity and Anti Affinity: considering both affinity and anti-affinity, the assembly to schedule and existing assemblys have the same labels",
// 		},
// 		// Consider Affinity, Anti Affinity and symmetry together.
// 		// for Affinity, the weights are:                8,  0,  0,  0
// 		// for Anti Affinity, the weights are:           0, -5,  0,  0
// 		// for Affinity symmetry, the weights are:       0,  0,  8,  0
// 		// for Anti Affinity symmetry, the weights are:  0,  0,  0, -5
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: "", Affinity: stayWithS1InRegionAwayFromS2InAz}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS1}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2"}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelSecurityS2}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine3", Affinity: stayWithS1InRegionAwayFromS2InAz}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine4", Affinity: awayFromS1InAz}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelAzAz1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine4", Labels: labelAzAz2}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 10}, {Host: "machine4", Score: 0}},
// 			test:         "Affinity and Anti Affinity and symmetry: considered only preferredDuringSchedulingIgnoredDuringExecution in both assembly affinity & anti affinity & symmetry",
// 		},
// 	}
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(test.assemblys, test.nodes)
// 		interAssemblyAffinity := InterAssemblyAffinity{
// 			info:                  FakeNodeListInfo(test.nodes),
// 			nodeLister:            schedulertesting.FakeNodeLister(test.nodes),
// 			assemblyLister:             schedulertesting.FakeAssemblyLister(test.assemblys),
// 			hardAssemblyAffinityWeight: v1.DefaultHardAssemblyAffinitySymmetricWeight,
// 		}
// 		list, err := interAssemblyAffinity.CalculateInterAssemblyAffinityPriority(test.assembly, nodeNameToInfo, test.nodes)
// 		if err != nil {
// 			t.Errorf("unexpected error: %v", err)
// 		}
// 		if !reflect.DeepEqual(test.expectedList, list) {
// 			t.Errorf("%s: \nexpected \n\t%#v, \ngot \n\t%#v\n", test.test, test.expectedList, list)
// 		}
// 	}
// }
//
// func TestHardAssemblyAffinitySymmetricWeight(t *testing.T) {
// 	assemblyLabelServiceS1 := map[string]string{
// 		"service": "S1",
// 	}
// 	labelRgChina := map[string]string{
// 		"region": "China",
// 	}
// 	labelRgIndia := map[string]string{
// 		"region": "India",
// 	}
// 	labelAzAz1 := map[string]string{
// 		"az": "az1",
// 	}
// 	hardAssemblyAffinity := &v1.Affinity{
// 		AssemblyAffinity: &v1.AssemblyAffinity{
// 			RequiredDuringSchedulingIgnoredDuringExecution: []v1.AssemblyAffinityTerm{
// 				{
// 					LabelSelector: &metav1.LabelSelector{
// 						MatchExpressions: []metav1.LabelSelectorRequirement{
// 							{
// 								Key:      "service",
// 								Operator: metav1.LabelSelectorOpIn,
// 								Values:   []string{"S1"},
// 							},
// 						},
// 					},
// 					TopologyKey: "region",
// 				},
// 			},
// 		},
// 	}
// 	tests := []struct {
// 		assembly                   *v1.Assembly
// 		assemblys                  []*v1.Assembly
// 		nodes                 []*v1.Node
// 		hardAssemblyAffinityWeight int
// 		expectedList          schedulerapi.HostPriorityList
// 		test                  string
// 	}{
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: ""}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelServiceS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1", Affinity: hardAssemblyAffinity}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2", Affinity: hardAssemblyAffinity}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			hardAssemblyAffinityWeight: v1.DefaultHardAssemblyAffinitySymmetricWeight,
// 			expectedList:          []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 0}},
// 			test:                  "Hard Assembly Affinity symmetry: hard assembly affinity symmetry weights 1 by default, then nodes that match the hard assembly affinity symmetry rules, get a high score",
// 		},
// 		{
// 			assembly: &v1.Assembly{Spec: v1.AssemblySpec{NodeName: ""}, ObjectMeta: metav1.ObjectMeta{Labels: assemblyLabelServiceS1}},
// 			assemblys: []*v1.Assembly{
// 				{Spec: v1.AssemblySpec{NodeName: "machine1", Affinity: hardAssemblyAffinity}},
// 				{Spec: v1.AssemblySpec{NodeName: "machine2", Affinity: hardAssemblyAffinity}},
// 			},
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: labelRgChina}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: labelRgIndia}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: labelAzAz1}},
// 			},
// 			hardAssemblyAffinityWeight: 0,
// 			expectedList:          []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 0}},
// 			test:                  "Hard Assembly Affinity symmetry: hard assembly affinity symmetry is closed(weights 0), then nodes that match the hard assembly affinity symmetry rules, get same score with those not match",
// 		},
// 	}
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(test.assemblys, test.nodes)
// 		ipa := InterAssemblyAffinity{
// 			info:                  FakeNodeListInfo(test.nodes),
// 			nodeLister:            schedulertesting.FakeNodeLister(test.nodes),
// 			assemblyLister:             schedulertesting.FakeAssemblyLister(test.assemblys),
// 			hardAssemblyAffinityWeight: test.hardAssemblyAffinityWeight,
// 		}
// 		list, err := ipa.CalculateInterAssemblyAffinityPriority(test.assembly, nodeNameToInfo, test.nodes)
// 		if err != nil {
// 			t.Errorf("unexpected error: %v", err)
// 		}
// 		if !reflect.DeepEqual(test.expectedList, list) {
// 			t.Errorf("%s: \nexpected \n\t%#v, \ngot \n\t%#v\n", test.test, test.expectedList, list)
// 		}
// 	}
// }
