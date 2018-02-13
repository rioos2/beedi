/* Copyright (c) 2018 Rio Advancement Inc */

package vnet

import (
	"fmt"
	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"net"
)

// AssemblyNetworkManager is an interface for adding and removing vnets for a given assembly.
type AssemblyNetworkManager interface {
	// Add implements vnet mappings.
	MatchAndAdd(networkMappings *AssemblyNetworkMapping, assembly *corev1.Assembly) error
	// Remove cleans up matching vnet mappings
	MatchAndRemove(networks []rioruntime.Network) error
}

type assemblyNetworkManager struct {
	apiclient     clientset.Interface
	endpointClaim EndpointClaimer
	service ServiceUpdate
	allocatorMaps map[string]*IPAllocator
}

func NewAssemblyNetworkManager(apiclient clientset.Interface) AssemblyNetworkManager {
	service := &corev1.Service{}
	return assemblyNetworkManager{
		apiclient:     apiclient,
		endpointClaim: NewEndpointClaimer(apiclient),
		service: 			 NewServiceUpdate(apiclient, service),
		allocatorMaps: make(map[string]*IPAllocator, 0),
	}
}

func (am assemblyNetworkManager) MatchAndAdd(networkMappings *AssemblyNetworkMapping, assembly *corev1.Assembly) (err error) {
	if networkMappings == nil {
		return fmt.Errorf("no networks found to add ips")
	}
	alloc := &IPAllocator{}
	found := false
	networkBits := make(map[string][]int, 0)

	for _, network := range networkMappings.NetworkMappings {
		if alloc, found = am.allocatorMaps[network.SubnetIPRange]; !found || alloc == nil {
			fmt.Printf("new cluster ip range %s", network.SubnetIPRange)
			glog.V(4).Infof("new cluster ip range %s", network.SubnetIPRange)
			if _, cidr, err := net.ParseCIDR(network.SubnetIPRange); err == nil {
				alloc = NewIPAllocator(am.apiclient, cidr)
				if alloc == nil {
					glog.V(4).Infof("unable to parse subnet ip range (%s) : %v", network.SubnetIPRange, err)
					continue
				}
				am.allocatorMaps[network.SubnetIPRange] = alloc
			} else {
				glog.V(4).Infof("unable to parse subnet ip range (%s) : %v", network.SubnetIPRange, err)
				continue
			}
		}
		selected := false
		for !selected {
			if ip, err := alloc.Allocate(); err != nil {
				// HandleError
				return err
			} else if ip.String() != network.Gateway && !isLocalIP(ip) {
				offset := alloc.Offset(ip)
				if !slice.HasElem(network.UsedBits, offset) {
					networkBits[network.Name] = append(networkBits[network.Name], offset)
					network.IP = ip
					selected = true
					glog.V(4).Infof("allocate new ip[%v] for %s : ", ip, assembly.Name)
					break
				}
			}
		}

	}
	err = am.endpointClaim.Claim(assembly, networkMappings.NetworkMappings)
	if err != nil {
		return err
	}

	return am.updateNetworks(networkBits)
}

func isLocalIP(Ip net.IP) bool {
	mapIPs, _ := nodelet.AllLocalIPsWithoutLoopback()
	for _, ips := range mapIPs {
		for _, ip := range ips {
			if Ip.String() == ip.String() {
				return true
			}
		}
	}
	return false
}

func (am assemblyNetworkManager) MatchAndRemove(networks []rioruntime.Network) (err error) {
	networkBits := make(map[string][]int, 0)
	for _, network := range networks {
		if alloc, found := am.allocatorMaps[network.SubnetIP]; !found || alloc == nil {
			fmt.Printf("no subnet %s registered ", network.SubnetIP)
			continue
		} else {
			if err := alloc.Release(network.IP); err != nil {
				return err
			}
			offset := alloc.Offset(net.ParseIP(network.IP))
			networkBits[network.Id] = append(networkBits[network.Id], offset)
		}
	}

	return am.removeNetworkBits(networkBits)
}

func (am assemblyNetworkManager) removeNetworkBits(networkBits map[string][]int) error {
	for id, bits := range networkBits {
		net, err := am.getNetwork(id)
		if err != nil {
			return err
		}
		if net.UsedBits == nil {
			net.UsedBits = []int{}
		}
		net.UsedBits = removeBit(net.UsedBits, bits...)
		net.ObjectMeta.Initializers = nil
		_, err = am.apiclient.Networking().Network().Update(net)
		if err != nil {
			return err
		}
	}
	return nil
}

func removeBit(used []int, indexes ...int) []int {
	for _, bit := range indexes {
		if found, i := slice.HasElemWithIndex(used, bit); found {
			// append(slice[:i], slice[i+1:]...)
			used[len(used)-1], used[i] = used[i], used[len(used)-1]
			used = used[:len(used)-1]
		}
	}
	return used
}

func (am assemblyNetworkManager) getNetwork(net string) (*nv1.Network, error) {
	return am.apiclient.Networking().Network().Get(net, metav1.GetOptions{})
}

func (am assemblyNetworkManager) updateNetworks(networkBits map[string][]int) error {
	for id, bits := range networkBits {
		net, err := am.getNetwork(id)
		if err != nil {
			return err
		}
		if net.UsedBits == nil {
			net.UsedBits = []int{}
		}
		net.UsedBits = append(net.UsedBits, bits...)
		// Do not empty when Initializers data exist
		net.ObjectMeta.Initializers = nil
		_, err = am.apiclient.Networking().Network().Update(net)
		if err != nil {
			return err
		}
	}
	return nil
}

//
// endpoint := getEndpoints(assembly, ipassigner)
// result, err := am.apiclient.CoreV1().Endpoints("").Create(endpoint)
