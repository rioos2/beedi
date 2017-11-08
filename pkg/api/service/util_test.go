// Copyright (c) 2017 RioCorp Inc.

package service

import (
	"testing"

	"fmt"
	"strings"

	"gitlab.com/rioos/beedi/pkg/api"
	netsets "gitlab.com/rioos/beedi/pkg/util/net/sets"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"

	"github.com/davecgh/go-spew/spew"
)

func TestGetLoadBalancerSourceRanges(t *testing.T) {
	checkError := func(v string) {
		annotations := make(map[string]string)
		annotations[api.AnnotationLoadBalancerSourceRangesKey] = v
		svc := api.Service{}
		svc.Annotations = annotations
		_, err := GetLoadBalancerSourceRanges(&svc)
		if err == nil {
			t.Errorf("Expected error parsing: %q", v)
		}
		svc = api.Service{}
		svc.Spec.LoadBalancerSourceRanges = strings.Split(v, ",")
		_, err = GetLoadBalancerSourceRanges(&svc)
		if err == nil {
			t.Errorf("Expected error parsing: %q", v)
		}
	}
	checkError("10.0.0.1/33")
	checkError("foo.bar")
	checkError("10.0.0.1/32,*")
	checkError("10.0.0.1/32,")
	checkError("10.0.0.1/32, ")
	checkError("10.0.0.1")

	checkOK := func(v string) netsets.IPNet {
		annotations := make(map[string]string)
		annotations[api.AnnotationLoadBalancerSourceRangesKey] = v
		svc := api.Service{}
		svc.Annotations = annotations
		cidrs, err := GetLoadBalancerSourceRanges(&svc)
		if err != nil {
			t.Errorf("Unexpected error parsing: %q", v)
		}
		svc = api.Service{}
		svc.Spec.LoadBalancerSourceRanges = strings.Split(v, ",")
		cidrs, err = GetLoadBalancerSourceRanges(&svc)
		if err != nil {
			t.Errorf("Unexpected error parsing: %q", v)
		}
		return cidrs
	}
	cidrs := checkOK("192.168.0.1/32")
	if len(cidrs) != 1 {
		t.Errorf("Expected exactly one CIDR: %v", cidrs.StringSlice())
	}
	cidrs = checkOK("192.168.0.1/32,192.168.0.1/32")
	if len(cidrs) != 1 {
		t.Errorf("Expected exactly one CIDR (after de-dup): %v", cidrs.StringSlice())
	}
	cidrs = checkOK("192.168.0.1/32,192.168.0.2/32")
	if len(cidrs) != 2 {
		t.Errorf("Expected two CIDRs: %v", cidrs.StringSlice())
	}
	cidrs = checkOK("  192.168.0.1/32 , 192.168.0.2/32   ")
	if len(cidrs) != 2 {
		t.Errorf("Expected two CIDRs: %v", cidrs.StringSlice())
	}
	// check LoadBalancerSourceRanges not specified
	svc := api.Service{}
	cidrs, err := GetLoadBalancerSourceRanges(&svc)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(cidrs) != 1 {
		t.Errorf("Expected exactly one CIDR: %v", cidrs.StringSlice())
	}
	if !IsAllowAll(cidrs) {
		t.Errorf("Expected default to be allow-all: %v", cidrs.StringSlice())
	}
	// check SourceRanges annotation is empty
	annotations := make(map[string]string)
	annotations[api.AnnotationLoadBalancerSourceRangesKey] = ""
	svc = api.Service{}
	svc.Annotations = annotations
	cidrs, err = GetLoadBalancerSourceRanges(&svc)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(cidrs) != 1 {
		t.Errorf("Expected exactly one CIDR: %v", cidrs.StringSlice())
	}
	if !IsAllowAll(cidrs) {
		t.Errorf("Expected default to be allow-all: %v", cidrs.StringSlice())
	}
}

func TestAllowAll(t *testing.T) {
	checkAllowAll := func(allowAll bool, cidrs ...string) {
		ipnets, err := netsets.ParseIPNets(cidrs...)
		if err != nil {
			t.Errorf("Unexpected error parsing cidrs: %v", cidrs)
		}
		if allowAll != IsAllowAll(ipnets) {
			t.Errorf("IsAllowAll did not return expected value for %v", cidrs)
		}
	}
	checkAllowAll(false, "10.0.0.1/32")
	checkAllowAll(false, "10.0.0.1/32", "10.0.0.2/32")
	checkAllowAll(false, "10.0.0.1/32", "10.0.0.1/32")

	checkAllowAll(true, "0.0.0.0/0")
	checkAllowAll(true, "192.168.0.0/0")
	checkAllowAll(true, "192.168.0.1/32", "0.0.0.0/0")
}

func TestRequestsOnlyLocalTraffic(t *testing.T) {
	checkRequestsOnlyLocalTraffic := func(requestsOnlyLocalTraffic bool, service *api.Service) {
		res := RequestsOnlyLocalTraffic(service)
		if res != requestsOnlyLocalTraffic {
			t.Errorf("Expected requests OnlyLocal traffic = %v, got %v",
				requestsOnlyLocalTraffic, res)
		}
	}

	checkRequestsOnlyLocalTraffic(false, &api.Service{})
	checkRequestsOnlyLocalTraffic(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeClusterIP,
		},
	})
	checkRequestsOnlyLocalTraffic(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeNodePort,
		},
	})
	checkRequestsOnlyLocalTraffic(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeNodePort,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
		},
	})
	checkRequestsOnlyLocalTraffic(true, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeNodePort,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeLocal,
		},
	})
	checkRequestsOnlyLocalTraffic(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
		},
	})
	checkRequestsOnlyLocalTraffic(true, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeLocal,
		},
	})
}

func TestNeedsHealthCheck(t *testing.T) {
	checkNeedsHealthCheck := func(needsHealthCheck bool, service *api.Service) {
		res := NeedsHealthCheck(service)
		if res != needsHealthCheck {
			t.Errorf("Expected needs health check = %v, got %v",
				needsHealthCheck, res)
		}
	}

	checkNeedsHealthCheck(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeClusterIP,
		},
	})
	checkNeedsHealthCheck(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeNodePort,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
		},
	})
	checkNeedsHealthCheck(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeNodePort,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeLocal,
		},
	})
	checkNeedsHealthCheck(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
		},
	})
	checkNeedsHealthCheck(true, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeLocal,
		},
	})

	checkNeedsHealthCheck(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
		},
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				api.BetaAnnotationExternalTraffic: "invalid",
			},
		},
	})
	checkNeedsHealthCheck(false, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
		},
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				api.BetaAnnotationExternalTraffic: api.AnnotationValueExternalTrafficGlobal,
			},
		},
	})
	checkNeedsHealthCheck(true, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
		},
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				api.BetaAnnotationExternalTraffic: api.AnnotationValueExternalTrafficLocal,
			},
		},
	})
}

func TestGetServiceHealthCheckNodePort(t *testing.T) {
	checkGetServiceHealthCheckNodePort := func(healthCheckNodePort int32, service *api.Service) {
		res := GetServiceHealthCheckNodePort(service)
		if res != healthCheckNodePort {
			t.Errorf("Expected health check node port = %v, got %v",
				healthCheckNodePort, res)
		}
	}

	checkGetServiceHealthCheckNodePort(0, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeClusterIP,
		},
	})
	checkGetServiceHealthCheckNodePort(0, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeNodePort,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
		},
	})
	checkGetServiceHealthCheckNodePort(0, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
		},
	})
	checkGetServiceHealthCheckNodePort(34567, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
			ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeLocal,
			HealthCheckNodePort:   int32(34567),
		},
	})
	checkGetServiceHealthCheckNodePort(34567, &api.Service{
		Spec: api.ServiceSpec{
			Type: api.ServiceTypeLoadBalancer,
		},
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				api.BetaAnnotationExternalTraffic:     api.AnnotationValueExternalTrafficLocal,
				api.BetaAnnotationHealthCheckNodePort: "34567",
			},
		},
	})
}

func TestClearExternalTrafficPolicy(t *testing.T) {
	testCases := []struct {
		inputService *api.Service
	}{
		// First class fields cases.
		{
			&api.Service{
				Spec: api.ServiceSpec{
					Type: api.ServiceTypeClusterIP,
					ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
				},
			},
		},
		// Beta annotations cases.
		{
			&api.Service{
				Spec: api.ServiceSpec{
					Type: api.ServiceTypeClusterIP,
				},
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						api.BetaAnnotationExternalTraffic: api.AnnotationValueExternalTrafficLocal,
					},
				},
			},
		},
	}

	for i, tc := range testCases {
		ClearExternalTrafficPolicy(tc.inputService)
		if _, ok := tc.inputService.Annotations[api.BetaAnnotationExternalTraffic]; ok ||
			tc.inputService.Spec.ExternalTrafficPolicy != "" {
			t.Errorf("%v: failed to clear ExternalTrafficPolicy", i)
			spew.Dump(tc)
		}
	}
}

func TestSetServiceHealthCheckNodePort(t *testing.T) {
	testCases := []struct {
		inputService *api.Service
		hcNodePort   int32
		beta         bool
	}{
		// First class fields cases.
		{
			&api.Service{
				Spec: api.ServiceSpec{
					Type: api.ServiceTypeClusterIP,
					ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
				},
			},
			30012,
			false,
		},
		{
			&api.Service{
				Spec: api.ServiceSpec{
					Type: api.ServiceTypeClusterIP,
					ExternalTrafficPolicy: api.ServiceExternalTrafficPolicyTypeCluster,
				},
			},
			0,
			false,
		},
		// Beta annotations cases.
		{
			&api.Service{
				Spec: api.ServiceSpec{
					Type: api.ServiceTypeClusterIP,
				},
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						api.BetaAnnotationExternalTraffic: api.AnnotationValueExternalTrafficGlobal,
					},
				},
			},
			30012,
			true,
		},
		{
			&api.Service{
				Spec: api.ServiceSpec{
					Type: api.ServiceTypeClusterIP,
				},
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						api.BetaAnnotationExternalTraffic: api.AnnotationValueExternalTrafficGlobal,
					},
				},
			},
			0,
			true,
		},
	}

	for i, tc := range testCases {
		SetServiceHealthCheckNodePort(tc.inputService, tc.hcNodePort)
		if !tc.beta {
			if tc.inputService.Spec.HealthCheckNodePort != tc.hcNodePort {
				t.Errorf("%v: got HealthCheckNodePort %v, want %v", i, tc.inputService.Spec.HealthCheckNodePort, tc.hcNodePort)
			}
		} else {
			l, ok := tc.inputService.Annotations[api.BetaAnnotationHealthCheckNodePort]
			if tc.hcNodePort == 0 {
				if ok {
					t.Errorf("%v: HealthCheckNodePort set, want it to be cleared", i)
				}
			} else {
				if !ok {
					t.Errorf("%v: HealthCheckNodePort unset, want %v", i, tc.hcNodePort)
				} else if l != fmt.Sprintf("%v", tc.hcNodePort) {
					t.Errorf("%v: got HealthCheckNodePort %v, want %v", i, l, tc.hcNodePort)
				}
			}
		}
	}
}

// func newService(now metav1.Time, ready bool, beforeSec int) *v1.Assembly {
// 	conditionStatus := v1.ConditionFalse
// 	if ready {
// 		conditionStatus = v1.ConditionTrue
// 	}
// 	return &v1.Service{
// 		Status: v1.ServiceStatus{
// 			Conditions: []v1.ServiceCondition{
// 				{
// 					Type:               v1.ServiceFrontEndReady,
// 					LastTransitionTime: metav1.NewTime(now.Time.Add(-1 * time.Duration(beforeSec) * time.Second)),
// 					Status:             conditionStatus,
// 				},
// 			},
// 		},
// 	}
// }
//
// func TestIsFrontEndAvailable(t *testing.T) {
// 	now := metav1.Now()
// 	tests := []struct {
// 		assembly             *v1.Service
// 		minReadySeconds int32
// 		expected        bool
// 	}{
// 		{
// 			assembly:             newService(now, false, 0),
// 			minReadySeconds: 0,
// 			expected:        false,
// 		},
// 		{
// 			assembly:             newAssembly(now, true, 0),
// 			minReadySeconds: 1,
// 			expected:        false,
// 		},
// 		{
// 			assembly:             newService(now, true, 0),
// 			minReadySeconds: 0,
// 			expected:        true,
// 		},
// 		{
// 			assembly:             newService(now, true, 51),
// 			minReadySeconds: 50,
// 			expected:        true,
// 		},
// 	}
//
// 	for i, test := range tests {
// 		isAvailable := IsFrontEndAvailable(test.assembly, test.minReadySeconds, now)
// 		if isAvailable != test.expected {
// 			t.Errorf("[tc #%d] expected available assembly: %t, got: %t", i, test.expected, isAvailable)
// 		}
// 	}
// }
