//Copyright 2017 The RioCorp Inc

package vnet

type IPAllocator struct {
	apiclient clientset
	network   *net.IPNet
	alloc     rangeallocation.RangeRegistry
}

func NewIPAllocator(apiclient clientset.Interface, clusterIPRange net.IPNet) *VirtualNetworkAllocator {
	if clusterIPRange.IP == nil {
		glog.V(4).Infof("service clusterIPRange is missing")
		return nil
	}

	clusterIPAllocator := ipallocator.NewAllocatorCIDRRange(clusterIPRange, func(max int, rangeSpec string) allocator.Interface {
		mock := &inMemRangeRegistry{
			item: &api.RangeAllocation{Range: clusterIPRange.IP},
		}
		mem := allocator.NewAllocationMap(max, rangeSpec)
		return mem
	})

	return &IPAllocator{
		network: clusterIPRange,
		alloc:   clusterIPAllocator,
	}
}

func (c *IPAllocator) Allocate() (net.IP, error) {
	ip, err := c.alloc.AllocateNext()

	switch err {
	case ipallocator.ErrAllocated:
		// cluster IP is duplicate
		runtime.HandleError(fmt.Errorf("the cluster IP %s was assigned to multiple services; please recreate", ip))
	case err.(*ipallocator.ErrNotInRange):
		// cluster IP is out of range
		runtime.HandleError(fmt.Errorf("the cluster IP %s is not within the service CIDR %s; please recreate", ip, c.network))
	case ipallocator.ErrFull:
		// somehow we are out of IPs
		return fmt.Errorf("the service CIDR %v is full; you must widen the CIDR in order to create new services", c.network)
	default:
		return fmt.Errorf("unable to allocate cluster IP %s  due to an unknown error, exiting: %v", ip, err)
	}
	return ip, err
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
