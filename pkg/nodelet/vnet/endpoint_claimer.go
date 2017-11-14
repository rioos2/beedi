//Copyright 2017 The RioCorp Inc

package vnet

import (
	"fmt"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type EndpointClaimer struct {
	apiclient clientset.Interface
}

func NewEndpointClaimer(apiclient clientset.Interface) EndpointClaimer {
	return EndpointClaimer{
		apiclient: apiclient,
	}
}

func (ep EndpointClaimer) Claim(assembly *corev1.Assembly, ipassigner map[string][]string) error {
	endpoint := &corev1.Endpoints{}
	if len(ipassigner) <= 0 {
		return fmt.Errorf("no networks found to add ips")
	}
  endpoint = newEndpoint(assembly)
  addresses := []corev1.EndpointAddress{}

	for networkType, ips := range ipassigner {
		for _, ip := range ips {
      addr := corev1.EndpointAddress{
        Name:            networkType,
        ProtocolVersion: calcProtocolVersion(networkType),
        IP:              ip,
      },
      addresses = append(addresses, addr)
		}
	}
 endpoint.Subsets.Addresses = addresses

	_, err := ep.apiclient.CoreV1().Endpoints("").Create(endpoint)
	if err != nil {
    return fmt.Errorf("Endpoint not created, err:%v", err)
	}
	return nil
}

func calcProtocolVersion(networkType string) string {
	var iptype string
	if slice.ContainsString(nv1.NetworkPrivateTypes, networkType) {
		iptype = nv1.IP4Version
	} else {
		iptype = nv1.IP6Version
	}
	return iptype
}

func newEndpoint(assembly *corev1.Assembly) *corev1.Endpoints {
	BlockOwnerDeletion := true
	endpoint := &corev1.Endpoints{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Endpoints",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion:         "v1",
				BlockOwnerDeletion: &BlockOwnerDeletion,
				Kind:               "Endpoints",
				Name:               "",
				UID:                "",
			},
			},
			Annotations: map[string]string{"rioos.io/endpoint": ""},
			Labels:      map[string]string{"group": "development", "key2": "value2"},
		},
		TargetRef: assembly.Id,
		Subsets: corev1.EndpointSubset{
			UnReadyAddresses: []corev1.EndpointAddress{{
				Name:            "",
				ProtocolVersion: "",
				IP:              "",
			},
			},
			EndpointPorts: []corev1.EndpointPort{{
				Name:     "",
				Port:     "",
				Protocol: "",
			},
			},
		},
	}
	return endpoint
}
