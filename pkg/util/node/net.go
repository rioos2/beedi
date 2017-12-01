package node

import (
  "github.com/golang/glog"
  utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
 "net"
 "os"
)


func NodeIP() (net.IP, error) {
	var hostname string
	var ipAddr net.IP

	// 1) Use nodeIP if set
	// 2) If the user has specified an IP to HostnameOverride, use it
	// 3) Lookup the IP from node name by DNS and use the first non-loopback ipv4 address
	// 4) Try to get the IP from the network interface used as default gateway

	var addrs []net.IP
	hostname, _ = os.Hostname()
	addrs, err := net.LookupIP(hostname)
	for _, addr := range addrs {
		if !addr.IsLoopback() && addr.To4() != nil {
			ipAddr = addr
			break
		}
	}

	if ipAddr == nil {
		ipAddr, err = utilnet.ChooseHostInterface()
	}

	if ipAddr != nil {
		// We tried everything we could, but the IP address wasn't fetchable; error out
		return ipAddr, nil
	}

	glog.V(4).Infof("can't get ip address of storage_connector %s. error: %v", hostname, err)
	return net.IP{}, err
}
