/* Copyright (c) 2017 RioCorp Inc. */

package core

//
// import (
// 	"reflect"
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
// 	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
// 	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
// )
//
// func TestUpdateCachedPredicateItem(t *testing.T) {
// 	tests := []struct {
// 		name            string
// 		assembly             *v1.Assembly
// 		predicateKey    string
// 		nodeName        string
// 		fit             bool
// 		reasons         []algorithm.PredicateFailureReason
// 		equivalenceHash uint64
// 		expectCacheItem HostPredicate
// 	}{
// 		{
// 			name:            "test 1",
// 			assembly:             &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Name: "testAssembly"}},
// 			predicateKey:    "GeneralPredicates",
// 			nodeName:        "node1",
// 			fit:             true,
// 			equivalenceHash: 123,
// 			expectCacheItem: HostPredicate{
// 				Fit: true,
// 			},
// 		},
// 	}
// 	for _, test := range tests {
// 		// this case does not need to calculate equivalence hash, just pass an empty function
// 		fakeGetEquivalenceAssemblyFunc := func(assembly *v1.Assembly) interface{} { return nil }
// 		ecache := NewEquivalenceCache(fakeGetEquivalenceAssemblyFunc)
// 		ecache.UpdateCachedPredicateItem(test.assembly, test.nodeName, test.predicateKey, test.fit, test.reasons, test.equivalenceHash)
//
// 		value, ok := ecache.algorithmCache[test.nodeName].predicatesCache.Get(test.predicateKey)
// 		if !ok {
// 			t.Errorf("Failed : %s, can't find expected cache item: %v", test.name, test.expectCacheItem)
// 		} else {
// 			cachedMapItem := value.(PredicateMap)
// 			if !reflect.DeepEqual(cachedMapItem[test.equivalenceHash], test.expectCacheItem) {
// 				t.Errorf("Failed : %s, expected cached item: %v, but got: %v", test.name, test.expectCacheItem, cachedMapItem[test.equivalenceHash])
// 			}
// 		}
// 	}
// }
//
// type predicateItemType struct {
// 	fit     bool
// 	reasons []algorithm.PredicateFailureReason
// }
//
// func TestInvalidateCachedPredicateItem(t *testing.T) {
// 	tests := []struct {
// 		name                  string
// 		assembly                   *v1.Assembly
// 		nodeName              string
// 		predicateKey          string
// 		equivalenceHash       uint64
// 		cachedItem            predicateItemType
// 		expectedInvalid       bool
// 		expectedPredicateItem predicateItemType
// 	}{
// 		{
// 			name:            "test 1",
// 			assembly:             &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Name: "testAssembly"}},
// 			nodeName:        "node1",
// 			equivalenceHash: 123,
// 			predicateKey:    "GeneralPredicates",
// 			cachedItem: predicateItemType{
// 				fit:     false,
// 				reasons: []algorithm.PredicateFailureReason{predicates.ErrAssemblyNotFitsHostPorts},
// 			},
// 			expectedInvalid: true,
// 			expectedPredicateItem: predicateItemType{
// 				fit:     false,
// 				reasons: []algorithm.PredicateFailureReason{},
// 			},
// 		},
// 	}
//
// 	for _, test := range tests {
// 		// this case does not need to calculate equivalence hash, just pass an empty function
// 		fakeGetEquivalenceAssemblyFunc := func(assembly *v1.Assembly) interface{} { return nil }
// 		ecache := NewEquivalenceCache(fakeGetEquivalenceAssemblyFunc)
// 		// set cached item to equivalence cache
// 		ecache.UpdateCachedPredicateItem(test.assembly, test.nodeName, test.predicateKey, test.cachedItem.fit, test.cachedItem.reasons, test.equivalenceHash)
// 		// if we want to do invalid, invalid the cached item
// 		if test.expectedInvalid {
// 			predicateKeys := sets.NewString()
// 			predicateKeys.Insert(test.predicateKey)
// 			ecache.InvalidateCachedPredicateItem(test.nodeName, predicateKeys)
// 		}
// 		// calculate predicate with equivalence cache
// 		fit, reasons, invalid := ecache.PredicateWithECache(test.assembly, test.nodeName, test.predicateKey, test.equivalenceHash)
// 		// returned invalid should match expectedInvalid
// 		if invalid != test.expectedInvalid {
// 			t.Errorf("Failed : %s, expected invalid: %v, but got: %v", test.name, test.expectedInvalid, invalid)
// 		}
// 		// returned predicate result should match expected predicate item
// 		if fit != test.expectedPredicateItem.fit {
// 			t.Errorf("Failed : %s, expected fit: %v, but got: %v", test.name, test.cachedItem.fit, fit)
// 		}
// 		if !reflect.DeepEqual(reasons, test.expectedPredicateItem.reasons) {
// 			t.Errorf("Failed : %s, expected reasons: %v, but got: %v", test.name, test.cachedItem.reasons, reasons)
// 		}
// 	}
// }
