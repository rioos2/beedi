/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package blockchainfactory

import (
	"fmt"
	"testing"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

func TestScaleDownOldBlockChains(t *testing.T) {
	tests := []struct {
		oldRSSizes []int
		d          *v1.BlockChainFactory
	}{
		{
			oldRSSizes: []int{3},
			d:          newBlockChainFactory("foo", 3, nil, nil, nil, map[string]string{"foo": "bar"}),
		},
	}

	for i := range tests {
		t.Logf("running scenario %d", i)
		test := tests[i]

		var oldRSs []*v1.BlockChain
		var expected []runtime.Object

		for n, size := range test.oldRSSizes {
			rs := newBlockChain(test.d, fmt.Sprintf("%s-%d", test.d.Name, n), size)
			oldRSs = append(oldRSs, rs)

			objCopy, err := api.Scheme.Copy(rs)
			if err != nil {
				t.Errorf("unexpected error while deep-copying: %v", err)
				continue
			}
			rsCopy := objCopy.(*v1.BlockChain)

			zero := int32(0)
			rsCopy.Spec.Replicas = &zero
			expected = append(expected, rsCopy)

			if *(oldRSs[n].Spec.Replicas) == *(expected[n].(*v1.BlockChain).Spec.Replicas) {
				t.Errorf("broken test - original and expected RS have the same size")
			}
		}

		kc := fake.NewSimpleClientset(expected...)
		informers := informers.NewSharedInformerFactory(kc, controller.NoResyncPeriodFunc())
		c := NewBlockChainFactoryController(informers.Core().V1().BlockChainFactorys(), informers.Core().V1().BlockChains(), informers.Core().V1().Pods(), kc)
		c.eventRecorder = &record.FakeRecorder{}

		c.scaleDownOldBlockChainsForRecreate(oldRSs, test.d)
		for j := range oldRSs {
			rs := oldRSs[j]

			if *rs.Spec.Replicas != 0 {
				t.Errorf("rs %q has non-zero replicas", rs.Name)
			}
		}
	}
}

func TestOldPodsRunning(t *testing.T) {
	tests := []struct {
		name string

		newRS  *v1.BlockChain
		oldRSs []*v1.BlockChain
		podMap map[types.UID]*v1.PodList

		expected bool
	}{
		{
			name:     "no old RSs",
			expected: false,
		},
		{
			name:     "old RSs with running pods",
			oldRSs:   []*v1.BlockChain{rsWithUID("some-uid"), rsWithUID("other-uid")},
			podMap:   podMapWithUIDs([]string{"some-uid", "other-uid"}),
			expected: true,
		},
		{
			name:     "old RSs without pods but with non-zero status replicas",
			oldRSs:   []*v1.BlockChain{newRSWithStatus("rs-blabla", 1, nil)},
			expected: true,
		},
		{
			name:     "old RSs without pods or non-zero status replicas",
			oldRSs:   []*v1.BlockChain{newRSWithStatus("rs-blabla", 0, nil)},
			expected: false,
		},
	}

	for _, test := range tests {
		if expected, got := test.expected, oldPodsRunning(test.newRS, test.oldRSs, test.podMap); expected != got {
			t.Errorf("%s: expected %t, got %t", test.name, expected, got)
		}
	}
}

func rsWithUID(uid string) *v1.Assembly {
	d := newBlockChainFactory("foo", 1, nil, nil, nil, map[string]string{"foo": "bar"})
	rs := newBlockChain(d, fmt.Sprintf("foo-%s", uid), 0)
	rs.UID = types.UID(uid)
	return rs
}

func podMapWithUIDs(uids []string) map[types.UID]*v1.PodList {
	podMap := make(map[types.UID]*v1.PodList)
	for _, uid := range uids {
		podMap[types.UID(uid)] = &v1.PodList{
			Items: []v1.Pod{
				{ /* supposedly a pod */ },
				{ /* supposedly another pod pod */ },
			},
		}
	}
	return podMap
}
