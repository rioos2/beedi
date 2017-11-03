/* Copyright (c) 2017 RioCorp Inc.*/

package endpoints

import (
	"fmt"
	corev1 "k8s.io/api/core/v1"
	"reflect"
	"testing"
	// "k8s.io/apimachinery/pkg/types"
	"github.com/davecgh/go-spew/spew"
	"github.com/stretchr/testify/assert"
	nv1 "k8s.io/api/networking/v1"
)

const (
	IPv4 = "v4"
	IPv6 = "v6"
)

// func podRef(uid string) *corev1.ObjectReference {
// 	ref := corev1.ObjectReference{UID: types.UID(uid)}
// 	return &ref
// }

func newAddressSet(port corev1.EndpointPort, addr []corev1.EndpointAddress) addressSet {
	return addressSet{port: addr}
}

func TestPackSubsets(t *testing.T) {
	// The downside of table-driven tests is that some things have to live outside the table.
	testCases := []struct {
		name   string
		given  []corev1.EndpointSubset
		expect addressSet
	}{
		{
			name:   "empty everything",
			given:  []corev1.EndpointSubset{{Addresses: []corev1.EndpointAddress{}, EndpointPorts: []corev1.EndpointPort{}}},
			expect: addressSet{},
		}, {
			name:   "empty addresses",
			given:  []corev1.EndpointSubset{{Addresses: []corev1.EndpointAddress{}, EndpointPorts: []corev1.EndpointPort{{Port: "111"}}}},
			expect: addressSet{},
		}, {
			name:   "empty ports",
			given:  []corev1.EndpointSubset{{Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}}, EndpointPorts: []corev1.EndpointPort{}}},
			expect: addressSet{},
		}, {
			name:   "empty ports",
			given:  []corev1.EndpointSubset{{UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}}, EndpointPorts: []corev1.EndpointPort{}}},
			expect: addressSet{},
		}, {
			name: "one set, one ip, one port (IPv4)",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv4, IP: "1.2.3.4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: newAddressSet(
				corev1.EndpointPort{Port: "111"},
				[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "1.2.3.4"}},
			),
		}, {
			name: "one set, one ip, one port (IPv6)",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: newAddressSet(
				corev1.EndpointPort{Port: "111"},
				[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:4"}},
			),
		},
	}
	for _, tc := range testCases {
		for n, subset := range tc.given {
			fmt.Printf("--testing %#v\n", n)
			result := RepackSubsets(subset, nv1.NetworkPrivateTypes)
			resflat := result.Flatten()
			for k, v := range resflat {
				fmt.Printf("Key %#v\n", k)
				fmt.Printf(" Value %#v\n", v)
				fmt.Println("--------- \n", k)
				assert.Empty(t, v)
			}
			if !reflect.DeepEqual(result, SortSubsets(tc.expect)) {
				t.Errorf("case %q: expected %s, got %s", tc.name, spew.Sprintf("%#v", SortSubsets(tc.expect)), spew.Sprintf("%#v", result))
			}
		}
	}
}
