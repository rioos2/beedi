// Copyright (c) 2018 Rio Advancement Inc.

package util

//
// import (
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
// 	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
// )
//
// func TestNodesHaveSameTopologyKey(t *testing.T) {
// 	tests := []struct {
// 		name         string
// 		nodeA, nodeB *v1.Node
// 		topologyKey  string
// 		expected     bool
// 	}{
// 		{
// 			name: "nodeA{'a':'a'} vs. empty label in nodeB",
// 			nodeA: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "a",
// 					},
// 				},
// 			},
// 			nodeB:       &v1.Node{},
// 			expected:    false,
// 			topologyKey: "a",
// 		},
// 		{
// 			name: "nodeA{'a':'a'} vs. nodeB{'a':'a'}",
// 			nodeA: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "a",
// 					},
// 				},
// 			},
// 			nodeB: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "a",
// 					},
// 				},
// 			},
// 			expected:    true,
// 			topologyKey: "a",
// 		},
// 		{
// 			name: "nodeA{'a':''} vs. empty label in nodeB",
// 			nodeA: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "",
// 					},
// 				},
// 			},
// 			nodeB:       &v1.Node{},
// 			expected:    false,
// 			topologyKey: "a",
// 		},
// 		{
// 			name: "nodeA{'a':''} vs. nodeB{'a':''}",
// 			nodeA: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "",
// 					},
// 				},
// 			},
// 			nodeB: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "",
// 					},
// 				},
// 			},
// 			expected:    true,
// 			topologyKey: "a",
// 		},
// 		{
// 			name: "nodeA{'a':'a'} vs. nodeB{'a':'a'} by key{'b'}",
// 			nodeA: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "a",
// 					},
// 				},
// 			},
// 			nodeB: &v1.Node{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Labels: map[string]string{
// 						"a": "a",
// 					},
// 				},
// 			},
// 			expected:    false,
// 			topologyKey: "b",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		got := NodesHaveSameTopologyKey(test.nodeA, test.nodeB, test.topologyKey)
// 		if test.expected != got {
// 			t.Errorf("%v: expected %t, got %t", test.name, test.expected, got)
// 		}
// 	}
// }
