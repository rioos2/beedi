//Copyright (c) 2018 Rio Advancement Inc

package vnet

import (
	"fmt"
	"net"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/ipallocator"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
)

type IPAllocator struct {
	apiclient clientset.Interface
	network   *net.IPNet
	alloc     *ipallocator.Range
}

func NewIPAllocator(apiclient clientset.Interface, clusterIPRange *net.IPNet) *IPAllocator {
	glog.V(4).Infof("initialize new network range cluster : %v", clusterIPRange)
	if clusterIPRange.IP == nil {
		glog.V(4).Infof("service clusterIPRange is missing")
		return nil
	}

	//TO-DO: This is in memory, we need to use NewAllocatorCIDRRange() with our own Allocator that manages used/unused
	//bitmaps via api.
	clusterIPAllocator := ipallocator.NewCIDRRange(clusterIPRange)

	if clusterIPAllocator == nil {
		return nil
	}

	return &IPAllocator{
		network: clusterIPRange,
		alloc:   clusterIPAllocator,
	}
}

func (c *IPAllocator) Release(ip string) error {
	if c.alloc == nil {
		return fmt.Errorf("ip allocator not initialized")
	}
	return c.alloc.Release(net.ParseIP(ip))
}

func (c *IPAllocator) Allocate() (net.IP, error) {
	if c.alloc == nil {
		return net.IP{}, fmt.Errorf("ip allocator not initialized")
	}
	ip, err := c.alloc.AllocateNext()
	if err != nil {
		switch err {
		case ipallocator.ErrAllocated:
			// cluster IP is duplicate
			runtime.HandleError(fmt.Errorf("the cluster IP %s was assigned to multiple services; please recreate", ip))
		case ipallocator.ErrNotInRange:
			// cluster IP is out of range
			runtime.HandleError(fmt.Errorf("the cluster IP %s is not within the service CIDR %s; please recreate", ip, c.network))
		case ipallocator.ErrFull:
			// somehow we are out of IPs
			return nil, fmt.Errorf("the service CIDR %v is full; you must widen the CIDR in order to create new services", c.network)
		default:
			return nil, fmt.Errorf("unable to allocate cluster IP %s  due to an unknown error, exiting: %v", ip, err)
		}
	}
	return ip, err
}

func (c *IPAllocator) Offset(ip net.IP) int {
	_, offset := c.alloc.Offset(ip)
	return offset
}

type inMemRangeRegistry struct {
	getCalled bool
	item      *api.RangeAllocation
	err       error

	updateCalled bool
	updated      *api.RangeAllocation
	updateErr    error
}

func (r *inMemRangeRegistry) Get() (*api.RangeAllocation, error) {
	r.getCalled = true
	return r.item, r.err
}

func (r *inMemRangeRegistry) CreateOrUpdate(alloc *api.RangeAllocation) error {
	r.updateCalled = true
	r.updated = alloc
	return r.updateErr
}
