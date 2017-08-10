// Copyright (c) 2017 RioCorp Inc.

package testing

import (
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// PodsToCache is used for testing
type PodsToCache []*v1.Pod

func (p PodsToCache) AssumePod(pod *v1.Pod) error { return nil }

func (p PodsToCache) ForgetPod(pod *v1.Pod) error { return nil }

func (p PodsToCache) AddPod(pod *v1.Pod) error { return nil }

func (p PodsToCache) UpdatePod(oldPod, newPod *v1.Pod) error { return nil }

func (p PodsToCache) RemovePod(pod *v1.Pod) error { return nil }

func (p PodsToCache) AddNode(node *v1.Node) error { return nil }

func (p PodsToCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (p PodsToCache) RemoveNode(node *v1.Node) error { return nil }

func (p PodsToCache) UpdateNodeNameToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}

func (p PodsToCache) List(s labels.Selector) (selected []*v1.Pod, err error) {
	for _, pod := range p {
		if s.Matches(labels.Set(pod.Labels)) {
			selected = append(selected, pod)
		}
	}
	return selected, nil
}
