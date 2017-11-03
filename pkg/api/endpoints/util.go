/*
Copyright 2017 The RioOS Authors.
*/

package endpoints

import (
	// "bytes"
	// "sort"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

type addressSet map[corev1.EndpointPort][]corev1.EndpointAddress


//This is a map of  group names -> (map of ports -> addresses)
//                         group_name: private_ipv4         group_name:public_ipv4
//                                |                                |
//                          *------------*                   *------------*
//                          |            |                   |            |
//                        Port=8000     Port=9000           Port=8000     Port=9000
//                (x.ip, y.ip, z.ip)    (a.ip, b.ip, c.ip)  (x.ip, y.ip, z.ip)    (a.ip, b.ip, c.ip)
type EndpointsAddressGroups map[string]addressSet

//the final results are stored here.
type EndpointsSubsetPorted struct {
	ready   *EndpointsAddressGroups
	unready *EndpointsAddressGroups
}

type EndpointsFlattener interface {
	Ready() *EndpointsAddressGroups
	Unready() *EndpointsAddressGroups
	//flattens a ready group.
	Flatten() addressSet
}

func (ep *EndpointsSubsetPorted) Ready() *EndpointsAddressGroups {
	return ep.ready
}

func (ep *EndpointsSubsetPorted) Unready() *EndpointsAddressGroups {
	return ep.unready
}

//flattens to a ready map of (groupname -> map(port, []endpointaddress)) to
//                           port -> []endpointaddress
func (ep *EndpointsSubsetPorted) Flatten() addressSet {
	flattened := addressSet{}
	for _, v := range *ep.ready {
		for p, addr := range v {
			old := flattened[p]
			if old != nil {
				old = append(old, addr...)
			}
			flattened[p] = old
		}
	}
	return flattened
}

// RepackSubsets takes a slice of EndpointSubset objects, expands it to the full
// representation, and then repacks that into the ports/addresses based on a prefix
// Refer the EndpointsAddressGroups struct for more information.
func RepackSubsets(subset corev1.EndpointSubset, prefix []string) EndpointsFlattener {
	readyGroups := &EndpointsAddressGroups{}
	unreadyGroups := &EndpointsAddressGroups{}
	portToAddrReadyMap := addressSet{}
	portToAddrUnReadyMap := addressSet{}
		for _, port := range subset.EndpointPorts {
			for k := range subset.Addresses {
				mapAddressByPort(prefix, &subset.Addresses[k], port,
					portToAddrReadyMap,
					readyGroups)
			}
			for k := range subset.UnReadyAddresses {
				mapAddressByPort(prefix, &subset.UnReadyAddresses[k], port,
					portToAddrUnReadyMap, unreadyGroups)
			}
		}
	return &EndpointsSubsetPorted{ready: readyGroups, unready: unreadyGroups}
}

// mapAddressByPort adds an address into a map by its ports, registering the address to its ports.
// the changes are recorded in portToAddrReadyMap
func mapAddressByPort(prefix []string, addr *corev1.EndpointAddress, port corev1.EndpointPort, portToAddrMap addressSet,
	groupToPortAddrMap *EndpointsAddressGroups) {

	if !slice.ContainsString(prefix, addr.Name) {
		return
	}

	// Remember that this port maps to an array of address.
	if _, found := portToAddrMap[port]; !found {
		portToAddrMap[port] = make([]corev1.EndpointAddress, 0)
	}

	// if we have not yet recorded this port for this address, or if the previous
	// state was ready, write the current ready state. not ready always trumps
	// ready.
	if found := portToAddrMap[port]; len(found) >= 0 {
		portToAddrMap[port] = append(portToAddrMap[port], *addr)
	}

	//since we keep the copies in portToAddrReadyMap, we just replace the "Name key in the group map"
	(*groupToPortAddrMap)[addr.Name] = portToAddrMap
}
