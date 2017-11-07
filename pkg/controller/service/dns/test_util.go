package dns

import (
  nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
  corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  "gitlab.com/rioos/beedi/pkg/api/endpoints"
  "testing"

)

func NewTestEndpointsFlattenerMap(t *testing.T) map[string]endpoints.EndpointsFlattener {
	subset := corev1.EndpointSubset{
		Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv4, IP: "192.168.2.100", ProtocolVersion: "v4"}},
		EndpointPorts: []corev1.EndpointPort{{Port: "7777",Protocol: "http"}},
	}

	flattener := endpoints.RepackSubsets(subset, []string{nv1.NetworkPrivateIPv4})

	flattenerMap := map[string]endpoints.EndpointsFlattener{
		"ASM001": flattener,
	}
	return flattenerMap
}
