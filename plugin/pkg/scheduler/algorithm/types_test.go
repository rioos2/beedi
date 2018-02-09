// Copyright (c) 2018 Rio Advancement Inc.

package algorithm

//
// import (
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
// 	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// )
//
// // EmptyMetadataProducer should returns a no-op MetadataProducer type.
// func TestEmptyMetadataProducer(t *testing.T) {
// 	fakeAssembly := new(v1.Assembly)
// 	fakeLabelSelector := labels.SelectorFromSet(labels.Set{"foo": "bar"})
//
// 	nodeNameToInfo := map[string]*schedulercache.NodeInfo{
// 		"2": schedulercache.NewNodeInfo(fakeAssembly),
// 		"1": schedulercache.NewNodeInfo(),
// 	}
// 	// Test EmptyMetadataProducer
// 	metadata := EmptyMetadataProducer(fakeAssembly, nodeNameToInfo)
// 	if metadata != nil {
// 		t.Errorf("failed to produce empty metadata: got %v, expected nil", metadata)
// 	}
// 	// Test EmptyControllerLister should return nill
// 	controllerLister := EmptyControllerLister{}
// 	nilController, nilError := controllerLister.List(fakeLabelSelector)
// 	if nilController != nil || nilError != nil {
// 		t.Errorf("failed to produce empty controller lister: got %v, expected nil", nilController)
// 	}
// 	// Test GetAssemblyControllers on empty controller lister should return nill
// 	nilController, nilError = controllerLister.GetAssemblyControllers(fakeAssembly)
// 	if nilController != nil || nilError != nil {
// 		t.Errorf("failed to produce empty controller lister: got %v, expected nil", nilController)
// 	}
// 	// Test GetAssemblyReplicaSets on empty replica sets should return nill
// 	replicaSetLister := EmptyReplicaSetLister{}
// 	nilRss, nilErrRss := replicaSetLister.GetAssemblyReplicaSets(fakeAssembly)
// 	if nilRss != nil || nilErrRss != nil {
// 		t.Errorf("failed to produce empty replicaSetLister: got %v, expected nil", nilRss)
// 	}
//
// 	// Test GetAssemblyStatefulSets on empty replica sets should return nill
// 	statefulSetLister := EmptyStatefulSetLister{}
// 	nilSSL, nilErrSSL := statefulSetLister.GetAssemblyStatefulSets(fakeAssembly)
// 	if nilSSL != nil || nilErrSSL != nil {
// 		t.Errorf("failed to produce empty statefulSetLister: got %v, expected nil", nilSSL)
// 	}
// }
