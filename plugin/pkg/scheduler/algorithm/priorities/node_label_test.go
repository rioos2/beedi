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
// func TestNewNodeLabelPriority(t *testing.T) {
// 	label1 := map[string]string{"foo": "bar"}
// 	label2 := map[string]string{"bar": "foo"}
// 	label3 := map[string]string{"bar": "baz"}
// 	tests := []struct {
// 		nodes        []*v1.Node
// 		label        string
// 		presence     bool
// 		expectedList schedulerapi.HostPriorityList
// 		test         string
// 	}{
// 		{
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: label1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: label2}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: label3}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 0}},
// 			label:        "baz",
// 			presence:     true,
// 			test:         "no match found, presence true",
// 		},
// 		{
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: label1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: label2}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: label3}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 10}},
// 			label:        "baz",
// 			presence:     false,
// 			test:         "no match found, presence false",
// 		},
// 		{
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: label1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: label2}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: label3}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 0}},
// 			label:        "foo",
// 			presence:     true,
// 			test:         "one match found, presence true",
// 		},
// 		{
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: label1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: label2}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: label3}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 10}},
// 			label:        "foo",
// 			presence:     false,
// 			test:         "one match found, presence false",
// 		},
// 		{
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: label1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: label2}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: label3}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 10}},
// 			label:        "bar",
// 			presence:     true,
// 			test:         "two matches found, presence true",
// 		},
// 		{
// 			nodes: []*v1.Node{
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine1", Labels: label1}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine2", Labels: label2}},
// 				{ObjectMeta: metav1.ObjectMeta{Name: "machine3", Labels: label3}},
// 			},
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 0}},
// 			label:        "bar",
// 			presence:     false,
// 			test:         "two matches found, presence false",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(nil, test.nodes)
// 		list, err := priorityFunction(NewNodeLabelPriority(test.label, test.presence))(nil, nodeNameToInfo, test.nodes)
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
