// Copyright (c) 2018 Rio Advancement Inc.

package qos

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

// QOSList is a set of (resource name, QoS class) pairs.
type QOSList map[v1.ResourceName]v1.PodQOSClass

var supportedQoSComputeResources = sets.NewString(string(v1.ResourceCPU), string(v1.ResourceMemory))

// GetPodQOS returns the QoS class of a pod.
// A pod is besteffort if none of its containers have specified any requests or limits.
// A pod is guaranteed only when requests and limits are specified for all the containers and they are equal.
// A pod is burstable if limits and requests do not match across all containers.
func GetPodQOS(pod *v1.Pod) v1.PodQOSClass {
	requests := v1.ResourceList{}
	limits := v1.ResourceList{}
	zeroQuantity := resource.MustParse("0")
	isGuaranteed := true
	for _, container := range pod.Spec.Containers {
		// process requests
		for name, quantity := range container.Resources.Requests {
			if !supportedQoSComputeResources.Has(string(name)) {
				continue
			}
			if quantity.Cmp(zeroQuantity) == 1 {
				delta := quantity.Copy()
				if _, exists := requests[name]; !exists {
					requests[name] = *delta
				} else {
					delta.Add(requests[name])
					requests[name] = *delta
				}
			}
		}
		// process limits
		qosLimitsFound := sets.NewString()
		for name, quantity := range container.Resources.Limits {
			if !supportedQoSComputeResources.Has(string(name)) {
				continue
			}
			if quantity.Cmp(zeroQuantity) == 1 {
				qosLimitsFound.Insert(string(name))
				delta := quantity.Copy()
				if _, exists := limits[name]; !exists {
					limits[name] = *delta
				} else {
					delta.Add(limits[name])
					limits[name] = *delta
				}
			}
		}

		if len(qosLimitsFound) != len(supportedQoSComputeResources) {
			isGuaranteed = false
		}
	}
	if len(requests) == 0 && len(limits) == 0 {
		return v1.PodQOSBestEffort
	}
	// Check is requests match limits for all resources.
	if isGuaranteed {
		for name, req := range requests {
			if lim, exists := limits[name]; !exists || lim.Cmp(req) != 0 {
				isGuaranteed = false
				break
			}
		}
	}
	if isGuaranteed &&
		len(requests) == len(limits) {
		return v1.PodQOSGuaranteed
	}
	return v1.PodQOSBurstable
}

func GetAssemblyFactoryQOS(assembly *v1.AssemblyFactory) v1.AssemblyQOSClass {
	return v1.AssemblyQOSBurstable
}

// GetAssemblyQOS returns the QoS class of a assembly.
// A assembly is besteffort if none of its containers have specified any requests or limits.
// A assembly is guaranteed only when requests and limits are specified for all the containers and they are equal.
// A assembly is burstable if limits and requests do not match across all containers.
func GetAssemblyQOS(assembly *v1.Assembly) v1.AssemblyQOSClass {
	// requests := v1.ResourceList{}
	// limits := v1.ResourceList{}
	// zeroQuantity := resource.MustParse("0")
	// isGuaranteed := true
	// for _, container := range pod.Spec.Containers {
	// 	// process requests
	// 	for name, quantity := range container.Resources.Requests {
	// 		if !supportedQoSComputeResources.Has(string(name)) {
	// 			continue
	// 		}
	// 		if quantity.Cmp(zeroQuantity) == 1 {
	// 			delta := quantity.Copy()
	// 			if _, exists := requests[name]; !exists {
	// 				requests[name] = *delta
	// 			} else {
	// 				delta.Add(requests[name])
	// 				requests[name] = *delta
	// 			}
	// 		}
	// 	}
	// 	// process limits
	// 	qosLimitsFound := sets.NewString()
	// 	for name, quantity := range container.Resources.Limits {
	// 		if !supportedQoSComputeResources.Has(string(name)) {
	// 			continue
	// 		}
	// 		if quantity.Cmp(zeroQuantity) == 1 {
	// 			qosLimitsFound.Insert(string(name))
	// 			delta := quantity.Copy()
	// 			if _, exists := limits[name]; !exists {
	// 				limits[name] = *delta
	// 			} else {
	// 				delta.Add(limits[name])
	// 				limits[name] = *delta
	// 			}
	// 		}
	// 	}
	//
	// 	if len(qosLimitsFound) != len(supportedQoSComputeResources) {
	// 		isGuaranteed = false
	// 	}
	// }
	// if len(requests) == 0 && len(limits) == 0 {
	// 	return v1.AssemblyQOSBestEffort
	// }
	// // Check is requests match limits for all resources.
	// if isGuaranteed {
	// 	for name, req := range requests {
	// 		if lim, exists := limits[name]; !exists || lim.Cmp(req) != 0 {
	// 			isGuaranteed = false
	// 			break
	// 		}
	// 	}
	// }
	// if isGuaranteed &&
	// 	len(requests) == len(limits) {
	// 	return v1.AssemblyQOSGuaranteed
	// }
	return v1.AssemblyQOSBurstable
}
