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
func PriorityMetadata(assemblyfactory *v1.AssemblyFactory, nodeNameToInfo map[string]*schedulercache.NodeInfo) interface{} {
	// If we cannot compute metadata, just return nil
	if assemblyfactory == nil {
		return nil
	}
	tolerationsPreferNoSchedule := getAllTolerationPreferNoSchedule(assemblyfactory.Spec.Tolerations)
	return &priorityMetadata{
		nonZeroRequest:      getNonZeroRequests(assemblyfactory),
		assemblyTolerations: tolerationsPreferNoSchedule,
		affinity:            assemblyfactory.Spec.Affinity,
	}
}
