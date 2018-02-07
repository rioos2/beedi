// Copyright (c) 2018 Rio Advancement Inc.

package priorities

import (
	"fmt"

	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
)

func CalculateNodePreferAvoidAssemblysPriorityMap(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (schedulerapi.HostPriority, error) {
	node := nodeInfo.Node()
	if node == nil {
		return schedulerapi.HostPriority{}, fmt.Errorf("node not found")
	}

	controllerRef := priorityutil.GetControllerRef(assemblyfactory)
	if controllerRef != nil {
		// Ignore assemblys that are owned by other controller than ReplicationController
		// or ReplicaSet.
		if controllerRef.Kind != "ReplicationController" && controllerRef.Kind != "ReplicaSet" {
			controllerRef = nil
		}
	}
	if controllerRef == nil {
		return schedulerapi.HostPriority{Host: node.Name, Score: 10}, nil
	}

	avoids, err := v1helper.GetAvoidAssemblysFromNodeAnnotations(node.Annotations)
	if err != nil {
		// If we cannot get annotation, assume it's schedulable there.
		return schedulerapi.HostPriority{Host: node.Name, Score: 10}, nil
	}
	for i := range avoids.PreferAvoidAssemblys {
		avoid := &avoids.PreferAvoidAssemblys[i]
		if avoid.AssemblySignature.AssemblyController.Kind == controllerRef.Kind && avoid.AssemblySignature.AssemblyController.UID == controllerRef.UID {
			return schedulerapi.HostPriority{Host: node.Name, Score: 0}, nil
		}
	}
	return schedulerapi.HostPriority{Host: node.Name, Score: 10}, nil
}
