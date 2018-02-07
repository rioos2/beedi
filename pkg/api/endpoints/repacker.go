/* Copyright (c) 2018 Rio Advancement Inc.*/

package endpoints

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
)

///Responsible for repacking EndpointsSubset to several EndpointsAddressGroups.
///Refer util for the format of EndpointAddressGroup structure.
type RepackEndpoints interface {
	Repack(id string, prefix []string) (EndpointsAddressGroups, error)
}

type repackEndpoints struct {
	clientset clientset.Interface
}

func NewRepackEndpoints(clientset clientset.Interface) *repackEndpoints {
	return &repackEndpoints{
		clientset: clientset,
	}
}

func (r *repackEndpoints) Repack(id string, prefix []string) (map[string]EndpointsFlattener, error) {
	flatterns := make(map[string]EndpointsFlattener, 0)
	assemblyList, err := r.clientset.CoreV1().AssemblyFactorys().Describe(id)
	if err != nil {
		return nil, err
	}

	for _, assembly := range assemblyList.Items {
		if repacked := RepackSubsets(assembly.Spec.Endpoints.Subsets, prefix); repacked != nil {
			flatterns[assembly.Id] = repacked
		}
	}

	if len(flatterns) == 0 {
		return nil, fmt.Errorf("EndpointSubsets is Empty")
	}

	return flatterns, err
}
