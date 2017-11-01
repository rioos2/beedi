/* Copyright (c) 2017 RioCorp Inc.*/

package endpoints

import (
	corev1 "k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
)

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

func (r *repackEndpoints) Repack(id string, prefix []string) (EndpointsFlattener, error) {
	var subsets []corev1.EndpointSubset
	assemblyList, err := r.clientset.CoreV1().Assemblys().GetServices(id)
	if err != nil {
		return nil, err
	}

	for _, assembly := range assemblyList.Items {
		subsets = append(subsets, assembly.Endpoints.Subsets)
	}
	if repacked := RepackSubsets(subsets, prefix); repacked != nil {
		return repacked, nil
	}

	return nil, err
}
