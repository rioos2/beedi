/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package node

import (
	"errors"
	"net"

	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

var errCIDRRangeNoCIDRsRemaining = errors.New(
	"CIDR allocation failed; there are no remaining CIDRs left to allocate in the accepted range")

type nodeAndCIDR struct {
	cidr     *net.IPNet
	nodeName string
}

// CIDRAllocatorType is the type of the allocator to use.
type CIDRAllocatorType string

const (
	RangeAllocatorType CIDRAllocatorType = "RangeAllocator"
	CloudAllocatorType CIDRAllocatorType = "CloudAllocator"
)

// CIDRAllocator is an interface implemented by things that know how to
// allocate/occupy/recycle CIDR for nodes.
type CIDRAllocator interface {
	// AllocateOrOccupyCIDR looks at the given node, assigns it a valid
	// CIDR if it doesn't currently have one or mark the CIDR as used if
	// the node already have one.
	AllocateOrOccupyCIDR(node *v1.Node) error
	// ReleaseCIDR releases the CIDR of the removed node
	ReleaseCIDR(node *v1.Node) error
}
