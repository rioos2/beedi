package vnet

import (
	"crypto/rand"
	"fmt"
	"net"
	"strconv"
  "github.com/golang/glog"
	
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "gitlab.com/rioos/beedi/pkg/util/slice"
)

// NetworkMapping represents a network  (pub/private) selected in the UI for a machine or container
type NetworkMapping struct {
	Name          string
	SubnetIPRange string
	Netmask       string
	Gateway       string
	Bridge        string
	BridgeType    string
	NetworkType   string
	IP            net.IP
	//TO-DO: MEGAM: container specific fields
	HostPort      int32
	ContainerPort int32
	Protocol      v1.Protocol
	HostIP        string
}

// AssemblyNetworkMapping represents a assembly's network state and associated machine ip mappings
type AssemblyNetworkMapping struct {
	Namespace       string
	Name            string
	NetworkMappings []*NetworkMapping
	HostNetwork     bool
	IP              net.IP
}

var networkTypes = []string{nv1.NetworkPublicIPv4, nv1.NetworkPublicIPv6, nv1.NetworkPrivateIPv4, nv1.NetworkPrivateIPv6}

// ConvertToAssemblyNetworkMapping creates a AssemblyNetworkMapping from the network ips specified in the machine's
// as per datacenter.
func ConvertToAssemblyNetworkMapping(vn *VirtualNetworks, assembly *v1.Assembly) *AssemblyNetworkMapping {
	networkMappings := make([]*NetworkMapping, 0)
 fmt.Printf("**********assembly.Resources() : %v",assembly.Resources())
	for c, _ := range grabNetworkTypes(assembly.Resources()) {
		for _, network := range vn.networks {
			if c == network.NetworkType {
				glog.V(4).Infof("****************** network ok %s   %s",network.Id, network.NetworkType)
				// if supoort, bridge := networkVerify(vn.nodeBridges, network.NetworkType); supoort {
				networkMappings = append(networkMappings, &NetworkMapping{
					Name:          network.Id,
					SubnetIPRange: network.SubnetIP,
					Netmask:       network.Netmask,
					Gateway:       network.Gateway,
					NetworkType:   network.NetworkType,
					// Bridge:        bridge.Name,
					// BridgeType:    bridge.Type,
					//TO-DO: MEGAM Open it up for containers
					//		HostPort:      port.HostPort,
					//		ContainerPort: port.ContainerPort,
					//		Protocol:      port.Protocol,
					//		HostIP:        port.HostIP,
				})
				// } else {
				// 	fmt.Printf("\n requested network (%s) doesn't support by node bridge network", c)
				// }
			}
		}
	}
	glog.V(4).Infof("****************** network networkMappings %#v",networkMappings)

	return &AssemblyNetworkMapping{
		Namespace:       assembly.Namespace,
		Name:            assembly.Name,
		NetworkMappings: networkMappings,
	}
}

func (anm *AssemblyNetworkMapping) NetworkMap() []rioruntime.Network {
	networklen := len(anm.NetworkMappings)
	networks := make([]rioruntime.Network, networklen)
	if networklen == 0 {
		return nil
	}

	for i, network := range anm.NetworkMappings {
		mac, _ := genMac()
		prefix_no := strconv.Itoa(i)
		network := rioruntime.Network{
			Id:          prefix_no,
			Bridge:      network.Bridge,
			IP:          network.IP.String(),
			NetworkType: network.NetworkType,
			Netmask:     network.Netmask,
			Gateway:     network.Gateway,
			Mac:         mac,
			BridgeType:  network.BridgeType,
			// DNS: network.DNS,
		}
		networks = append(networks, network)

	}

	return networks
}

func grabNetworkTypes(compCollection map[string]string) map[string]string {
	m := make(map[string]string)
	for _, networkType := range networkTypes {
		if val, ok := compCollection[networkType]; ok {
			m[networkType] = val
		}
	}
	return m
}

func bridgeName(m map[string]string) []string {
	v := make([]string, len(m))
	idx := 0
	for _, value := range m {
		v[idx] = value
		idx++
	}
	return v

}

func genMac() (string, error) {
	buf := make([]byte, 6)
	_, err := rand.Read(buf)
	if err != nil {
		fmt.Println("error:", err)
		return "", err
	}
	// Set the local bit
	buf[0] |= 2
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", buf[0], buf[1], buf[2], buf[3], buf[4], buf[5]), nil
}
