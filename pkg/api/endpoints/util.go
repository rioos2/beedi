/*
Copyright 2017 The RioOS Authors.
*/

package endpoints

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"hash"
	"sort"

	hashutil "gitlab.com/rioos/beedi/pkg/util/hash"
	corev1 "k8s.io/api/core/v1"
)

type addrReady struct {
	addr  *corev1.EndpointAddress
	ready bool
}

type addressSet map[corev1.EndpointPort][]corev1.EndpointAddress

//This is a map of  ready address group names, with thier ports/addresses
//                         group_name: private_ipv4         group_name:public_ipv4
//                                |                                |
//                          *------------*                   *------------*
//                          |            |                   |            |
//                        Port=8000     Port=9000           Port=8000     Port=9000
//                (x.ip, y.ip, z.ip)    (a.ip, b.ip, c.ip)  (x.ip, y.ip, z.ip)    (a.ip, b.ip, c.ip)
type EndpointsAddressGroups map[string]addressSet

type EndpointsSubsetPorted interface {
	Flatten() addressSet
}

//flattens to a map of (port, []endpointaddress)
func (eg *EndpointsAddressGroups) Flatten() addressSet {
	flattened := addressSet{}
	for _, v := range eg {
		for p, addr := range v {
			old := flattened[p]
			if old != nil {
				old = append(old, addr)
			}
			flattened[p] = old
		}
	}
	return flattened
}

// RepackSubsets takes a slice of EndpointSubset objects, expands it to the full
// representation, and then repacks that into the ports/addresses.
func RepackSubsets(subsets corev1.EndpointSubset, prefix []string) EndpointsSubsetPorted {
	// First map each unique port definition to the sets of addresses that
	// offer it.
	readyGroups := EndpointsAddressGroups{}
	unReadyGroups := EndpointsAddressGroups{}
	portToAddrReadyMap := addressSet{}
	portToAddrUnReadyMap := addressSet{}

	for _, port := range subsets[i].Ports {
		for k := range subsets[i].Addresses {
			mapAddressByPort(&subsets[i].Addresses[k], port,
				portToAddrReadyMap,
				readyGroups)
		}
		for k := range subsets[i].NotReadyAddresses {
			mapAddressByPort(&subsets[i].NotReadyAddresses[k], port,
				portToAddrUnReadyMap, unreadyGroups)
		}
	}
	return EndpointsSubsetPorted{readyPortAddrMap: readyGroups, unreadyGroups: unreadyGroups}
}

// mapAddressByPort adds an address into a map by its ports, registering the address with a unique pointer, a
// and preserving any existing ready state.
// the changes are recorded in portToAddrReadyMap
func mapAddressByPort(addr *api.EndpointAddress, port api.EndpointPort, portToAddrMap addressSet,
	groupToPortAddrMap *EndpointsAddressGroups) {

	if !prefix.Contains(addr.Name) {
		return
	}

	// Remember that this port maps to an array of address.
	if _, found := portToAddrMap[port]; !found {
		portToAddrMap[port] = make([]corev1.EndpointAddress)
	}

	// if we have not yet recorded this port for this address, or if the previous
	// state was ready, write the current ready state. not ready always trumps
	// ready.
	if wasReady, found := portToAddrMap[port][addr]; !found || !wasReady {
		append(portToAddrMap[port], addr)
	}

	//since we keep the copies in portToAddrReadyMap, we just replace the "Name key in the group map"
	groupToPortAddrMap[addr.Name] = portToAddrReadyMap
}
