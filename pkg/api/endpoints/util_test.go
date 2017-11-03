/* Copyright (c) 2017 RioCorp Inc.*/

package endpoints

import (
	// "reflect"
	 "fmt"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"testing"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "github.com/stretchr/testify/assert"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	// "github.com/davecgh/go-spew/spew"
)

const (
	IPv4 = "v4"
	IPv6 = "v6"
)

// func podRef(uid string) *corev1.ObjectReference {
// 	ref := corev1.ObjectReference{UID: types.UID(uid)}
// 	return &ref
// }

func TestPackSubsets(t *testing.T) {
	// The downside of table-driven tests is that some things have to live outside the table.
	// fooObjRef := corev1.ObjectReference{Name: "foo"}
	// barObjRef := corev1.ObjectReference{Name: "bar"}

	testCases := []struct {
		name   string
		given  []corev1.EndpointSubset
		expect []corev1.EndpointSubset
	} {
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
			name: "one set, one ip, one port",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPV4, IP: "1.2.3.4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: addressSet { [corev1.EndpointPort{Port: "111"}: []corev1.EndpointAddress{{Name: nv1.NetworkPrivateIPV4, IP: "1.2.3.4"}}] },
		}	
		/*, {
			name: "one set, one ip, one port (IPv6)",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{IP: "beef::1:2:3:4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{IP: "beef::1:2:3:4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
		}, {
			name: "one set, one notReady ip, one port",
			given: []corev1.EndpointSubset{{
				UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
				EndpointPorts:    []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: []corev1.EndpointSubset{{
				UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
				EndpointPorts:    []corev1.EndpointPort{{Port: "111"}},
			}},
		}, {
			name: "one set, one ip, one UID, one port",
			given: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{IP: "1.2.3.4", ProtocolVersion: "IPv4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: []corev1.EndpointSubset{{
				Addresses:     []corev1.EndpointAddress{{IP: "1.2.3.4", ProtocolVersion: "IPv4"}},
				EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
			}},
		}, {
			name: "one set, one notReady ip, one UID, one port",
			given: []corev1.EndpointSubset{{
				UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", ProtocolVersion: "IPv4"}},
				EndpointPorts:    []corev1.EndpointPort{{Port: "111"}},
			}},
			expect: []corev1.EndpointSubset{{
				UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", ProtocolVersion: "IPv4"}},
				EndpointPorts:    []corev1.EndpointPort{{Port: "111"}},
			}},
		},
		// {
		// 	name: "one set, one ip, empty UID, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, one notReady ip, empty UID, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("")}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("")}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, two ips, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}, {IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}, {IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, two mixed ips, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses:         []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses:         []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, two duplicate ips, one port, notReady is covered by ready",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses:         []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, one ip, two ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}, {Port: 222}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}, {Port: 222}},
		// 	}},
		// }, {
		// 	name: "one set, dup ips, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}, {IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, dup ips, one port (IPv6)",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "beef::1"}, {IP: "beef::1"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "beef::1"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, dup ips with target-refs, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4", TargetRef: &fooObjRef},
		// 			{IP: "1.2.3.4", TargetRef: &barObjRef},
		// 		},
		// 		EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: &fooObjRef}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, dup mixed ips with target-refs, one port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4", TargetRef: &fooObjRef},
		// 		},
		// 		UnReadyAddresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4", TargetRef: &barObjRef},
		// 		},
		// 		EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		// finding the same address twice is considered an error on input, only the first address+port
		// 		// reference is preserved
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: &fooObjRef}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "one set, one ip, dup ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}, {Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two sets, dup ip, dup port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two sets, dup mixed ip, dup port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two sets, dup ip, two ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 222}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}, {Port: 222}},
		// 	}},
		// }, {
		// 	name: "two sets, dup ip, dup uids, two ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 222}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}, {Port: 222}},
		// 	}},
		// }, {
		// 	name: "two sets, dup mixed ip, dup uids, two ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: 222}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: 222}},
		// 	}},
		// }, {
		// 	name: "two sets, two ips, dup port",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}, {IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two set, dup ip, two uids, dup ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-2")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4", TargetRef: podRef("uid-1")},
		// 			{IP: "1.2.3.4", TargetRef: podRef("uid-2")},
		// 		},
		// 		EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two set, dup ip, with and without uid, dup ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-2")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4"},
		// 			{IP: "1.2.3.4", TargetRef: podRef("uid-2")},
		// 		},
		// 		EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two sets, two ips, two dup ip with uid, dup port, wrong order",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "5.6.7.8", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4"},
		// 			{IP: "1.2.3.4", TargetRef: podRef("uid-1")},
		// 			{IP: "5.6.7.8"},
		// 			{IP: "5.6.7.8", TargetRef: podRef("uid-1")},
		// 		},
		// 		EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two sets, two mixed ips, two dup ip with uid, dup port, wrong order, ends up with split addresses",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "5.6.7.8", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4", TargetRef: podRef("uid-1")}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{
		// 			{IP: "5.6.7.8"},
		// 		},
		// 		UnReadyAddresses: []corev1.EndpointAddress{
		// 			{IP: "1.2.3.4"},
		// 			{IP: "1.2.3.4", TargetRef: podRef("uid-1")},
		// 			{IP: "5.6.7.8", TargetRef: podRef("uid-1")},
		// 		},
		// 		EndpointPorts: []corev1.EndpointPort{{Port: "111"}},
		// 	}},
		// }, {
		// 	name: "two sets, two ips, two ports",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 222}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "5.6.7.8"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 222}},
		// 	}},
		// }, {
		// 	name: "four sets, three ips, three ports, jumbled",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.5"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 222}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.6"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.5"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 333}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}, {IP: "1.2.3.6"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.5"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: 222}, {Port: 333}},
		// 	}},
		// }, {
		// 	name: "four sets, three mixed ips, three ports, jumbled",
		// 	given: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.5"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: 222}},
		// 	}, {
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.6"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.5"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: 333}},
		// 	}},
		// 	expect: []corev1.EndpointSubset{{
		// 		Addresses: []corev1.EndpointAddress{{IP: "1.2.3.4"}, {IP: "1.2.3.6"}},
		// 		EndpointPorts:     []corev1.EndpointPort{{Port: "111"}},
		// 	}, {
		// 		UnReadyAddresses: []corev1.EndpointAddress{{IP: "1.2.3.5"}},
		// 		EndpointPorts:             []corev1.EndpointPort{{Port: 222}, {Port: 333}},
		// 	}},
		//	},
		*/
	}

	for _, tc := range testCases {
		for n, subset := range tc.given {
			fmt.Println("--testing %#v\n",n)

			result := RepackSubsets(subset, nv1.NetworkPrivateTypes)
			resflat: = result.Flatten()
			for k, v := range resflat {
				fmt.Println("--- %#v\n",k)
				fmt.Printf("%#v\n", v)	
				fmt.Println("--------- \n",k)
			}
			// assert.Empty(t, result)
			
			// if !reflect.DeepEqual(result, SortSubsets(tc.expect)) {
			// 	t.Errorf("case %q: expected %s, got %s", tc.name, spew.Sprintf("%#v", SortSubsets(tc.expect)), spew.Sprintf("%#v", result))
			// }
		}
	}
}
