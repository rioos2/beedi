/* Copyright (c) 2017 RioCorp Inc. */

package manager

import (
  "k8s.io/api/core/v1"
  // "time"
  // "net"
  // "fmt"
  // "gitlab.com/rioos/beedi/pkg/registry/core/rangeallocation"
  // "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
  // "gitlab.com/rioos/beedi/pkg/registry/core/service/ipallocator"
)

// type NetworkAllocatable struct {
//  interval      time.Duration
//  network       *net.IPNet
//  alloc         rangeallocation.RangeRegistry
//  leaks         map[string]int // counter per leaked IP
// }
// Assembly must not be nil.
func IsHostNetworkAssembly(assembly *v1.Assembly) bool {
	return false
}

// GetAssemblyFullName returns a name that uniquely identifies a assembly.
func GetAssemblyFullName(assembly *v1.Assembly) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the Instance name format.
	return assembly.Name + "_" + assembly.Namespace
}

// Build the assembly full name from assembly name and namespace.
func BuildAssemblyFullName(name, namespace string) string {
	return name + "_" + namespace
}


// func NewNetworkAllocatable(interval time.Duration, network *net.IPNet, alloc rangeallocation.RangeRegistry) *NetworkAllocatable {
//      return &NetworkAllocatable {
//      interval: interval,
//      network:       network,
//          alloc:         alloc,
//          leaks:         map[string]int{},
//     }
// }
//
// // //if you have the data then this isn't needed, change `allocate` to `Allocate` and delete  this `Allocate`
// // func Allocate() {
// // list, err := c.serviceClient.Services(metav1.NamespaceAll).List(metav1.ListOptions{})
// // if err != nil {
// //   return fmt.Errorf("unable to refresh the service IP block: %v", err)
// // }
// // }
//
// // func Allocate(specIP net.IP) (string, error) {
// func Allocate(specIP string) (net.IP, error) {
// ip := net.ParseIP(specIP)
// if ip == nil {
//   // cluster IP is corrupt
//   runtime.HandleError(fmt.Errorf("the cluster IP %s for service %s/%s is not a valid IP; please recreate", specIP))
//   continue
// }
// // mark it as in-use
// switch err := allocator.Allocate(ip); err {
// case nil:
//     // cluster IP doesn't seem to be allocated
//     runtime.HandleError(fmt.Errorf("the cluster IP %s for service s not allocated", specIP))
//    delete(c.leaks, ip.String()) // it is used, so it can't be leaked
// case ipallocator.ErrAllocated:
//   // cluster IP is duplicate
//   runtime.HandleError(fmt.Errorf("the cluster IP %s was assigned to multiple services; please recreate", ip))
// case err.(*ipallocator.ErrNotInRange):
//   // cluster IP is out of range
//   runtime.HandleError(fmt.Errorf("the cluster IP %s is not within the service CIDR %s; please recreate", ip,c.network))
// case ipallocator.ErrFull:
//   // somehow we are out of IPs
//   return fmt.Errorf("the service CIDR %v is full; you must widen the CIDR in order to create new services", alloc)
// default:
//   return fmt.Errorf("unable to allocate cluster IP %s for service due to an unknown error, exiting: %v", ip, err)
// }
// return ip, err
// }
