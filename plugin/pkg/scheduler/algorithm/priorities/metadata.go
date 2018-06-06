// Copyright (c) 2018 Rio Advancement Inc.

package priorities

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
)

// priorityMetadata is a type that is passed as metadata for priority functions
type priorityMetadata struct {
	nonZeroRequest      *schedulercache.Resource
	assemblyTolerations []v1.Toleration
	affinity            *v1.Affinity
}

// PriorityMetadata is a MetadataProducer.  Node info can be nil.
func PriorityMetadata(factory *v1.CommonFactory, nodeNameToInfo map[string]*schedulercache.NodeInfo) interface{} {
	// If we cannot compute metadata, just return nil
	if factory == nil {
		return nil
	}
	tolerationsPreferNoSchedule := getAllTolerationPreferNoSchedule(factory.Spec.Tolerations)
	return &priorityMetadata{
		nonZeroRequest:      getNonZeroRequests(factory),
		assemblyTolerations: tolerationsPreferNoSchedule,
		affinity:            factory.Spec.Affinity,
	}
}
