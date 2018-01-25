/* Copyright 2017 The RioCorp Inc */

package vnet

import (
	"fmt"
	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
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
	allocatorMaps map[string]*IPAllocator
}

func NewAssemblyNetworkManager(apiclient clientset.Interface) AssemblyNetworkManager {
	return assemblyNetworkManager{
		apiclient:     apiclient,
		endpointClaim: NewEndpointClaimer(apiclient),
		allocatorMaps: make(map[string]*IPAllocator, 0),
	}
}

func (am assemblyNetworkManager) MatchAndAdd(networkMappings *AssemblyNetworkMapping, assembly *corev1.Assembly) (err error) {
	if networkMappings == nil {
		return fmt.Errorf("no networks found to add ips")
	}
	alloc := &IPAllocator{}
	found := false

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

		for i := 0; i < 3; i++ {
			if ip, err := alloc.Allocate(); err != nil {
				// HandleError
				return err
			} else if ip.String() != network.Gateway && !isLocalIP(ip) {
				network.IP = ip
				glog.V(4).Infof("allocate new ip[%v] for %s : ", ip, assembly.Name)
				break
			}
		}

	}
	err = am.endpointClaim.Claim(assembly, networkMappings.NetworkMappings)
	if err != nil {

		return err
	}
	return nil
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
	for _, network := range networks {
		if alloc, found := am.allocatorMaps[network.SubnetIP]; !found || alloc == nil {
			fmt.Printf("no subnet registered ")
			continue
		} else {
			if err := alloc.Release(network.IP); err != nil {
				return err
			}
		}
	}

	return fmt.Errorf("not yet implemented")
}

//
// endpoint := getEndpoints(assembly, ipassigner)
// result, err := am.apiclient.CoreV1().Endpoints("").Create(endpoint)
