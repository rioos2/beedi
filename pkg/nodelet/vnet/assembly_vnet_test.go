/* Copyright (c) 2018 Rio Advancement Inc */

package vnet

import (
	"fmt"
	"testing"
	// "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	coretesting "gitlab.com/rioos/beedi/pkg/apis/testing"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
)

func TestNetworkHostGetsAssemblyNotFound(t *testing.T) {
	fakeclinet := &fake.Clientset{}
	netmgr := NewAssemblyNetworkManager(fakeclinet)
	networkMappings := make([]*NetworkMapping, 0)
	assembly := coretesting.TestAssembly()
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143.240/29",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	mapping := &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
	err := netmgr.MatchAndAdd(mapping, assembly)
	fmt.Printf("err : %v", err)
	if err != nil {
		t.Fatal("network error : ", err)
	}
}

func TestNetworkInvalidSubnet(t *testing.T) {
	fakeclinet := &fake.Clientset{}
	netmgr := NewAssemblyNetworkManager(fakeclinet)
	networkMappings := make([]*NetworkMapping, 0)
	assembly := coretesting.TestAssembly()
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143/29",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	mapping := &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
	err := netmgr.MatchAndAdd(mapping, assembly)
	fmt.Printf("err : %v", err)
	if err != nil {
		t.Fatal("network error : ", err)
	}
}

func TestNetworkMultipleIPFound(t *testing.T) {
	fakeclinet := &fake.Clientset{}
	netmgr := NewAssemblyNetworkManager(fakeclinet)
	networkMappings := make([]*NetworkMapping, 0)
	assembly := coretesting.TestAssembly()
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143.240/30",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143.240/30",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143.240/30",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143.240/30",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	networkMappings = append(networkMappings, &NetworkMapping{
		Name:          "ntw1001",
		SubnetIPRange: "107.152.143.240/30",
		Netmask:       "255.255.255.240",
		Gateway:       "107.152.143.241",
		NetworkType:   "public_ipv4",
	})
	mapping := &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
	err := netmgr.MatchAndAdd(mapping, assembly)
	fmt.Printf("err : %v", err)
	if err == nil {
		t.Fatal("expecting err but got : ", err)
	}
}
