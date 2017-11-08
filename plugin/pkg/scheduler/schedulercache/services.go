/* Copyright (c) 2017 RioCorp Inc. */

package schedulercache

import (
	"fmt"
	// "sync"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)


func (cache *schedulerCache) ListService(selector labels.Selector) ([]*v1.Service, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	var services []*v1.Service
	for _, info := range cache.nodes {
		for _, service := range info.services {
			if selector.Matches(labels.Set(service.Labels)) {
				services = append(services, service)
			}
		}
	}
	return services, nil
}

func (cache *schedulerCache) AssumeService(service *v1.Service) error {
	key, err := getServiceKey(service)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if _, ok := cache.serviceStates[key]; ok {
		return fmt.Errorf("service %v state wasn't initial but get assumed", key)
	} else {
		glog.V(4).Infof("******************AssumeService*******first time****%%%%%%%%%%%%%%%%%%%%%%%%%%%*****")
	}
	glog.V(4).Infof("******************AssumeService*******add****%%%%%%%%%%%%%%%%%%%%%%%%%%%*****")

	cache.addService(service)
	ps := &serviceState{
		service: service,
	}
	cache.serviceStates[key] = ps
	cache.assumedServices[key] = true
	glog.V(4).Infof("******************AssumeService*****cache**added****%%%%%%%%%%%%%%%%%%%%%%%%%%%*****")
	return nil
}

func (cache *schedulerCache) FinishServiceBinding(service *v1.Service) error {
	return cache.finishServiceBinding(service, time.Now())
}

// finishBinding exists to make tests determinitistic by injecting now as an argument
func (cache *schedulerCache) finishServiceBinding(service *v1.Service, now time.Time) error {
	key, err := getServiceKey(service)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	glog.V(5).Infof("Finished binding for service %v. Can be expired.", key)
	currState, ok := cache.serviceStates[key]
	if ok && cache.assumedServices[key] {
		dl := now.Add(cache.ttl)
		currState.bindingFinished = true
		currState.deadline = &dl
	}
	return nil
}

func (cache *schedulerCache) ForgetService(service *v1.Service) error {
	key, err := getServiceKey(service)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.serviceStates[key]
	if ok && currState.service.Spec.Selector[v1.NodeID] != service.Spec.Selector[v1.NodeID] {
		return fmt.Errorf("service %v state was assumed on a different node", key)
	}

	switch {
	// Only assumed service can be forgotten.
	case ok && cache.assumedServices[key]:
		err := cache.removeService(service)
		if err != nil {
			return err
		}
		delete(cache.assumedServices, key)
		delete(cache.serviceStates, key)
	default:
		return fmt.Errorf("service %v state wasn't assumed but get forgotten", key)
	}
	return nil
}

// Assumes that lock is already acquired.
func (cache *schedulerCache) addService(service *v1.Service) {
	n, ok := cache.nodes[service.Spec.Selector[v1.NodeID]]
	if !ok {
		n = NewNodeInfo()
		cache.nodes[service.Spec.Selector[v1.NodeID]] = n
	}
	n.addService(service)
}

// Assumes that lock is already acquired.
func (cache *schedulerCache) updateService(oldService, newService *v1.Service) error {
	if err := cache.removeService(oldService); err != nil {
		return err
	}
	cache.addService(newService)
	return nil
}

// Assumes that lock is already acquired.
func (cache *schedulerCache) removeService(service *v1.Service) error {
	n := cache.nodes[service.Spec.Selector[v1.NodeID]]
	if err := n.removeService(service); err != nil {
		return err
	}
	if len(n.services) == 0 && n.node == nil {
		delete(cache.nodes, service.Spec.Selector[v1.NodeID])
	}
	return nil
}

func (cache *schedulerCache) AddService(service *v1.Service) error {
	key, err := getServiceKey(service)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.serviceStates[key]
	switch {
	case ok && cache.assumedServices[key]:
		if currState.service.Spec.Selector[v1.NodeID] != service.Spec.Selector[v1.NodeID] {
			// The service was added to a different node than it was assumed to.
			glog.Warningf("Service %v assumed to a different node than added to.", key)
			// Clean this up.
			cache.removeService(currState.service)
			cache.addService(service)
		}
		delete(cache.assumedServices, key)
		cache.serviceStates[key].deadline = nil
	case !ok:
		// Service was expired. We should add it back.
		cache.addService(service)
		ps := &serviceState{
			service: service,
		}
		cache.serviceStates[key] = ps
	default:
		return fmt.Errorf("service was already in added state. Service key: %v", key)
	}
	return nil
}

func (cache *schedulerCache) UpdateService(oldService, newService *v1.Service) error {
	key, err := getServiceKey(oldService)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.serviceStates[key]
	switch {
	// An assumed service won't have Update/Remove event. It needs to have Add event
	// before Update event, in which case the state would change from Assumed to Added.
	case ok && !cache.assumedServices[key]:
		if currState.service.Spec.Selector[v1.NodeID] != newService.Spec.Selector[v1.NodeID] {
			glog.Errorf("Service %v updated on a different node than previously added to.", key)
			glog.Fatalf("Schedulercache is corrupted and can badly affect scheduling decisions")
		}
		if err := cache.updateService(oldService, newService); err != nil {
			return err
		}
	default:
		return fmt.Errorf("service %v state wasn't added but get updated", key)
	}
	return nil
}

func (cache *schedulerCache) RemoveService(service *v1.Service) error {
	key, err := getServiceKey(service)
	if err != nil {
		return err
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	currState, ok := cache.serviceStates[key]
	switch {
	// An assumed service won't have Delete/Remove event. It needs to have Add event
	// before Remove event, in which case the state would change from Assumed to Added.
	case ok && !cache.assumedServices[key]:
		if currState.service.Spec.Selector[v1.NodeID] != service.Spec.Selector[v1.NodeID] {
			glog.Errorf("Service %v removed from a different node than previously added to.", key)
			glog.Fatalf("Schedulercache is corrupted and can badly affect scheduling decisions")
		}
		err := cache.removeService(currState.service)
		if err != nil {
			return err
		}
		delete(cache.serviceStates, key)
	default:
		return fmt.Errorf("service state wasn't added but get removed. Service key: %v", key)
	}
	return nil
}

func (cache *schedulerCache) cleanupExpiredAssumedServices() {
	cache.cleanupAssumedServices(time.Now())
}

// cleanupAssumedServices exists for making test deterministic by taking time as input argument.
func (cache *schedulerCache) cleanupAssumedServices(now time.Time) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	// The size of assumedServices should be small
	for key := range cache.assumedServices {
		ps, ok := cache.serviceStates[key]
		if !ok {
			panic("Key found in assumed set but not in serviceStates. Potentially a logical error.")
		}
		if !ps.bindingFinished {
			glog.Warningf("Couldn't expire cache for service %v/%v. Binding is still in progress.",
				ps.service.Namespace, ps.service.Name)
			continue
		}
		if now.After(*ps.deadline) {
			glog.Warningf("Service %s/%s expired", ps.service.Namespace, ps.service.Name)
			if err := cache.expireService(key, ps); err != nil {
				glog.Errorf("ExpireService failed for %s: %v", key, err)
			}
		}
	}
}

func (cache *schedulerCache) expireService(key string, ps *serviceState) error {
	if err := cache.removeService(ps.service); err != nil {
		return err
	}
	delete(cache.assumedServices, key)
	delete(cache.serviceStates, key)
	return nil
}
