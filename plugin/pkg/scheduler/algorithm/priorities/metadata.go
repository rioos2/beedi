// Copyright (c) 2017 RioCorp Inc.

package priorities

import (
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// priorityMetadata is a type that is passed as metadata for priority functions
type priorityMetadata struct {
	nonZeroRequest      *schedulercache.Resource
	assemblyTolerations []v1.Toleration
	affinity            *v1.Affinity
}

// PriorityMetadata is a MetadataProducer.  Node info can be nil.
func PriorityMetadata(assembly *v1.Assembly, nodeNameToInfo map[string]*schedulercache.NodeInfo) interface{} {
	// If we cannot compute metadata, just return nil
	if assembly == nil {
		return nil
	}
	tolerationsPreferNoSchedule := getAllTolerationPreferNoSchedule(assembly.Spec.Tolerations)
	return &priorityMetadata{
		nonZeroRequest:      getNonZeroRequests(assembly),
		assemblyTolerations: tolerationsPreferNoSchedule,
		affinity:            assembly.Spec.Affinity,
	}
}
