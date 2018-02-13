//Copyright (c) 2018 Rio Advancement Inc

package vnet

import (
	"fmt"
	ser "gitlab.com/rioos/beedi/pkg/api/service"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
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

func (ep EndpointClaimer) Claim(assembly *corev1.Assembly, netMaps []*NetworkMapping) error {
	endpoint := &corev1.Endpoints{}
	if len(netMaps) <= 0 {
		return fmt.Errorf("no networks found to add ips")
	}
	endpoint = newEndpoint(assembly)
	addresses := []corev1.EndpointAddress{}

	for _, net := range netMaps {
		addr := corev1.EndpointAddress{
			Name:            net.Name,
			ProtocolVersion: net.NetworkType,
			IP:              net.IP.String(),
		}
		addresses = append(addresses, addr)
	}

	endpoint.Subsets.Addresses = addresses
	_, err := ep.apiclient.CoreV1().Endpoints(assembly.Namespace).Create(endpoint)
	if err != nil {
		return fmt.Errorf("Endpoint not created, err:%v", err)
	}
	ep.updateService(assembly)
	return nil
}

func newEndpoint(assembly *corev1.Assembly) *corev1.Endpoints {
	BlockOwnerDeletion := true
	del := int64(2)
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
				Name:               assembly.Name,
				UID:                assembly.Id,
			},
			},
			Namespace:   assembly.Namespace,
			Annotations: map[string]string{"rioos.sh/endpoint": ""},
			Labels:      map[string]string{"group": "development"},
			DeletionGracePeriodSeconds: &del,
			Finalizers:                 []string{},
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

func (ep EndpointClaimer) updateService(assembly *corev1.Assembly) error {
	factory_id := assembly.ParentId()
	af, _ := ep.apiclient.CoreV1().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
	ep.updateData(af.Spec.Services)
	return nil
}

func (ep EndpointClaimer) updateData(service *[]corev1.Service) error {
	status := &corev1.ServiceCondition{
		ConditionType: corev1.ServiceDnsInitializing,
		Status:        corev1.ConditionTrue,
		Reason:        "ServiceDnsInitializing",
		Message:       "Dns is Initializing",
	}

	for _, s := range *service {
		done := ser.UpdateServiceCondition(&s.Status, status)
		if done {
			_, err := ep.apiclient.CoreV1().Services().Update(&s)
			if err != nil {
				return fmt.Errorf("Service not updated, err:%v", err)
			}
		}
	}
	return nil
}
