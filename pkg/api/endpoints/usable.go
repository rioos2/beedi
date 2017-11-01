/* Copyright (c) 2017 RioCorp Inc.*/

package endpoints

import (
	clientv1 "k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
)

type UsableEndpoints struct {
	clientset clientset.Interface
	serviceid string
}

func NewUsableEndpoints(clientset clientset.Interface, serviceid string) *UsableEndpoints {
	return &UsableEndpoints {
		clientset: clientset,
		serviceid: serviceid,
	}
}

//default filter by READY enum
func (u *UsableEndpoints) FilterReady() []clientv1.EndpointAddress {
	als, err := u.clientset.CoreV1().Assemblys().GetServices(u.serviceid)
	if err != nil {
		return nil, err
	}

	repackedSubsets := RepackSubsets(als.Endpoints)

	if repackedSubsets != nil {
		return repackedSubsets.Addresses
	}

	return nil
}
