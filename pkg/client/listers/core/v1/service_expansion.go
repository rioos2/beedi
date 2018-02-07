// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// ServiceListerExpansion allows custom methods to be added to
// ServiceLister.
type ServiceListerExpansion interface {
	GetPodServices(pod *v1.Pod) ([]*v1.Service, error)
	// GetAssemblyServices(assembly *v1.Assembly) ([]*v1.Service, error)
}

// ServiceNamespaceListerExpansion allows custom methods to be added to
// ServiceNamespaceLister.
type ServiceNamespaceListerExpansion interface{}

// TODO: Move this back to scheduler as a helper function that takes a Store,
// rather than a method of ServiceLister.
func (s *serviceLister) GetPodServices(pod *v1.Pod) ([]*v1.Service, error) {
	allServices, err := s.Services(pod.Namespace).List(labels.Everything())
	if err != nil {
		return nil, err
	}

	var services []*v1.Service
	for i := range allServices {
		service := allServices[i]
		if service.Spec.Selector == nil {
			// services with nil selectors match nothing, not everything.
			continue
		}
		selector := labels.Set(service.Spec.Selector).AsSelectorPreValidated()
		if selector.Matches(labels.Set(pod.Labels)) {
			services = append(services, service)
		}
	}

	return services, nil
}

// // TODO: Move this back to scheduler as a helper function that takes a Store,
// // rather than a method of ServiceLister.
// func (s *serviceLister) GetAssemblyServices(assembly *v1.Assembly) ([]*v1.Service, error) {
// 	allServices, err := s.Services(assembly.Namespace).List(labels.Everything())
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	var services []*v1.Service
// 	for i := range allServices {
// 		service := allServices[i]
// 		if service.Spec.Selector == nil {
// 			// services with nil selectors match nothing, not everything.
// 			continue
// 		}
// 		selector := labels.Set(service.Spec.Selector).AsSelectorPreValidated()
// 		if selector.Matches(labels.Set(assembly.Labels)) {
// 			services = append(services, service)
// 		}
// 	}
//
// 	return services, nil
// }
