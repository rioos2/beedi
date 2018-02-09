// Copyright (c) 2018 Rio Advancement Inc.

package priorities

//
// import (
// 	"reflect"
// 	"sort"
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
// 	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
// 	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// )
//
// func TestImageLocalityPriority(t *testing.T) {
// 	test_40_250 := v1.AssemblySpec{
// 		// Containers: []v1.Container{
// 		// 	{
// 		// 		Image: "gcr.io/40",
// 		// 	},
// 		// 	{
// 		// 		Image: "gcr.io/250",
// 		// 	},
// 		// },
// 	}
//
// 	test_40_140 := v1.AssemblySpec{
// 		// Containers: []v1.Container{
// 		// 	{
// 		// 		Image: "gcr.io/40",
// 		// 	},
// 		// 	{
// 		// 		Image: "gcr.io/140",
// 		// 	},
// 		// },
// 	}
//
// 	test_min_max := v1.AssemblySpec{
// 		Containers: []v1.Container{
// 			{
// 				Image: "gcr.io/10",
// 			},
// 			{
// 				Image: "gcr.io/2000",
// 			},
// 		},
// 	}
//
// 	node_40_140_2000 := v1.NodeStatus{
// 		Images: []v1.ContainerImage{
// 			{
// 				Names: []string{
// 					"gcr.io/40",
// 					"gcr.io/40:v1",
// 					"gcr.io/40:v1",
// 				},
// 				SizeBytes: int64(40 * mb),
// 			},
// 			{
// 				Names: []string{
// 					"gcr.io/140",
// 					"gcr.io/140:v1",
// 				},
// 				SizeBytes: int64(140 * mb),
// 			},
// 			{
// 				Names: []string{
// 					"gcr.io/2000",
// 				},
// 				SizeBytes: int64(2000 * mb),
// 			},
// 		},
// 	}
//
// 	node_250_10 := v1.NodeStatus{
// 		Images: []v1.ContainerImage{
// 			{
// 				Names: []string{
// 					"gcr.io/250",
// 				},
// 				SizeBytes: int64(250 * mb),
// 			},
// 			{
// 				Names: []string{
// 					"gcr.io/10",
// 					"gcr.io/10:v1",
// 				},
// 				SizeBytes: int64(10 * mb),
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
// 			// Assembly: gcr.io/40 gcr.io/250
//
// 			// Node1
// 			// Image: gcr.io/40 40MB
// 			// Score: (40M-23M)/97.7M + 1 = 1
//
// 			// Node2
// 			// Image: gcr.io/250 250MB
// 			// Score: (250M-23M)/97.7M + 1 = 3
// 			assembly:          &v1.Assembly{Spec: test_40_250},
// 			nodes:        []*v1.Node{makeImageNode("machine1", node_40_140_2000), makeImageNode("machine2", node_250_10)},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 1}, {Host: "machine2", Score: 3}},
// 			test:         "two images spread on two nodes, prefer the larger image one",
// 		},
// 		{
// 			// Assembly: gcr.io/40 gcr.io/140
//
// 			// Node1
// 			// Image: gcr.io/40 40MB, gcr.io/140 140MB
// 			// Score: (40M+140M-23M)/97.7M + 1 = 2
//
// 			// Node2
// 			// Image: not present
// 			// Score: 0
// 			assembly:          &v1.Assembly{Spec: test_40_140},
// 			nodes:        []*v1.Node{makeImageNode("machine1", node_40_140_2000), makeImageNode("machine2", node_250_10)},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 2}, {Host: "machine2", Score: 0}},
// 			test:         "two images on one node, prefer this node",
// 		},
// 		{
// 			// Assembly: gcr.io/2000 gcr.io/10
//
// 			// Node1
// 			// Image: gcr.io/2000 2000MB
// 			// Score: 2000 > max score = 10
//
// 			// Node2
// 			// Image: gcr.io/10 10MB
// 			// Score: 10 < min score = 0
// 			assembly:          &v1.Assembly{Spec: test_min_max},
// 			nodes:        []*v1.Node{makeImageNode("machine1", node_40_140_2000), makeImageNode("machine2", node_250_10)},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}},
// 			test:         "if exceed limit, use limit",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(test.assemblys, test.nodes)
// 		list, err := priorityFunction(ImageLocalityPriorityMap, nil)(test.assembly, nodeNameToInfo, test.nodes)
// 		if err != nil {
// 			t.Errorf("unexpected error: %v", err)
// 		}
//
// 		sort.Sort(test.expectedList)
// 		sort.Sort(list)
//
// 		if !reflect.DeepEqual(test.expectedList, list) {
// 			t.Errorf("%s: expected %#v, got %#v", test.test, test.expectedList, list)
// 		}
// 	}
// }
//
// func makeImageNode(node string, status v1.NodeStatus) *v1.Node {
// 	return &v1.Node{
// 		ObjectMeta: metav1.ObjectMeta{Name: node},
// 		Status:     status,
// 	}
// }
