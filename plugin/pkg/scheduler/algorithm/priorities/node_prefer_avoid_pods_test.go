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
// func TestNodePreferAvoidPriority(t *testing.T) {
// 	annotations1 := map[string]string{
// 		v1.PreferAvoidAssemblysAnnotationKey: `
// 							{
// 							    "preferAvoidAssemblys": [
// 							        {
// 							            "assemblySignature": {
// 							                "assemblyController": {
// 							                    "api_version": "v1",
// 							                    "kind": "ReplicationController",
// 							                    "name": "foo",
// 							                    "uid": "abcdef123456",
// 							                    "controller": true
// 							                }
// 							            },
// 							            "reason": "some reason",
// 							            "message": "some message"
// 							        }
// 							    ]
// 							}`,
// 	}
// 	annotations2 := map[string]string{
// 		v1.PreferAvoidAssemblysAnnotationKey: `
// 							{
// 							    "preferAvoidAssemblys": [
// 							        {
// 							            "assemblySignature": {
// 							                "assemblyController": {
// 							                    "api_version": "v1",
// 							                    "kind": "ReplicaSet",
// 							                    "name": "foo",
// 							                    "uid": "qwert12345",
// 							                    "controller": true
// 							                }
// 							            },
// 							            "reason": "some reason",
// 							            "message": "some message"
// 							        }
// 							    ]
// 							}`,
// 	}
// 	testNodes := []*v1.Node{
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "machine1", Annotations: annotations1},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "machine2", Annotations: annotations2},
// 		},
// 		{
// 			ObjectMeta: metav1.ObjectMeta{Name: "machine3"},
// 		},
// 	}
// 	trueVar := true
// 	tests := []struct {
// 		assembly          *v1.Assembly
// 		nodes        []*v1.Node
// 		expectedList schedulerapi.HostPriorityList
// 		test         string
// 	}{
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Namespace: "default",
// 					OwnerReferences: []metav1.OwnerReference{
// 						{Kind: "ReplicationController", Name: "foo", UID: "abcdef123456", Controller: &trueVar},
// 					},
// 				},
// 			},
// 			nodes:        testNodes,
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 0}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 10}},
// 			test:         "assembly managed by ReplicationController should avoid a node, this node get lowest priority score",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Namespace: "default",
// 					OwnerReferences: []metav1.OwnerReference{
// 						{Kind: "RandomController", Name: "foo", UID: "abcdef123456", Controller: &trueVar},
// 					},
// 				},
// 			},
// 			nodes:        testNodes,
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 10}},
// 			test:         "ownership by random controller should be ignored",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Namespace: "default",
// 					OwnerReferences: []metav1.OwnerReference{
// 						{Kind: "ReplicationController", Name: "foo", UID: "abcdef123456"},
// 					},
// 				},
// 			},
// 			nodes:        testNodes,
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 10}, {Host: "machine3", Score: 10}},
// 			test:         "owner without Controller field set should be ignored",
// 		},
// 		{
// 			assembly: &v1.Assembly{
// 				ObjectMeta: metav1.ObjectMeta{
// 					Namespace: "default",
// 					OwnerReferences: []metav1.OwnerReference{
// 						{Kind: "ReplicaSet", Name: "foo", UID: "qwert12345", Controller: &trueVar},
// 					},
// 				},
// 			},
// 			nodes:        testNodes,
// 			expectedList: []schedulerapi.HostPriority{{Host: "machine1", Score: 10}, {Host: "machine2", Score: 0}, {Host: "machine3", Score: 10}},
// 			test:         "assembly managed by ReplicaSet should avoid a node, this node get lowest priority score",
// 		},
// 	}
//
// 	for _, test := range tests {
// 		nodeNameToInfo := schedulercache.CreateNodeNameToInfoMap(nil, test.nodes)
// 		list, err := priorityFunction(CalculateNodePreferAvoidAssemblysPriorityMap, nil)(test.assembly, nodeNameToInfo, test.nodes)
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
