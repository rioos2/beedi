/* Copyright (c) 2018 Rio Advancement Inc. */

package dns

import (
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"testing"
)

func getFakeProviderAccess(t *testing.T) *ZoneAccess {
	return &ZoneAccess{
		name:     "powerdns",
		endpoint: "http://localhost:8081",
	}
}

func getFakeZoneMap(t *testing.T) (ZonesMap, error) {
	z, _ := NewZoneMapper(getFakeProviderAccess(t), map[string]string{"ASM0001": "levi.megam.io"})
	zm, err := z.Mapped()
	return zm, err
}

func getFakeProviderAccessBad(t *testing.T) *ZoneAccess {
	return &ZoneAccess{
		name:     "power",
		endpoint: "http://localhost:8081",
	}
}

func getTestServiceDnsInitialized(t *testing.T) *corev1.Service {
	Names := make(map[string]string)
	Names["A001"] = "console.megam.io"
	Names["A002"] = "demo.megam.io"
	service := &corev1.Service{
		Spec: corev1.ServiceSpec{
			Selector:       map[string]string{},
			Names:          Names,
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "http://172.17.0.3:8081",
			Type:           corev1.ServiceTypeExternalName,
		},
		Status: corev1.ServiceStatus{
			Conditions: []corev1.ServiceCondition{{
				ConditionType: corev1.ServiceDnsInitialized,
				Status:        corev1.ConditionTrue,
			},
			},
		},
	}
	return service
}
