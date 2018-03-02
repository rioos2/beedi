/* Copyright (c) 2018 Rio Advancement Inc. */

package dns

import (
	"gitlab.com/rioos/beedi/pkg/api/endpoints"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"testing"
)

func NewTestEndpointsFlattenerMap(t *testing.T) map[string]endpoints.EndpointsFlattener {
	subset := corev1.EndpointSubset{
		Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv4, IP: "192.168.0.110", ProtocolVersion: "v4", MacAddress: "00:0a:95:9d:68:14"}, {Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:4", ProtocolVersion: "v6", MacAddress: "00:0a:95:9d:68:14"}},
		EndpointPorts: []corev1.EndpointPort{{Port: "7777", Protocol: "http"}, {Port: "8888", Protocol: "http"}},
	}

	flattener := endpoints.RepackSubsets(subset, []string{nv1.NetworkPrivateIPv4})

	flattenerMap := map[string]endpoints.EndpointsFlattener{
		"A001": flattener,
	}
	return flattenerMap
}
