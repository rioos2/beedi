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

type ServiceUpdate struct {
	apiclient clientset.Interface
	service   *corev1.Service
}

func NewServiceUpdate(apiclient clientset.Interface, service *corev1.Service) ServiceUpdate {
	return ServiceUpdate{
		apiclient: apiclient,
		service:   service,
	}
}

func NewEndpointClaimer(apiclient clientset.Interface) EndpointClaimer {
	return EndpointClaimer{
		apiclient: apiclient,
	}
}

func (ep EndpointClaimer) Claim(assembly *corev1.Assembly, netMaps []*NetworkMapping) error {
	s := ServiceUpdate{}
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
	s.updateService(assembly)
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

func (s ServiceUpdate) updateService(assembly *corev1.Assembly) error {
	var factory_id string
	af := &corev1.AssemblyFactory{}
	for _, owner := range assembly.ObjectMeta.GetOwnerReferences() {
		if owner.Kind == "AssemblyFactory" {
			factory_id = owner.UID
		}
	}

	af, _ = s.apiclient.CoreV1().AssemblyFactorys().Get(factory_id, metav1.GetOptions{})
	s.updateData(af.Spec.Service)
	return nil
}

func (su ServiceUpdate) updateData(s *corev1.Service) error {
	status := &corev1.ServiceCondition{
		ConditionType: corev1.DnsCreated,
		Status:        corev1.ConditionFalse,
		Reason:        "ServiceDnsCreating",
		Message:       "Dns is creating",
	}
	done := ser.UpdateServiceCondition(&su.service.Status, status)

	if done {
		_, err := su.apiclient.CoreV1().Services().Update(su.service)
		if err != nil {
			return fmt.Errorf("Service not updated, err:%v", err)
		}
	}
	return nil
}
