package endpoints

/*
import (
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
"gitlab.com/rioos/beedi/pkg/client/clientset"
)

const (
	Publicv4 string = "public_ipv4"
	Publicv6 string = "public_ipv6"
	Privatev4 string = "private_ipv4"
	Privatev6 string = "private_ipv6"
)

type addressSet map[corev1.EndpointPort][]corev1.EndpointAddress

type UsableEndpoints struct {
	clientset clientset.Interface
	serviceid string
}

EndpointsAddressGroups map[string]addressSet

func NewUsableEndpoints(clientset clientset.Interface) *UsableEndpoints {
	return &UsableEndpoints {
		clientset: clientset,
		serviceid: serviceid,
	}
}

//default filter by READY enum
func (u *UsableEndpoints) FilterReady(serviceid string) []clientv1.EndpointAddress {
	als, err := u.clientset.CoreV1().Assemblys().GetServices(serviceid)
	if err != nil {
		return nil, err
	}

	repackedSubsets := Repack(als.Endpoints)

	if repackedSubsets != nil {
		return repackedSubsets.ReadyAddress
	}

	return nil
}
*/
