/* Copyright (c) 2017 RioCorp Inc.*/

package endpoints

import (
	corev1 "k8s.io/api/core/v1"
)

type RepackEndpoints interface {
	Repack(id string, prefix []string) (EndpointsAddressGroups, error)
}

type repackEndpoints struct {
	clientset clientset.Interface
}

func NewRepackEndpoints(clientset clientset.Interface) *RepackEndpoints {
	return &repackEndpoints{
		clientset: clientset,
	}
}

func (r *repackEndpoints) Repack(id string, prefix []string) (EndpointsAddressGroups, error) {
	assembly, err := r.clientset.CoreV1().Assemblys().GetServices(id)
	if err != nil {
		return nil, err
	}

	if repacked, err = RepackSubsets(assembly.Endpoints, prefix); repacked != nil {
		return repacked, nil
	}

	return nil, err
}
