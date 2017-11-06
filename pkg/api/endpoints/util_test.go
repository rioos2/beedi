/* Copyright (c) 2017 RioCorp Inc.*/

package endpoints

import (
	"fmt"
	"github.com/davecgh/go-spew/spew"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"reflect"
	"testing"
	// "github.com/stretchr/testify/assert"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
)

const (
	IPv4 = "v4"
	IPv6 = "v6"
)

func (a addressSet) append(port corev1.EndpointPort, addr []corev1.EndpointAddress) addressSet {
	fmt.Println("Port: ", port)
	fmt.Println("Address : ", addr)
	a[port] = addr
	return a
}

func newAddressSet() addressSet {
	return addressSet{}
}

func TestPackSubsets(t *testing.T) {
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
			expect: newAddressSet().append(
				corev1.EndpointPort{Port: "111"},
				[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "1.2.3.4"}}),
		}, {
			name: "one set, one ip, one port (IPv6)",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: newAddressSet().append(
				corev1.EndpointPort{Port: "111"},
				[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:4"}},
			),
		}, {
			name: "two sets, two ip,  two ports (IPv4)",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv4, IP: "1.2.3.4"}, {Name: nv1.NetworkPrivateIPv4, IP: "5.6.7.8"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}, {Port: "222"}},
			}},
			expect: newAddressSet().append(
				corev1.EndpointPort{Port: "111"},
				[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "1.2.3.4"}, corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "5.6.7.8"}}).
				append(corev1.EndpointPort{Port: "222"},
					[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "1.2.3.4"}, corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv4, IP: "5.6.7.8"}}),
		}, {
			name: "two sets, two ip,  two ports (IPv6)",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPv6, IP: "beef::1.2.3.4"}, {Name: nv1.NetworkPrivateIPv6, IP: "beef::5.6.7.8"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}, {Port: "222"}},
			}},
			expect: newAddressSet().append(
				corev1.EndpointPort{Port: "111"},
				[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv6, IP: "beef::1.2.3.4"}, corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv6, IP: "beef::5.6.7.8"}}).
				append(corev1.EndpointPort{Port: "222"},
					[]corev1.EndpointAddress{corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv6, IP: "beef::1.2.3.4"}, corev1.EndpointAddress{Name: nv1.NetworkPrivateIPv6, IP: "beef::5.6.7.8"}}),
		},
	}
	for _, tc := range testCases {
		for _, subset := range tc.given {
			result := RepackSubsets(subset, nv1.NetworkPrivateTypes)
			resflat := result.Flatten()
			for k, v := range resflat {
				fmt.Println("%#v \n", k)
				fmt.Println("%#v \n", v)
			}
			if !reflect.DeepEqual(resflat, tc.expect) {
				t.Errorf("case %q: expected %s, got %s", tc.name, spew.Sprintf("%#v", tc.expect), spew.Sprintf("%#v", resflat))
			}
		}
	}
}
